package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/tolgap/myserver/auth"
	"github.com/tolgap/myserver/chirps"
	"github.com/tolgap/myserver/config"
	"github.com/tolgap/myserver/internal/database"
	"github.com/tolgap/myserver/users"
	"github.com/tolgap/myserver/webhook"
)

func main() {
	godotenv.Load()

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)

	if err != nil {
		panic(err)
	}

	cfg := &config.ApiConfig{
		Platform:  os.Getenv("PLATFORM"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}

	dbQueries := database.New(db)

	userHandler := users.UserHandler{
		DbQueries: dbQueries,
		Cfg:       cfg,
	}
	chirpHandler := chirps.ChirpHandler{
		DbQueries: dbQueries,
		Cfg:       cfg,
	}
	authHandler := auth.AuthHandler{
		DbQueries: dbQueries,
		Cfg:       cfg,
	}
	webhookHandler := webhook.WebhookHandler{
		DbQueries: dbQueries,
		Cfg:       cfg,
	}

	servemux := http.NewServeMux()
	server := &http.Server{
		Addr:    ":8080",
		Handler: servemux,
	}

	handler := http.FileServer(http.Dir("."))

	servemux.Handle("/app/", http.StripPrefix("/app", cfg.MiddlewareMetricsInc(handler)))

	servemux.HandleFunc("POST /admin/reset", userHandler.ResetHandler)

	servemux.HandleFunc("POST /api/polka/webhooks", webhookHandler.HandleEvent)

	servemux.HandleFunc("POST /api/users", userHandler.CreateHandler)
	servemux.HandleFunc("PUT /api/users", userHandler.UpdateHandler)

	servemux.HandleFunc("GET /api/chirps/{chirpID}", chirpHandler.ShowHandler)
	servemux.HandleFunc("GET /api/chirps", chirpHandler.IndexHandler)
	servemux.HandleFunc("POST /api/chirps", chirpHandler.CreateHandler)
	servemux.HandleFunc("DELETE /api/chirps/{chirpID}", chirpHandler.DeleteHandler)

	servemux.HandleFunc("POST /api/login", authHandler.LoginHandler)
	servemux.HandleFunc("POST /api/refresh", authHandler.RefreshHandler)
	servemux.HandleFunc("POST /api/revoke", authHandler.RevokeHandler)

	servemux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	servemux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, r *http.Request) {
		html := fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.ServerHits.Load())

		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(200)
		w.Write([]byte(html))
	})

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
