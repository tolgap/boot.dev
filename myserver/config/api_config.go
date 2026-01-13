package config

import (
	"net/http"
	"os"
	"sync/atomic"
)

type ApiConfig struct {
	ServerHits atomic.Int32
	Platform   string
	JWTSecret  string
	PolkaKey   string
}

func (cfg *ApiConfig) ResetMetricsInc() {
	cfg.ServerHits.Store(0)
}

func (cfg *ApiConfig) MiddlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.ServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func NewApiConfig() *ApiConfig {
	return &ApiConfig{
		Platform:  os.Getenv("PLATFORM"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		PolkaKey:  os.Getenv("POLKA_KEY"),
	}
}
