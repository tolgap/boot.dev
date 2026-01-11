package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) resetMetricsInc() {
	cfg.fileserverHits.Store(0)
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func main() {
	servemux := http.NewServeMux()
	server := &http.Server{
		Addr:    ":8080",
		Handler: servemux,
	}

	cfg := &apiConfig{}

	handler := http.FileServer(http.Dir("."))
	servemux.Handle("/app/", http.StripPrefix("/app", cfg.middlewareMetricsInc(handler)))

	servemux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	servemux.HandleFunc("GET /api/metrics", func(w http.ResponseWriter, r *http.Request) {
		hits := fmt.Sprintf("Hits: %d", cfg.fileserverHits.Load())

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte(hits))
	})

	servemux.HandleFunc("POST /api/reset", func(w http.ResponseWriter, r *http.Request) {
		cfg.resetMetricsInc()

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
