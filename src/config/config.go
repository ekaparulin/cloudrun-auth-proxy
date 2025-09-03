package config

import (
	"log"
	"os"
)

type Config struct {
	ProxyPath    string
	BackendURL   string
	BackendPath  string
	ListenPort   string
	FileServeDir string
	BackendToken *string
}

func Load() *Config {

	var backendTokenPtr *string = nil

	backendToken, isSet := os.LookupEnv("BACKEND_TOKEN")
	if isSet {
		backendTokenPtr = &backendToken
	}

	cfg := &Config{
		ProxyPath:    os.Getenv("PROXY_PATH"),
		BackendURL:   os.Getenv("BACKEND_URL"),
		BackendPath:  os.Getenv("BACKEND_PATH"),
		ListenPort:   os.Getenv("LISTEN_PORT"),
		FileServeDir: os.Getenv("FILE_SERVE_DIR"),
		BackendToken: backendTokenPtr,
	}

	if cfg.ProxyPath == "" {
		log.Fatal("PROXY_PATH is requred")
	}
	if cfg.BackendURL == "" {
		log.Fatal("BACKEND_URL is required")
	}
	if cfg.BackendPath == "" {
		cfg.BackendPath = "/"
	}
	if cfg.ListenPort == "" {
		cfg.ListenPort = "8080"
	}
	if cfg.FileServeDir == "" {
		log.Fatal("FILE_SERVE_DIR is required")
	}

	return cfg
}
