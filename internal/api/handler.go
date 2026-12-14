package api

import (
	"crypto/subtle"
	"encoding/json"
	"log"
	"net"
	"net/http"

	"github.com/EliteZ19/orca/internal/storage"
	"github.com/EliteZ19/orca/pkg/bitmap"
)

type apiConfig struct {
	storage storage.Storage
	portMap *bitmap.Bitmap
	token   string
}

func (cfg *apiConfig) middlewareIsLoopBack(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			log.Printf("%v", err)
			sendReponse(w, http.StatusInternalServerError, nil)
			return
		}
		if !net.ParseIP(host).IsLoopback() {
			sendReponse(w, http.StatusForbidden, nil)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) middlewareAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		clientToken, err := GetBearerToken(r)
		if err != nil {
			log.Printf("%v", err)
			sendReponse(w, http.StatusInternalServerError, nil)
			return
		}

		if val := subtle.ConstantTimeCompare([]byte(cfg.token), []byte(clientToken)); val == 0 {
			payload := struct {
				Error string `json:"error"`
			}{
				Error: "Not A valid Bearer Token",
			}
			sendReponse(w, http.StatusUnauthorized, payload)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) showTokenHandler(w http.ResponseWriter, r *http.Request) {
	token, err := cfg.storage.GetToken(r.Context())
	if err != nil {
		log.Printf("%v", err)
		sendReponse(w, http.StatusInternalServerError, nil)
		return
	}

	if token == "" {
		sendReponse(w, http.StatusInternalServerError, nil)
		return
	}

	payload := struct{
		ApiToken string `json:"api_token"`
	}{
		ApiToken: token,
	}

	sendReponse(w, http.StatusOK, payload)
}

func (cfg *apiConfig) pingHandler(w http.ResponseWriter, r *http.Request) {
	payload := struct {
		Ok bool `json:"ok"`
	}{
		Ok: true,
	}

	sendReponse(w, http.StatusOK, payload)
}

func sendReponse(w http.ResponseWriter, code int, payload any) {
	if payload == nil {
		w.WriteHeader(code)
		return
	}
	res, err := json.Marshal(payload)
	if err != nil {
		log.Printf("%v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(res)
}
