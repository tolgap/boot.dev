package users

import (
	"encoding/json"
	"net/http"

	"github.com/tolgap/myserver/response"
)

type userParams struct {
	Email string `json:"email"`
}

func userCreateHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var params userParams
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		response.RespondWithError(w, 500, err.Error())
		return
	}
}
