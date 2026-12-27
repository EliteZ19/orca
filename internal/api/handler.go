package api

import (
	"crypto/subtle"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/netip"
	"strconv"

	"github.com/EliteZ19/orca/internal/scheduler"
	"github.com/EliteZ19/orca/internal/service"
	"github.com/EliteZ19/orca/internal/storage"
	"github.com/EliteZ19/orca/pkg/bitmap"
	"github.com/EliteZ19/orca/pkg/types"
)

type apiConfig struct {
	storage storage.Storage
	portMap *bitmap.Bitmap
	token   string
	sched   *scheduler.Scheduler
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
			sendReponse(w, http.StatusUnauthorized, nil)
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

func (cfg *apiConfig) getWorkHandler(w http.ResponseWriter, r *http.Request) {
	nodeName := r.PathValue("name")

	payload, code, err := service.GetNodeWork(cfg.storage, r.Context(), nodeName)
	if err != nil {
		log.Printf("%v", err)
	} else if payload == nil {
		payload := []byte("{}")
		sendReponse(w, code, payload)
		return
	}

	sendReponse(w, code, payload)
}

func (cfg *apiConfig) listServicesHandler(w http.ResponseWriter, r *http.Request) {

	payload, code, err := service.ListServices(cfg.storage, r.Context())
	if err != nil {
		log.Printf("%v", err)
	}

	sendReponse(w, code, payload)
}

func (cfg *apiConfig) getServiceHandler(w http.ResponseWriter, r *http.Request) {
	serviceName := r.PathValue("name")

	payload, code, err := service.GetService(cfg.storage, r.Context(), serviceName)
	if err != nil {
		log.Printf("%v", err)
	} else if payload == nil {
		payload := []byte("{}")
		sendReponse(w, code, payload)
		return
	}

	sendReponse(w, code, payload)
}

func (cfg *apiConfig) deployServiceHandler(w http.ResponseWriter, r *http.Request) {
	body := types.Service{}

	if err := getRequest(r, &body); err != nil {
		log.Printf("%v", err)
		sendReponse(w, http.StatusBadRequest, nil)
		return
	}

	code, err := service.DeployService(cfg.storage, r.Context(), cfg.portMap, cfg.sched, body)
	if err != nil {
		log.Printf("%v", err)
	}

	sendReponse(w, code, nil)
}

func (cfg *apiConfig) deleteServiceHandler(w http.ResponseWriter, r *http.Request) {
	serviceName := r.PathValue("name")

	code, err := service.DeleteService(cfg.storage, r.Context(), serviceName, cfg.portMap)
	if err != nil {
		log.Printf("%v", err)
	}

	sendReponse(w, code, nil)
}

func (cfg *apiConfig) listReplicasHandler(w http.ResponseWriter, r *http.Request) {

	payload, code, err := service.ListReplicas(cfg.storage, r.Context())
	if err != nil {
		log.Printf("%v", err)
	}

	sendReponse(w, code, payload)
}

func (cfg *apiConfig) getReplicaHandler(w http.ResponseWriter, r *http.Request) {
	replicaID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Printf("%v", err)
		sendReponse(w, http.StatusInternalServerError, nil)
		return
	}

	payload, code, err := service.GetReplica(cfg.storage, r.Context(), replicaID)
	if err != nil {
		log.Printf("%v", err)
	} else if payload == nil {
		payload := []byte("{}")
		sendReponse(w, code, payload)
		return
	}

	sendReponse(w, code, payload)

}

func (cfg *apiConfig) deleteReplicaHandler(w http.ResponseWriter, r *http.Request) {
	replicaID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Printf("%v", err)
		sendReponse(w, http.StatusInternalServerError, nil)
		return
	}

	code, err := service.DeleteReplica(cfg.storage, r.Context(), replicaID)
	if err != nil {
		log.Printf("%v", err)
	}

	sendReponse(w, code, nil)
}

func (cfg *apiConfig) listNodesHandler(w http.ResponseWriter, r *http.Request) {

	payload, code, err := service.ListNodes(cfg.storage, r.Context())
	if err != nil {
		log.Printf("%v", err)
	}

	sendReponse(w, code, payload)
}

func (cfg *apiConfig) getNodeHandler(w http.ResponseWriter, r *http.Request) {
	nodeName := r.PathValue("name")

	payload, code, err := service.GetNode(cfg.storage, r.Context(), nodeName)
	if err != nil {
		log.Printf("%v", err)
	} else if payload == nil {
		payload := []byte("{}")
		sendReponse(w, code, payload)
		return
	}

	sendReponse(w, code, payload)
}

func (cfg *apiConfig) deleteNodeHandler(w http.ResponseWriter, r *http.Request) {
	nodeName := r.PathValue("name")

	code, err := service.DeleteNode(cfg.storage, r.Context(), nodeName)
	if err != nil {
		log.Printf("%v", err)
	}

	sendReponse(w, code, nil)
}

func (cfg *apiConfig) registerHandler(w http.ResponseWriter, r *http.Request) {
	node := types.Node{}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		log.Printf("%v", err)
		sendReponse(w, http.StatusInternalServerError, nil)
		return
	}
	node.Address = host

	if err := getRequest(r, &node); err != nil {
		log.Printf("%v", err)
		sendReponse(w, http.StatusBadRequest, nil)
		return
	}

	if _, err := netip.ParseAddr(node.Address); err != nil {
		sendReponse(w, http.StatusBadRequest, nil)
		return
	}

	payload, code, err := service.RegisterNode(cfg.storage, r.Context(), node)
	if err != nil {
		log.Printf("%s", err)
	} else {
		log.Printf("Node Registered Successfully: %s (%s)", node.Name, node.Address)
	}

	sendReponse(w, code, payload)
}

func (cfg *apiConfig) heartBeatHandler(w http.ResponseWriter, r *http.Request) {
	nodeName := r.PathValue("name")

	var heartBeat types.HeartBeat

	if err := getRequest(r, &heartBeat); err != nil {
		log.Printf("%v", err)
		sendReponse(w, http.StatusBadRequest, nil)
		return
	}

	if _, err := netip.ParseAddr(heartBeat.Address); err != nil {
		sendReponse(w, http.StatusBadRequest, nil)
		return
	}

	code, err := service.NodeHeartBeat(cfg.storage, r.Context(), nodeName, heartBeat)
	if err != nil {
		log.Printf("%v", err)
	}

	sendReponse(w, code, nil)
}

func (cfg *apiConfig) showTokenHandler(w http.ResponseWriter, r *http.Request) {
	token, err := cfg.storage.GetToken(r.Context())
	if err != nil {
		log.Printf("%s : %v", r.RemoteAddr, err)
		sendReponse(w, http.StatusInternalServerError, nil)
		return
	}

	if token == "" {
		sendReponse(w, http.StatusInternalServerError, nil)
		return
	}

	payload := struct {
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

func getRequest(r *http.Request, v any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	return decoder.Decode(v)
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
