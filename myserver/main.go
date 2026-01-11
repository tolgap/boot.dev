package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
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
			Valid       bool   `json:"valid"`
			CleanedBody string `json:"cleaned_body"`
		}

		profaneWords := []string{
			"kerfuffle",
			"sharbert",
			"fornax",
		}

		params := parameters{}
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&params); err != nil {
			msg := fmt.Sprintf("Error decoding parameters %s: ", err)
			fmt.Println(msg)
			respondWithError(w, 500, msg)
			return
		}

		responseBody := response{
			Valid: false,
		}

		w.Header().Set("Content-Type", "application/json")

		if len(params.Body) > 140 {
			respondWithJSON(w, 400, responseBody)
			return
		}

		words := strings.Split(params.Body, " ")
		for i, word := range words {
			wordLower := strings.ToLower(word)
			for _, profaneWord := range profaneWords {
				if wordLower == profaneWord {
					words[i] = "****"
				}
			}
		}
		cleanedBody := strings.Join(words, " ")

		fmt.Printf("Chirp is valid: %s", params.Body)
		responseBody.Valid = true
		responseBody.CleanedBody = cleanedBody

		respondWithJSON(w, 200, responseBody)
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

func respondWithJSON(w http.ResponseWriter, httpCode int, payload any) {
	data, _ := json.Marshal(payload)
	w.WriteHeader(httpCode)
	w.Write(data)
}

func respondWithError(w http.ResponseWriter, httpCode int, msg string) {
	type errorResponse struct {
		Error string `json:"error"`
	}

	responseBody := errorResponse{
		Error: msg,
	}

	fmt.Printf("error handling request: %s\n", msg)
	respondWithJSON(w, httpCode, responseBody)
}
