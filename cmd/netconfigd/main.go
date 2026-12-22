package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"netconfig/internal/api"
	"netconfig/internal/config"
	"netconfig/internal/domain"
	"netconfig/internal/security"
	"netconfig/internal/store"
	"netconfig/internal/transport"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type inventoryRuntime struct {
	handler *api.Handler
	devices *store.DeviceRepository
}

func (r inventoryRuntime) ApplyDevices(ctx context.Context, configs []domain.DeviceConfig) error {
	for _, item := range configs {
		if !item.Active {
			r.handler.SetDeviceActive(item.ID, false)
			continue
		}
		target, err := r.devices.Target(ctx, item.ID)
		if err != nil {
			log.Printf("device %s is visible but cannot be polled yet: %v", item.ID, err)
		}
		r.handler.UpsertDevice(item.Device, target)
	}
	return nil
}

func (r inventoryRuntime) RefreshCredentialGroup(ctx context.Context, groupID string) error {
	configs, err := r.devices.ListDevices(ctx, true)
	if err != nil {
		return err
	}
	for _, item := range configs {
		if item.CredentialGroupID != groupID {
			continue
		}
		target, err := r.devices.Target(ctx, item.ID)
		if err != nil {
			return err
		}
		r.handler.UpsertDevice(item.Device, target)
	}
	return nil
}

func loadSourceRuntime(ctx context.Context, repo *store.DeviceRepository, configs []domain.DeviceConfig) ([]domain.Device, map[string]transport.Target, error) {
	devices := make([]domain.Device, 0, len(configs))
	targets := make(map[string]transport.Target, len(configs))
	for _, item := range configs {
		if !item.Active {
			continue
		}
		devices = append(devices, item.Device)
		target, err := repo.Target(ctx, item.ID)
		if err != nil {
			log.Printf("device %s is visible but cannot be polled yet: %v", item.ID, err)
			continue
		}
		targets[item.ID] = target
	}
	return devices, targets, nil
}

func main() {
	cfg, err := config.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := store.Open(ctx, cfg.DSN)
	if err != nil {
		log.Fatal("open database: ", err)
	}
	securityStore := store.NewSecurityRepository(db)
	settings, err := securityStore.Current(ctx)
	if err != nil {
		log.Fatal(err)
	}
	var root http.Handler
	var app *application
	if settings.Mode == domain.KeyModeManual {
		coordinator := newManualCoordinator(ctx, cfg, db, buildApplication)
		root = coordinator
		defer func() {
			coordinator.mu.Lock()
			defer coordinator.mu.Unlock()
			if coordinator.app != nil {
				_ = coordinator.app.close()
			}
		}()
	} else {
		loaded, loadErr := security.LoadKey(os.Getenv, settings.MasterKeyFile)
		if loadErr != nil {
			log.Fatal(loadErr)
		}
		if loaded.Source == security.SourceLegacyEnvironment {
			log.Print("NETCONFIG_MASTER_KEY is deprecated; migrate to MASTER_KEY_FILE")
		}
		settings, err = ensureKeyCheck(ctx, securityStore, settings, loaded.Key)
		if err != nil {
			log.Fatal("master key verification failed")
		}
		app, err = buildApplication(ctx, cfg, db, loaded.Key)
		if err != nil {
			log.Fatal(err)
		}
		defer app.close()
		app.start(ctx)
		root = app.handler
	}
	root = withWebUI(root, cfg.WebRoot)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: root, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	log.Printf("netconfigd listening on %s", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func registerSnapshotRoutes(mux *http.ServeMux, snapshots http.Handler, authenticate func(http.Handler, domain.Role) http.Handler) {
	mux.Handle("GET /api/v1/devices/{device}/commands", authenticate(snapshots, domain.RoleViewer))
	mux.Handle("GET /api/v1/devices/{device}/commands/{command}/versions", authenticate(snapshots, domain.RoleViewer))
	mux.Handle("GET /api/v1/devices/{device}/commands/{command}/snapshot", authenticate(snapshots, domain.RoleViewer))
	mux.Handle("GET /api/v1/devices/{device}/commands/{command}/diff", authenticate(snapshots, domain.RoleViewer))
}
