package config

import (
	"fmt"
	"os"
)

type Config struct {
	DSN               string
	DataRoot          string
	HTTPAddr          string
	WebRoot           string
	SecureCookies     bool
	BootstrapAdmin    string
	BootstrapPassword string
}

func FromEnv() (Config, error) {
	config := Config{DSN: os.Getenv("NETCONFIG_DSN"), DataRoot: os.Getenv("NETCONFIG_DATA_ROOT"), HTTPAddr: os.Getenv("NETCONFIG_HTTP_ADDR"), WebRoot: os.Getenv("NETCONFIG_WEB_ROOT")}
	if config.DSN == "" {
		config.DSN = "file:netconfig.db"
	}
	if config.DataRoot == "" {
		config.DataRoot = "./data"
	}
	if config.HTTPAddr == "" {
		config.HTTPAddr = ":8080"
	}
	storage, err := LoadStorage(StorageConfigPath())
	if err != nil {
		return config, err
	}
	if storage.DatabasePath != "" {
		config.DSN = storage.DSN()
	}
	if storage.DataRoot != "" {
		config.DataRoot = storage.DataRoot
	}
	config.SecureCookies = os.Getenv("NETCONFIG_SECURE_COOKIES") == "true"
	config.BootstrapAdmin = os.Getenv("NETCONFIG_BOOTSTRAP_ADMIN")
	config.BootstrapPassword = os.Getenv("NETCONFIG_BOOTSTRAP_PASSWORD")
	if (config.BootstrapAdmin == "") != (config.BootstrapPassword == "") {
		return config, fmt.Errorf("NETCONFIG_BOOTSTRAP_ADMIN and NETCONFIG_BOOTSTRAP_PASSWORD must be set together")
	}
	return config, nil
}
