package users

import (
	"encoding/json"
	"net/http"

	"github.com/tolgap/myserver/config"
	"github.com/tolgap/myserver/internal/database"
	"github.com/tolgap/myserver/response"
)

type UserHandler struct {
	Cfg       *config.ApiConfig
	DbQueries *database.Queries
}

type userCreateParams struct {
	Email string `json:"email"`
}

func (h *UserHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var params userCreateParams
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	user, err := h.DbQueries.CreateUser(r.Context(), params.Email)
	if err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	payload := fromDatabase(&user)
	response.RespondWithJSON(w, 201, payload)
}

func (h *UserHandler) ResetHandler(w http.ResponseWriter, r *http.Request) {
	if h.Cfg.Platform != "dev" {
		response.RespondWithError(w, 403, "Forbidden")
		return
	}

	h.Cfg.ResetMetricsInc()
	err := h.DbQueries.ResetUsers(r.Context())
	if err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	w.Write([]byte("OK"))
}
