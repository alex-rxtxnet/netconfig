package main

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"netconfig/internal/api"
	"netconfig/internal/config"
	"netconfig/internal/domain"
	"netconfig/internal/security"
	"netconfig/internal/store"
	"sync"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
)

type applicationBuilder func(context.Context, config.Config, *gorm.DB, []byte) (*application, error)
type handlerBox struct{ handler http.Handler }
type unlockAttempt struct {
	failures     int
	windowStart  time.Time
	blockedUntil time.Time
}

type coordinator struct {
	ctx      context.Context
	cfg      config.Config
	db       *gorm.DB
	security *store.SecurityRepository
	audit    *store.AdminRepository
	build    applicationBuilder
	root     atomic.Pointer[handlerBox]
	mu       sync.Mutex
	unlocked bool
	app      *application
	sleep    func(time.Duration)
	now      func() time.Time
	attempts map[string]*unlockAttempt
}

func newManualCoordinator(ctx context.Context, cfg config.Config, db *gorm.DB, build applicationBuilder) *coordinator {
	c := &coordinator{ctx: ctx, cfg: cfg, db: db, security: store.NewSecurityRepository(db), audit: store.NewAdminRepository(db), build: build, sleep: time.Sleep, now: time.Now, attempts: map[string]*unlockAttempt{}}
	locked := api.NewUnlockHandler(c)
	locked.SetUIConfig(api.NewAdminHandler(c.audit))
	c.root.Store(&handlerBox{handler: locked})
	return c
}

func (c *coordinator) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.root.Load().handler.ServeHTTP(w, r)
}
func (c *coordinator) Status(context.Context) (string, string, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := "locked"
	if c.unlocked {
		state = "unlocked"
	}
	return string(domain.KeyModeManual), state, ""
}
func (c *coordinator) Unlock(ctx context.Context, encoded, sourceIP string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.unlocked {
		return nil
	}
	now := c.now()
	attempt := c.attempts[sourceIP]
	if attempt != nil && now.Before(attempt.blockedUntil) {
		return errors.New("unlock temporarily unavailable")
	}
	if attempt != nil && now.Sub(attempt.windowStart) > 5*time.Minute {
		c.attempts[sourceIP] = nil
		attempt = nil
	}
	key, err := hex.DecodeString(encoded)
	if err == nil && len(key) == 32 {
		settings, loadErr := c.security.Current(ctx)
		if loadErr != nil {
			return loadErr
		}
		err = security.VerifyKey(key, settings.KeyCheck)
	}
	if err != nil || len(key) != 32 {
		c.sleep(500 * time.Millisecond)
		if attempt == nil {
			attempt = &unlockAttempt{windowStart: now}
			c.attempts[sourceIP] = attempt
		}
		attempt.failures++
		if attempt.failures >= 5 {
			attempt.blockedUntil = now.Add(15 * time.Minute)
		}
		api.Audit(ctx, c.audit, "security.unlock", "failed", "", sourceIP, "", "manual unlock rejected")
		return security.ErrInvalidMasterKey
	}
	delete(c.attempts, sourceIP)
	app, err := c.build(c.ctx, c.cfg, c.db, key)
	for index := range key {
		key[index] = 0
	}
	if err != nil {
		return err
	}
	app.start(c.ctx)
	c.root.Store(&handlerBox{handler: app.handler})
	c.app = app
	c.unlocked = true
	api.Audit(ctx, c.audit, "security.unlock", "success", "", sourceIP, "", "manual unlock completed")
	return nil
}

func ensureKeyCheck(ctx context.Context, repo *store.SecurityRepository, settings domain.SecuritySettings, key []byte) (domain.SecuritySettings, error) {
	if len(settings.KeyCheck) > 0 {
		if err := security.VerifyKey(key, settings.KeyCheck); err != nil {
			return settings, err
		}
		return settings, nil
	}
	check, err := security.CreateKeyCheck(key)
	if err != nil {
		return settings, err
	}
	settings.KeyCheck = check
	settings.UpdatedAt = time.Now().UTC()
	settings.UpdatedBy = "system"
	if err := repo.Save(ctx, settings); err != nil {
		return settings, err
	}
	return settings, nil
}
