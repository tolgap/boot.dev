package webhook

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/tolgap/myserver/config"
	"github.com/tolgap/myserver/internal/auth"
	"github.com/tolgap/myserver/internal/database"
	"github.com/tolgap/myserver/response"
)

const userUpgradedEvent = "user.upgraded"

type WebhookHandler struct {
	Cfg       *config.ApiConfig
	DbQueries *database.Queries
}

type webhookParams struct {
	Event string `json:"event"`
	Data  struct {
		UserId string `json:"user_id"`
	} `json:"data"`
}

func (h *WebhookHandler) HandleEvent(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		response.RespondWithError(w, 401, err.Error())
		return
	}

	if apiKey != h.Cfg.PolkaKey {
		response.RespondWithError(w, 401, "wrong api key for webhook")
		return
	}

	params := webhookParams{}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		msg := fmt.Sprintf("Error decoding parameters %s: ", err)
		fmt.Println(msg)
		response.RespondWithError(w, 500, msg)
		return
	}

	switch params.Event {
	case userUpgradedEvent:
		fmt.Printf("upgrading user to chirpy red: %s\n", params.Data.UserId)
		err := h.upgradeUser(params.Data.UserId, r)
		if err != nil {
			response.RespondWithError(w, 404, err.Error())
			return
		}

		w.WriteHeader(204)
	default:
		w.WriteHeader(204)
	}
}

func (h *WebhookHandler) upgradeUser(userID string, r *http.Request) error {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return err
	}

	_, err = h.DbQueries.GetUserById(r.Context(), userUUID)
	if err != nil {
		return err
	}

	err = h.DbQueries.MarkUserChirpyRed(r.Context(), userUUID)
	if err != nil {
		return err
	}

	return nil
}
