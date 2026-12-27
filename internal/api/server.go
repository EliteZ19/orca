package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/EliteZ19/orca/internal/scheduler"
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
		sched: &scheduler.Scheduler{
			S: serverOpt.Storage,
		},
	}

	mux.HandleFunc("GET /api/v1/ping", apiCfg.pingHandler)
	mux.Handle("POST /api/v1/token/show", apiCfg.middlewareIsLoopBack(http.HandlerFunc(apiCfg.showTokenHandler)))
	mux.Handle("POST /api/v1/nodes/register", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.registerHandler)))
	mux.Handle("POST /api/v1/nodes/{name}/heartbeat", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.heartBeatHandler)))
	mux.Handle("GET /api/v1/nodes", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.listNodesHandler)))
	mux.Handle("GET /api/v1/nodes/{name}", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.getNodeHandler)))
	mux.Handle("DELETE /api/v1/nodes/{name}", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.deleteNodeHandler)))
	mux.Handle("POST /api/v1/services", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.deployServiceHandler)))
	mux.Handle("GET /api/v1/services", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.listServicesHandler)))
	mux.Handle("GET /api/v1/services/{name}", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.getServiceHandler)))
	mux.Handle("DELETE /api/v1/services/{name}", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.deleteServiceHandler)))
	mux.Handle("GET /api/v1/pods", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.listReplicasHandler)))
	mux.Handle("GET /api/v1/pods/{id}", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.getReplicaHandler)))
	mux.Handle("DELETE /api/v1/pods/{name}", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.deleteReplicaHandler)))
	mux.Handle("GET /api/v1/work/{name}", apiCfg.middlewareAuth(http.HandlerFunc(apiCfg.getWorkHandler)))

	return server, nil
}
