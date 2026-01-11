package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/tolgap/myserver/internal/database"
	"github.com/tolgap/myserver/response"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	platform       string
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
	godotenv.Load()

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)

	if err != nil {
		panic(err)
	}

	dbQueries := database.New(db)

	servemux := http.NewServeMux()
	server := &http.Server{
		Addr:    ":8080",
		Handler: servemux,
	}

	cfg := &apiConfig{
		platform: os.Getenv("PLATFORM"),
	}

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
		type payload struct {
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
			response.RespondWithError(w, 500, msg)
			return
		}

		responsePayload := payload{
			Valid: false,
		}

		w.Header().Set("Content-Type", "application/json")

		if len(params.Body) > 140 {
			response.RespondWithJSON(w, 400, responsePayload)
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
		responsePayload.Valid = true
		responsePayload.CleanedBody = cleanedBody

		response.RespondWithJSON(w, 200, responsePayload)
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
		if cfg.platform != "dev" {
			response.RespondWithError(w, 403, "Forbidden")
			return
		}

		cfg.resetMetricsInc()
		err := dbQueries.ResetUsers(r.Context())
		if err != nil {
			response.RespondWithError(w, 500, err.Error())
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	servemux.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		type userParams struct {
			Email string `json:"email"`
		}

		var params userParams
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&params); err != nil {
			response.RespondWithError(w, 500, err.Error())
			return
		}

		user, err := dbQueries.CreateUser(r.Context(), params.Email)
		if err != nil {
			response.RespondWithError(w, 500, err.Error())
			return
		}

		payload := fromDatabase(&user)
		response.RespondWithJSON(w, 201, payload)
	})

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
