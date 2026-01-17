package auth

import (
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func MakeJWT(userID uuid.UUID, secret string) (string, error) {
	issuedAt := time.Now().UTC()
	expiresAt := issuedAt.Add(1 * time.Hour)

	claims := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(expiresAt),
		Issuer:    "chirpy",
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		Subject:   userID.String(),
	})

	return claims.SignedString([]byte(secret))
}

func ValidateJWT(tokenString string, secret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return uuid.Nil, err
	}

	subject, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.Nil, fmt.Errorf("subject claim not found in JWT")
	}

	return uuid.Parse(subject)
}

func GetBearerToken(headers http.Header) (string, error) {
	header := headers.Get("Authorization")
	if header == "" {
		return "", fmt.Errorf("no authorization header")
	}

	bearerRegex, err := regexp.Compile("^Bearer (.+)")
	if err != nil {
		panic(err)
	}

	matches := bearerRegex.FindStringSubmatch(header)
	if len(matches) < 2 {
		return "", fmt.Errorf("no Bearer token in header")
	}

	return matches[1], nil
}
