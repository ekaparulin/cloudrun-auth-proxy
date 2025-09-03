package main

import (
	"log"
	"net/http"

	"github.com/ekaparulin/cloudrun-auth-proxy/config"
	"github.com/ekaparulin/cloudrun-auth-proxy/proxy"
	"github.com/ekaparulin/cloudrun-auth-proxy/token"
)

func main() {
	cfg := config.Load()
	cache := &token.TokenCache{}

	http.HandleFunc(cfg.ProxyPath, proxy.Handler(cfg.ProxyPath, cfg.BackendURL, cfg.BackendPath, cfg.BackendToken, cache))
	http.HandleFunc(cfg.ProxyPath+"/", proxy.Handler(cfg.ProxyPath, cfg.BackendURL, cfg.BackendPath, cfg.BackendToken, cache))
	http.Handle("/", http.FileServer(http.Dir(cfg.FileServeDir)))

	log.Printf("Listening on :%s, proxying %s to %s%s", cfg.ListenPort, cfg.ProxyPath, cfg.BackendURL, cfg.BackendPath)
	log.Fatal(http.ListenAndServe(":"+cfg.ListenPort, nil))
}
