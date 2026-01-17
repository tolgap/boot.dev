package auth

import (
	"crypto/rand"
	"encoding/hex"
)

func MakeRefreshToken() (string, error) {
	entropy := make([]byte, 256)
	_, err := rand.Read(entropy)

	if err != nil {
		return "", err
	}

	return hex.EncodeToString(entropy), nil
}
