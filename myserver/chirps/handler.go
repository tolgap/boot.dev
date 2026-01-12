package chirps

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/tolgap/myserver/config"
	"github.com/tolgap/myserver/internal/database"
	"github.com/tolgap/myserver/response"
)

type ChirpHandler struct {
	DbQueries *database.Queries
	Cfg       *config.ApiConfig
}

type chirpValidateParams struct {
	Body string `json:"body"`
}
type chirpValidatePayload struct {
	Valid       bool   `json:"valid"`
	CleanedBody string `json:"cleaned_body"`
}

func (h *ChirpHandler) ValidateHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	params := chirpValidateParams{}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		msg := fmt.Sprintf("Error decoding parameters %s: ", err)
		fmt.Println(msg)
		response.RespondWithError(w, 500, msg)
		return
	}

	responsePayload := chirpValidatePayload{
		Valid: false,
	}

	w.Header().Set("Content-Type", "application/json")

	if len(params.Body) > 140 {
		response.RespondWithJSON(w, 400, responsePayload)
		return
	}

	cleanedBody := removeProfaneFromBody(params.Body)

	fmt.Printf("Chirp is valid: %s", params.Body)
	responsePayload.Valid = true
	responsePayload.CleanedBody = cleanedBody

	response.RespondWithJSON(w, 200, responsePayload)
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
