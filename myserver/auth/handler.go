package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/tolgap/myserver/config"
	"github.com/tolgap/myserver/internal/auth"
	"github.com/tolgap/myserver/internal/database"
	"github.com/tolgap/myserver/response"
	"github.com/tolgap/myserver/users"
)

type AuthHandler struct {
	DbQueries *database.Queries
	Cfg       *config.ApiConfig
}

type authLoginParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authLoginPayload struct {
	users.User
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

type authRefreshPayload struct {
	Token string `json:"token"`
}

func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var params authLoginParams
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	user, err := h.DbQueries.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		response.RespondWithError(w, 404, err.Error())
		return
	}

	match, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if err != nil || !match {
		response.RespondWithError(w, 401, "invalid username or password")
		return
	}

	accessToken, err := auth.MakeJWT(user.ID, h.Cfg.JWTSecret)
	if err != nil {
		fmt.Printf("error generating JWT: %v", err)
		response.RespondWithError(w, 401, err.Error())
		return
	}

	refreshTokenString, err := auth.MakeRefreshToken()
	if err != nil {
		fmt.Printf("error generating refresh token: %v", err)
		response.RespondWithError(w, 500, err.Error())
		return
	}

	refreshToken, err := h.DbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refreshTokenString,
		UserID:    user.ID,
		ExpiresAt: time.Now().UTC().AddDate(0, 0, 60),
	})

	payload := getAuthLoginPayload(&user, accessToken, refreshToken)
	response.RespondWithJSON(w, 200, payload)
}

func (h *AuthHandler) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	refreshTokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		response.RespondWithError(w, 401, err.Error())
		return
	}

	user, err := h.DbQueries.GetUserByRefreshToken(r.Context(), refreshTokenString)
	if err != nil {
		response.RespondWithError(w, 401, err.Error())
		return
	}

	accessToken, err := auth.MakeJWT(user.ID, h.Cfg.JWTSecret)
	if err != nil {
		fmt.Printf("error generating JWT: %v", err)
		response.RespondWithError(w, 401, err.Error())
		return
	}

	payload := &authRefreshPayload{
		Token: accessToken,
	}
	response.RespondWithJSON(w, 200, payload)
}

func (h *AuthHandler) RevokeHandler(w http.ResponseWriter, r *http.Request) {
	refreshTokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		response.RespondWithError(w, 401, err.Error())
		return
	}

	err = h.DbQueries.RevokeRefreshToken(r.Context(), refreshTokenString)
	if err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}

	w.WriteHeader(204)
}

func getAuthLoginPayload(u *database.User, accessToken string, refreshToken database.RefreshToken) authLoginPayload {
	userFromDatabase := users.FromDatabase(u)

	return authLoginPayload{
		User:         userFromDatabase,
		Token:        accessToken,
		RefreshToken: refreshToken.Token,
	}
}
