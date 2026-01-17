package chirps

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/tolgap/myserver/config"
	"github.com/tolgap/myserver/internal/auth"
	"github.com/tolgap/myserver/internal/database"
	"github.com/tolgap/myserver/response"
)

type ChirpHandler struct {
	DbQueries *database.Queries
	Cfg       *config.ApiConfig
}

type chirpCreateParams struct {
	Body string `json:"body"`
}

func (h *ChirpHandler) IndexHandler(w http.ResponseWriter, r *http.Request) {
	authorID := r.URL.Query().Get("author_id")

	sortDirection := r.URL.Query().Get("sort")
	if sortDirection == "" {
		sortDirection = "asc"
	}

	fmt.Printf("sorting by: %s", sortDirection)

	var chirps []database.Chirp
	var err error
	if authorID != "" {
		authorUUID, _ := uuid.Parse(authorID)
		chirps, err = h.DbQueries.GetUserChirps(r.Context(), authorUUID)
		if err != nil {
			response.RespondWithError(w, 500, err.Error())
			return
		}
	} else {
		chirps, err = h.DbQueries.GetChirps(r.Context())
		if err != nil {
			response.RespondWithError(w, 500, err.Error())
			return
		}
	}

	sort.Slice(chirps, func(i, j int) bool {
		createdAt1 := chirps[i].CreatedAt
		createdAt2 := chirps[j].CreatedAt

		if sortDirection == "desc" {
			return createdAt1.After(createdAt2)
		} else {
			return createdAt1.Before(createdAt2)
		}
	})

	payload := []Chirp{}
	for _, chirp := range chirps {
		payload = append(payload, fromDatabase(&chirp))
	}
	response.RespondWithJSON(w, 200, payload)
}

func (h *ChirpHandler) ShowHandler(w http.ResponseWriter, r *http.Request) {
	chirpID := r.PathValue("chirpID")
	uuidID, err := uuid.Parse(chirpID)
	if err != nil {
		response.RespondWithError(w, 400, err.Error())
		return
	}

	fmt.Printf("looking up chirp: %s\n", uuidID)

	chirp, err := h.DbQueries.GetChirp(r.Context(), uuidID)
	if err != nil {
		response.RespondWithError(w, 404, err.Error())
		return
	}

	payload := fromDatabase(&chirp)
	response.RespondWithJSON(w, 200, payload)
}

func (h *ChirpHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		response.RespondWithError(w, 401, err.Error())
		return
	}

	userID, err := auth.ValidateJWT(tokenString, h.Cfg.JWTSecret)
	if err != nil {
		response.RespondWithError(w, 401, err.Error())
		return
	}

	params := chirpCreateParams{}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		msg := fmt.Sprintf("Error decoding parameters %s: ", err)
		fmt.Println(msg)
		response.RespondWithError(w, 500, msg)
		return
	}

	if len(params.Body) > 140 {
		response.RespondWithJSON(w, 400, "error chirp body should be no more than 140")
		return
	}
	cleanedBody := removeProfaneFromBody(params.Body)

	chirp, err := h.DbQueries.CreateChirp(r.Context(), database.CreateChirpParams{
		UserID: userID,
		Body:   cleanedBody,
	})

	if err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	payload := fromDatabase(&chirp)
	response.RespondWithJSON(w, http.StatusCreated, payload)
}

func (h *ChirpHandler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		response.RespondWithError(w, 401, err.Error())
		return
	}

	userID, err := auth.ValidateJWT(tokenString, h.Cfg.JWTSecret)
	if err != nil {
		response.RespondWithError(w, 401, err.Error())
		return
	}

	chirpUUID, _ := uuid.Parse(r.PathValue("chirpID"))
	chirp, err := h.DbQueries.GetChirp(r.Context(), chirpUUID)

	if err != nil {
		fmt.Printf("error chirp not found ID: %s\n", chirpUUID)
		response.RespondWithError(w, 404, err.Error())
		return
	}

	if chirp.UserID != userID {
		fmt.Printf("error chirp does not belong to user: %s\n", userID)
		response.RespondWithError(w, 403, "Unauthorized")
		return
	}

	if err := h.DbQueries.DeleteChirp(r.Context(), chirpUUID); err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	w.WriteHeader(204)
}

func removeProfaneFromBody(body string) string {
	profaneWords := []string{
		"kerfuffle",
		"sharbert",
		"fornax",
	}

	words := strings.Split(body, " ")
	for i, word := range words {
		wordLower := strings.ToLower(word)
		for _, profaneWord := range profaneWords {
			if wordLower == profaneWord {
				words[i] = "****"
			}
		}
	}

	return strings.Join(words, " ")
}
