package service

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/EliteZ19/orca/internal/storage"
	"github.com/EliteZ19/orca/pkg/types"
)

func GetReplica(s storage.Storage, ctx context.Context, replicaID int) (*types.Replica, int, error) {

	replica, err := s.GetReplica(ctx, replicaID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, http.StatusNotFound, nil
		}
		return nil, http.StatusInternalServerError, err
	}

	return replica, http.StatusOK, nil
}

func ListReplicas(s storage.Storage, ctx context.Context) ([]types.Replica, int, error) {

	replicas, err := s.ListReplicas(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return []types.Replica{}, http.StatusNotFound, nil
		}
		return nil, http.StatusInternalServerError, err
	}

	return replicas, http.StatusOK, nil
}

func DeleteReplica(s storage.Storage, ctx context.Context, replicaID int) (int, error) {

	if err := s.DeleteReplica(ctx, replicaID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return http.StatusNotFound, nil
		}
		return http.StatusInternalServerError, err
	}

	return http.StatusNoContent, nil
}
