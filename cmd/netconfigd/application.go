package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"netconfig/internal/api"
	authpkg "netconfig/internal/auth"
	authflowpkg "netconfig/internal/authflow"
	"netconfig/internal/authtotp"
	"netconfig/internal/collector"
	"netconfig/internal/config"
	"netconfig/internal/configsearch"
	"netconfig/internal/domain"
	"netconfig/internal/githistory"
	"netconfig/internal/inventory"
	"netconfig/internal/pipeline"
	"netconfig/internal/profile"
	"netconfig/internal/sanitize"
	"netconfig/internal/secret"
	"netconfig/internal/snapshot"
	"netconfig/internal/store"
	"netconfig/internal/transport"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type application struct {
	handler http.Handler
	start   func(context.Context)
	close   func() error
}

func restartRestoredService(lookPath func(string) (string, error), restart func() error, exit func(int)) {
	if _, err := lookPath("systemctl"); err != nil {
		exit(0)
		return
	}
	if err := restart(); err != nil {
		log.Printf("restart after restore: %v", err)
	}
}

func buildApplication(ctx context.Context, cfg config.Config, db *gorm.DB, key []byte) (*application, error) {
	if _, err := git.PlainOpen(cfg.DataRoot); errors.Is(err, git.ErrRepositoryNotExists) {
		if _, err = git.PlainInit(cfg.DataRoot, false); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	cipher, err := secret.NewCipher(key)
	if err != nil {
		return nil, err
	}
	jumpHosts := store.NewJumpHostRepository(db, cipher)
	deviceStore := store.NewDeviceRepository(db, cipher)
	deviceStore.SetJumpHostRepository(jumpHosts)
	storedDevices, err := deviceStore.ListSourceDevices(ctx, true)
	if err != nil {
		return nil, err
	}
	devices, targets, err := loadSourceRuntime(ctx, deviceStore, storedDevices)
	if err != nil {
		return nil, err
	}
	profileStore := store.NewProfileRepository(db)
	storedProfiles, err := profileStore.ListProfiles(ctx)
	if err != nil {
		return nil, err
	}
	activeProfiles := map[string]domain.Profile{}
	for _, item := range storedProfiles {
		parsed, err := profile.Parse([]byte(item.YAML))
		if err != nil {
			return nil, err
		}
		activeProfiles[item.ID] = parsed
	}
	users := store.NewAuthRepository(db)
	count, err := users.CountUsers(ctx)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		if cfg.BootstrapAdmin == "" {
			return nil, errors.New("empty user database: bootstrap administrator is required")
		}
		hash, err := authpkg.HashBootstrapPassword(cfg.BootstrapAdmin, cfg.BootstrapPassword)
		if err != nil {
			return nil, err
		}
		if err = users.CreateUser(ctx, domain.User{ID: uuid.NewString(), Username: cfg.BootstrapAdmin, PasswordHash: hash, Role: domain.RoleAdmin, Active: true, CreatedAt: time.Now()}); err != nil {
			return nil, err
		}
	}
	runs := store.NewRunRepository(db)
	dialer := transport.MultiDialer{SSH: transport.SSHDialer{}, Telnet: transport.TelnetDialer{}}
	history := githistory.New(cfg.DataRoot)
	rules := []sanitize.Rule{{Pattern: `(?m)^# .* by RouterOS`, Replacement: `# export timestamp removed by RouterOS`}, {Pattern: `(password=)[^ \r\n]+`, Replacement: `${1}XXXXX`}, {Pattern: `(secret=)[^ \r\n]+`, Replacement: `${1}XXXXX`}, {Pattern: `(ipsec-secret=)[^ \r\n]+`, Replacement: `${1}XXXXX`}}
	flow := &pipeline.Pipeline{Collector: &collector.Collector{Dialer: dialer}, Snapshots: snapshot.New(cfg.DataRoot), History: history, Runs: runs, Rules: rules}
	handler := api.NewHandler(runs, flow, devices, activeProfiles, targets)
	admin := store.NewAdminRepository(db)
	handler.SetAdmin(admin)
	authHandler := api.NewAuthHandler(users)
	authHandler.SetAudit(admin)
	externalStore := store.NewExternalAuthRepository(db, cipher)
	totpService := authtotp.NewService(externalStore, cipher, nil)
	authFlow := authflowpkg.NewService(users, externalStore, totpService)
	authFlow.LDAP = authflowpkg.LDAPProvider{Repo: externalStore}
	authFlow.RADIUS = authflowpkg.RADIUSProvider{Repo: externalStore}
	authHandler.SetExternalAuth(authFlow, totpService, externalStore)
	externalAuthHandler := api.NewExternalAuthHandler(externalStore, users, admin, totpService)
	adminHandler := api.NewAdminHandler(admin)
	securityStore := store.NewSecurityRepository(db)
	securitySettings, err := securityStore.Current(ctx)
	if err != nil {
		return nil, err
	}
	securityHandler := api.NewSecurityHandler(securityStore, admin, securitySettings.Mode)
	storageConfig := config.Storage{DatabasePath: strings.TrimPrefix(cfg.DSN, "file:"), DataRoot: cfg.DataRoot}
	if saved, err := config.LoadStorage(config.StorageConfigPath()); err == nil {
		storageConfig.Remote = saved.Remote
	}
	storageHandler := api.NewStorageHandler(config.StorageConfigPath(), storageConfig, db, admin)
	storageHandler.SetCipher(cipher)
	storageHandler.SetGitWriteLocker(flow)
	storageHandler.SetRestart(func() {
		time.AfterFunc(2*time.Second, func() {
			restartRestoredService(exec.LookPath, func() error {
				return exec.Command("systemctl", "restart", "netconfigd.service").Run()
			}, os.Exit)
		})
	})
	history.AfterCommit = func(ctx context.Context, _ string) { storageHandler.PushRemote(ctx) }
	profileService := struct {
		*store.ProfileRepository
		*store.AdminRepository
	}{profileStore, admin}
	deviceMap := map[string]domain.Device{}
	for _, device := range devices {
		deviceMap[device.ID] = device
	}
	profileHandler := api.NewProfileHandler(profileService, handler, dialer, deviceMap, targets, rules)
	profileHandler.SetTargetResolver(deviceStore.TargetForProfile)
	profileHandler.SetTargetRefresher(func(ctx context.Context, profileID string) error {
		configs, err := deviceStore.ListDevices(ctx, true)
		if err != nil {
			return err
		}
		for _, item := range configs {
			if item.ProfileName != profileID {
				continue
			}
			target, err := deviceStore.TargetForProfile(ctx, item.ID, activeProfiles[profileID])
			if err != nil {
				return err
			}
			handler.UpsertDevice(item.Device, target)
		}
		return nil
	})
	inventoryHandler := api.NewInventoryHandler(deviceStore)
	sourceStore := store.NewInventorySourceRepository(db, cipher)
	readers := map[string]inventory.Reader{"csv": inventory.CSVReader{}, "postgresql": inventory.SQLReader{}, "mysql": inventory.SQLReader{}, "sqlite": inventory.SQLReader{}, "netbox": inventory.NetBoxReader{}}
	runtime := inventoryRuntime{handler: handler, devices: deviceStore}
	synchronizer := inventory.NewSynchronizer(db, sourceStore, deviceStore, readers, runtime)
	sourceScheduler := inventory.NewScheduler(sourceStore, synchronizer)
	sourceHandler := api.NewInventorySourceHandler(sourceStore, synchronizer)
	sourceHandler.SetJumpHostRepository(jumpHosts)
	sourceHandler.SetCredentialGroupRuntime(runtime)
	jumpHostHandler := api.NewJumpHostHandler(jumpHosts, transport.SSHDialer{}, admin)
	mux := http.NewServeMux()
	mux.Handle("/healthz", handler)
	mux.Handle("/api/v1/auth/", authHandler)
	mux.Handle("/api/v1/admin/users", authHandler)
	mux.Handle("/api/v1/admin/users/", authHandler)
	mux.Handle("/api/v1/admin/auth/", authHandler.Authenticate(externalAuthHandler, domain.RoleAdmin))
	mux.Handle("GET /api/v1/logs", authHandler.Authenticate(adminHandler, domain.RoleViewer))
	mux.Handle("GET /api/v1/admin/settings", authHandler.Authenticate(adminHandler, domain.RoleAdmin))
	mux.Handle("PUT /api/v1/admin/settings", authHandler.Authenticate(adminHandler, domain.RoleAdmin))
	mux.Handle("GET /api/v1/ui-config", adminHandler)
	mux.Handle("GET /api/v1/security/status", securityHandler)
	mux.Handle("GET /api/v1/admin/security", authHandler.Authenticate(securityHandler, domain.RoleAdmin))
	mux.Handle("PUT /api/v1/admin/security", authHandler.Authenticate(securityHandler, domain.RoleAdmin))
	mux.Handle("GET /api/v1/admin/storage", authHandler.Authenticate(storageHandler, domain.RoleAdmin))
	mux.Handle("PUT /api/v1/admin/storage", authHandler.Authenticate(storageHandler, domain.RoleAdmin))
	mux.Handle("POST /api/v1/admin/storage/backup/sqlite", authHandler.Authenticate(storageHandler, domain.RoleAdmin))
	mux.Handle("POST /api/v1/admin/storage/backup/git", authHandler.Authenticate(storageHandler, domain.RoleAdmin))
	mux.Handle("POST /api/v1/admin/storage/remote/check", authHandler.Authenticate(storageHandler, domain.RoleAdmin))
	mux.Handle("POST /api/v1/admin/storage/remote/push", authHandler.Authenticate(storageHandler, domain.RoleAdmin))
	mux.Handle("POST /api/v1/admin/storage/restore/sqlite", authHandler.Authenticate(storageHandler, domain.RoleAdmin))
	mux.Handle("POST /api/v1/admin/storage/restore/git", authHandler.Authenticate(storageHandler, domain.RoleAdmin))
	mux.Handle("POST /api/v1/admin/storage/restart", authHandler.Authenticate(storageHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/profiles", authHandler.Authenticate(profileHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/profiles/", authHandler.Authenticate(profileHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/inventory", authHandler.Authenticate(inventoryHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/inventory/", authHandler.Authenticate(inventoryHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/inventory-sources", authHandler.Authenticate(sourceHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/inventory-sources/", authHandler.Authenticate(sourceHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/credential-groups", authHandler.Authenticate(sourceHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/credential-groups/", authHandler.Authenticate(sourceHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/enable-credentials", authHandler.Authenticate(sourceHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/enable-credentials/", authHandler.Authenticate(sourceHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/assignment-rules", authHandler.Authenticate(sourceHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/assignment-rules/", authHandler.Authenticate(sourceHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/jump-hosts", authHandler.Authenticate(jumpHostHandler, domain.RoleAdmin))
	mux.Handle("/api/v1/admin/jump-hosts/", authHandler.Authenticate(jumpHostHandler, domain.RoleAdmin))
	snapshots := api.NewSnapshotHandler(history)
	snapshots.SetParserConfigured(handler.ParserConfigured)
	searchHandler := api.NewSearchHandler(&configsearch.Service{Root: cfg.DataRoot}, admin)
	mux.Handle("GET /api/v1/config-search", authHandler.Authenticate(searchHandler, domain.RoleViewer))
	registerSnapshotRoutes(mux, snapshots, authHandler.Authenticate)
	mux.Handle("POST /api/v1/devices/", authHandler.Authenticate(handler, domain.RoleOperator))
	mux.Handle("/", authHandler.Authenticate(handler, domain.RoleViewer))
	var once sync.Once
	start := func(runCtx context.Context) {
		once.Do(func() {
			go func() {
				if err := sourceScheduler.Run(runCtx); err != nil {
					log.Printf("inventory scheduler stopped: %v", err)
				}
			}()
			go authflowpkg.RunLDAPScheduler(runCtx, externalStore, users, admin)
			go runPollingScheduler(runCtx, admin, handler)
		})
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	return &application{handler: mux, start: start, close: sqlDB.Close}, nil
}

func runPollingScheduler(ctx context.Context, admin *store.AdminRepository, handler *api.Handler) {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	lastRun := ""
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			settings, err := admin.CurrentSettings(ctx)
			if err != nil || !settings.ScheduleEnabled {
				continue
			}
			location, err := time.LoadLocation(settings.Timezone)
			if err != nil {
				continue
			}
			local := now.In(location)
			mark := local.Format("2006-01-02 15:04")
			if local.Format("15:04") == settings.ScheduleTime && mark != lastRun {
				lastRun = mark
				handler.CollectScheduled()
				_ = admin.AddLog(ctx, domain.LogEvent{ID: uuid.NewString(), Time: time.Now().UTC(), Category: "system", Action: "scheduler.start", Result: "success", Subject: mark, Details: "scheduled collection started"})
			}
		}
	}
}
