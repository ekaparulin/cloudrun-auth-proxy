package main

import (
	"log"
	"net/http"
	"time"

	"github.com/ekaparulin/cloudrun-auth-proxy/config"
	"github.com/ekaparulin/cloudrun-auth-proxy/proxy"
	"github.com/ekaparulin/cloudrun-auth-proxy/token"
)

func main() {
	cfg := config.Load()
	cache := &token.TokenCache{}

	// Pre-fetch token in a separate goroutine
	go func() {
		for {
			if _, err := cache.GetToken(cfg.BackendURL, cfg.BackendToken); err != nil {
				log.Printf("Failed to get token: %v", err)
			} else {
				log.Println("Token refreshed successfully")
			}
			time.Sleep(5 * time.Minute) // refresh interval
		}
	}()

	// Main loop
	http.HandleFunc(cfg.ProxyPath, proxy.Handler(cfg.ProxyPath, cfg.BackendURL, cfg.BackendPath, cfg.BackendToken, cache))
	http.HandleFunc(cfg.ProxyPath+"/", proxy.Handler(cfg.ProxyPath, cfg.BackendURL, cfg.BackendPath, cfg.BackendToken, cache))
	http.Handle("/", http.FileServer(http.Dir(cfg.FileServeDir)))

	log.Printf("Listening on :%s, proxying %s to %s%s", cfg.ListenPort, cfg.ProxyPath, cfg.BackendURL, cfg.BackendPath)
	log.Fatal(http.ListenAndServe(":"+cfg.ListenPort, nil))
}
