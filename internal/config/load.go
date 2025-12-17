// internal/config/load.go
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	HTTPPort int
	RPCURL   string
}

func Load() (Config, error) {
	portStr := getenv("HTTP_PORT", "8080")
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		return Config{}, fmt.Errorf("invalid HTTP_PORT: %q", portStr)
	}

	rpcURL := os.Getenv("RPC_URL")
	if rpcURL == "" {
		return Config{}, fmt.Errorf("missing required env var: RPC_URL")
	}

	return Config{
		HTTPPort: port,
		RPCURL:   rpcURL,
	}, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
