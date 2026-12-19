package authflow

import (
	"context"

	"netconfig/internal/authldap"
	"netconfig/internal/authradius"
	"netconfig/internal/store"
	"time"
)

type LDAPProvider struct{ Repo *store.ExternalAuthRepository }

func (p LDAPProvider) Authenticate(ctx context.Context, username, password string) (authldap.LDAPIdentity, error) {
	configs, err := p.Repo.ListLDAP(ctx, true)
	if err != nil {
		return authldap.LDAPIdentity{}, err
	}
	chain := authldap.Chain{}
	for _, config := range configs {
		if config.Enabled {
			chain.Servers = append(chain.Servers, authldap.NewClient(config))
		}
	}
	return chain.Authenticate(ctx, username, password)
}

type RADIUSProvider struct{ Repo *store.ExternalAuthRepository }

func (p RADIUSProvider) Authenticate(ctx context.Context, username, password string) (authradius.RadiusIdentity, string, error) {
	servers, err := p.Repo.ListRADIUS(ctx, true)
	if err != nil {
		return authradius.RadiusIdentity{}, "", err
	}
	chain := authradius.Chain{}
	for _, server := range servers {
		if server.Enabled {
			chain.Servers = append(chain.Servers, authradius.NewClient(server))
		}
	}
	return chain.Authenticate(ctx, username, password)
}

func RunLDAPScheduler(ctx context.Context, repo *store.ExternalAuthRepository, users *store.AuthRepository, audit authldap.Audit) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	lastRun := time.Time{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			configs, err := repo.ListLDAP(ctx, true)
			if err != nil {
				continue
			}
			directory := authldap.MultiDirectory{}
			interval := 0
			for _, config := range configs {
				if !config.Enabled || config.SyncIntervalSeconds <= 0 {
					continue
				}
				directory.Directories = append(directory.Directories, authldap.NewClient(config))
				if interval == 0 || config.SyncIntervalSeconds < interval {
					interval = config.SyncIntervalSeconds
				}
			}
			if interval == 0 || time.Since(lastRun) < time.Duration(interval)*time.Second {
				continue
			}
			syncer := authldap.NewSynchronizer(directory, users, audit)
			if err := authldap.NewScheduler(syncer).RunOnce(ctx); err == nil {
				lastRun = time.Now()
			}
		}
	}
}
