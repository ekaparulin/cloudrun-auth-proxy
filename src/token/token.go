package token

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"strings"
	"sync"
	"time"

	"cloud.google.com/go/compute/metadata"
)

type TokenCache struct {
	sync.Mutex
	value  string
	expiry time.Time
}

func (c *TokenCache) GetToken(backendURL string, override *string) (string, error) {
	c.Lock()
	defer c.Unlock()

	if override != nil {
		log.Println("Using token override: '" + *override + "'")
		return *override, nil
	}

	if time.Now().Before(c.expiry) && c.value != "" {
		return c.value, nil
	}

	log.Println("Getting token from metadata for " + backendURL)
	tok, err := metadata.Get("instance/service-accounts/default/identity?audience=" + backendURL)
	if err != nil {
		return "", err
	}

	parts := strings.Split(tok, ".")
	if len(parts) < 2 {
		return tok, nil
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		log.Printf("Failed to decode JWT payload: %v", err)
		return tok, nil
	}

	data := map[string]interface{}{}
	json.Unmarshal(payload, &data)
	ttl := time.Minute
	if exp, ok := data["exp"].(float64); ok {
		ttl = time.Until(time.Unix(int64(exp)-60, 0))
		if ttl < 0 {
			ttl = 0
		}
	}

	c.value = tok
	c.expiry = time.Now().Add(ttl)
	return tok, nil
}
