package response

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func RespondWithJSON(w http.ResponseWriter, httpCode int, payload any) {
	data, _ := json.Marshal(payload)

	w.WriteHeader(httpCode)
	w.Write(data)
}

func RespondWithError(w http.ResponseWriter, httpCode int, msg string) {
	responseBody := ErrorResponse{
		Error: msg,
	}

	fmt.Printf("error handling request: %s\n", msg)
	RespondWithJSON(w, httpCode, responseBody)
}
