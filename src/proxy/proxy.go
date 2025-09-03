package proxy

import (
	"io"
	"net/http"
	"strings"

	"github.com/ekaparulin/cloudrun-auth-proxy/token"
)

func Handler(backendURL, backendPath string, backendToken *string, cache *token.TokenCache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok, err := cache.GetToken(backendURL, backendToken)
		if err != nil {
			http.Error(w, "Failed to get token: "+err.Error(), 500)
			return
		}

		req, err := http.NewRequest(r.Method, strings.TrimRight(backendURL, "/")+backendPath, r.Body)
		if err != nil {
			http.Error(w, "Failed to create request: "+err.Error(), 500)
			return
		}

		req.Header = r.Header.Clone()
		req.Header.Set("Authorization", "Bearer "+tok)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, "Backend request failed: "+err.Error(), 500)
			return
		}
		defer resp.Body.Close()

		for k, v := range resp.Header {
			w.Header()[k] = v
		}
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}
}
