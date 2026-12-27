package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/EliteZ19/orca/internal/storage"
	"github.com/EliteZ19/orca/pkg/types"
)

func RegisterNode(s storage.Storage, ctx context.Context, node types.Node) (*types.Node, int, error) {

	node.Status = types.NotReady
	node.DockerOk = false
	now := time.Now()
	node.LastSeen = now
	node.NotReadySince = &now

	checNode, err := s.GetNode(ctx, node.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			stored, err := s.UpsertNode(ctx, node)
			if err != nil {
				return nil, http.StatusInternalServerError, err
			}
			return stored, http.StatusCreated, nil
		}
		return nil, http.StatusInternalServerError, err
	}

	if node.Address != checNode.Address {
		err := fmt.Errorf("Node Conflict with existing Node: %s (%s), registered address %s, remove the node entry to re register with new address", node.Name, node.Address, checNode.Address)
		return nil, http.StatusConflict, err
	}

	stored, err := s.UpsertNode(ctx, node)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	return stored, http.StatusOK, nil
}

func GetNode(s storage.Storage, ctx context.Context, nodeName string) (*types.Node, int, error) {

	node, err := s.GetNode(ctx, nodeName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, http.StatusNotFound, nil
		}
		return nil, http.StatusInternalServerError, err
	}

	return node, http.StatusOK, nil
}

func ListNodes(s storage.Storage, ctx context.Context) ([]types.Node, int, error) {

	nodes, err := s.ListNodes(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return []types.Node{}, http.StatusNotFound, nil
		}
		return nil, http.StatusInternalServerError, err
	}

	return nodes, http.StatusOK, nil
}

func DeleteNode(s storage.Storage, ctx context.Context, nodeName string) (int, error) {

	if err := s.DeleteNode(ctx, nodeName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return http.StatusNotFound, nil
		}
		return http.StatusInternalServerError, err
	}

	return http.StatusNoContent, nil
}

func NodeHeartBeat(s storage.Storage, ctx context.Context, nodeName string, heartBeat types.HeartBeat) (int, error) {
	node, err := s.GetNode(ctx, nodeName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return http.StatusNotFound, nil
		}
		return http.StatusInternalServerError, err
	}

	if node.Address != heartBeat.Address {
		err := fmt.Errorf("HeartBeat from %s (%s) does not Match Address of Registered Node %s, Delete Stored entry of node to Re-register node with new address", nodeName, heartBeat.Address, node.Address)
		return http.StatusConflict, err
	}

	if err := s.RecordHeartBeat(ctx, nodeName, heartBeat); err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusOK, nil
}

func GetNodeWork(s storage.Storage, ctx context.Context, nodeName string) (*types.WorkResponse, int, error) {

	replicas, err := s.ListReplicasByNode(ctx, nodeName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, http.StatusNotFound, nil
		}
		return nil, http.StatusInternalServerError, err
	}

	response := &types.WorkResponse{
		Services: make(map[string]types.Service),
		Replicas: make(map[int]types.Replica),
	}

	for _, replica := range replicas {
		service, err := s.GetService(ctx, replica.ServiceName)
		if err != nil {
			return nil, http.StatusInternalServerError, err
		}

		if _, ok := response.Services[service.Name]; !ok {
			response.Services[service.Name] = *service
		}

		response.Replicas[replica.ID] = replica

	}

	return response, http.StatusOK, nil
}
