package auth

import (
	"fmt"
	"net/http"
	"regexp"
)

func GetAPIKey(headers http.Header) (string, error) {
	header := headers.Get("Authorization")
	if header == "" {
		return "", fmt.Errorf("no authorization header")
	}

	bearerRegex, err := regexp.Compile("^ApiKey (.+)")
	if err != nil {
		panic(err)
	}

	matches := bearerRegex.FindStringSubmatch(header)
	if len(matches) < 2 {
		return "", fmt.Errorf("no ApiKey in authorization header")
	}

	return matches[1], nil
}
