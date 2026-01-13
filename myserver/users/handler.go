package users

import (
	"encoding/json"
	"net/http"

	"github.com/tolgap/myserver/config"
	"github.com/tolgap/myserver/internal/auth"
	"github.com/tolgap/myserver/internal/database"
	"github.com/tolgap/myserver/response"
)

type UserHandler struct {
	Cfg       *config.ApiConfig
	DbQueries *database.Queries
}

type userCreateParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userUpdateParams struct {
	userCreateParams
}

func (h *UserHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var params userCreateParams
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	user, err := h.DbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	payload := FromDatabase(&user)
	response.RespondWithJSON(w, 201, payload)
}

func (h *UserHandler) UpdateHandler(w http.ResponseWriter, r *http.Request) {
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

	var params userUpdateParams
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	err = h.DbQueries.UpdateUserPassword(r.Context(), database.UpdateUserPasswordParams{
		ID:             userID,
		Email:          params.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		response.RespondWithError(w, 400, err.Error())
		return
	}

	updatedUser, err := h.DbQueries.GetUserById(r.Context(), userID)
	if err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	payload := FromDatabase(&updatedUser)
	response.RespondWithJSON(w, 200, payload)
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
