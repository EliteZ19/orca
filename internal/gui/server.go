package gui

import (
	"fmt"
	"net/http"
	"strings"
)

func NewGUIServer(guiAddress string) (*http.Server, error) {

	mux := http.NewServeMux()

	if strings.Count(guiAddress, ".") > 3 {
		return nil, fmt.Errorf("Invalid GUI Bind Address")
	} else if !strings.Contains(guiAddress, ":") {
		guiAddress += ":9000"
	} else if strings.Count(guiAddress, ":") > 1 {
		return nil, fmt.Errorf("Invalid GUI Bind Address")
	}

	server := &http.Server{
		Addr:    guiAddress,
		Handler: mux,
	}

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/html; charset=UTF-8")
		w.WriteHeader(http.StatusOK)
		w.Write(fmt.Appendf(nil, `
			<!DOCTYPE html>
			<html lang="en">
			<head><title>Dashboard</title></head>
			<body>Orca GUI</body>
			</html>
		`))
	})

	return server, nil
}
