package main

import (
	"encoding/json"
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

	servemux.HandleFunc("POST /api/validate_chirp", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		type parameters struct {
			Body string `json:"body"`
		}
		type response struct {
			Valid bool   `json:"valid"`
			Error string `json:"error"`
		}

		params := parameters{}
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&params); err != nil {
			fmt.Printf("Error decoding parameters %s: ", err)
			w.WriteHeader(500)
			return
		}

		responseBody := response{
			Valid: false,
		}

		w.Header().Set("Content-Type", "application/json")

		if len(params.Body) > 140 {
			fmt.Printf("Chirp is too long: %s", params.Body)
			data, _ := json.Marshal(responseBody)
			w.WriteHeader(400)
			w.Write(data)
			return
		}

		fmt.Printf("Chrip is valid: %s", params.Body)
		responseBody.Valid = true
		data, _ := json.Marshal(responseBody)
		w.WriteHeader(200)
		w.Write(data)
	})

	servemux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, r *http.Request) {
		html := fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.fileserverHits.Load())

		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(200)
		w.Write([]byte(html))
	})

	servemux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, r *http.Request) {
		cfg.resetMetricsInc()

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
