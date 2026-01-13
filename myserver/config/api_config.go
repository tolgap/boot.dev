package config

import (
	"net/http"
	"sync/atomic"
)

type ApiConfig struct {
	ServerHits atomic.Int32
	Platform   string
	JWTSecret  string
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
