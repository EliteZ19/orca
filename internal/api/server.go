package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/EliteZ19/orca/internal/storage"
	"github.com/EliteZ19/orca/pkg/bitmap"
)

type ServerOptions struct {
	BindAddress string
	Storage     storage.Storage
	PortMap     *bitmap.Bitmap
	Token       string
}

func NewAPIServer(serverOpt ServerOptions) (*http.Server, error) {

	mux := http.NewServeMux()

	bindAddress := serverOpt.BindAddress

	if strings.Count(bindAddress, ".") > 3 {
		return nil, fmt.Errorf("Invalid Bind Address")
	} else if !strings.Contains(bindAddress, ":") {
		bindAddress += ":9001"
	} else if strings.Count(bindAddress, ":") > 1 {
		return nil, fmt.Errorf("Invalid Bind Address")
	}

	server := &http.Server{
		Addr:    bindAddress,
		Handler: mux,
	}

	apiCfg := &apiConfig{
		storage: serverOpt.Storage,
		portMap: serverOpt.PortMap,
		token:   serverOpt.Token,
	}

	mux.HandleFunc("GET /api/v1/ping", apiCfg.pingHandler)
	mux.Handle("POST /api/v1/token/show", apiCfg.middlewareIsLoopBack(http.HandlerFunc(apiCfg.showTokenHandler)))

	return server, nil
}
