package api

import (
	"fmt"
	"net/http"
	"strings"
)

func GetBearerToken(r *http.Request) (string, error) {

	token := r.Header.Get("Authorization")

	if token == "" {
		return "", fmt.Errorf("No Authorization Token provided")
	}

	tokenSlice := strings.Split(token, " ")
	if len(tokenSlice) != 2 {
		return "", fmt.Errorf("Invalid Token Size or Format")
	}

	if tokenSlice[0] != "Bearer" {
		return "", fmt.Errorf("Not a Bearer Token")
	}

	tokenString := tokenSlice[1]

	return tokenString, nil
}
