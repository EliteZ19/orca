package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/EliteZ19/orca/internal/scheduler"
	"github.com/EliteZ19/orca/internal/storage"
	"github.com/EliteZ19/orca/pkg/bitmap"
	"github.com/EliteZ19/orca/pkg/types"
)

func GetService(s storage.Storage, ctx context.Context, serviceName string) (*types.Service, int, error) {

	service, err := s.GetService(ctx, serviceName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, http.StatusNotFound, nil
		}
		return nil, http.StatusInternalServerError, err
	}

	return service, http.StatusOK, nil
}

func ListServices(s storage.Storage, ctx context.Context) ([]types.Service, int, error) {

	services, err := s.ListServices(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return []types.Service{}, http.StatusNotFound, nil
		}
		return nil, http.StatusInternalServerError, err
	}

	return services, http.StatusOK, nil
}

func DeleteService(s storage.Storage, ctx context.Context, serviceName string, portMap *bitmap.Bitmap) (int, error) {

	service, err := s.GetService(ctx, serviceName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return http.StatusNotFound, nil
		}
		return http.StatusInternalServerError, err
	}

	if err := s.DeleteService(ctx, serviceName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return http.StatusNotFound, nil
		}
		return http.StatusInternalServerError, err
	}

	if service.ServicePort != nil {
		portMap.MarkFree(*service.ServicePort - 30000)
	}

	return http.StatusNoContent, nil
}

func DeployService(s storage.Storage, ctx context.Context, portMap *bitmap.Bitmap, sched *scheduler.Scheduler, service types.Service) (int, error) {

	if service.Name == "" {
		return http.StatusBadRequest, fmt.Errorf("The Service Name Cannot be empty")
	}

	if _, err := s.GetService(ctx, service.Name); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return http.StatusInternalServerError, err
		}
	} else {
		return http.StatusBadRequest, fmt.Errorf("The Service Name is already in use")
	}

	if service.Image == "" {
		return http.StatusBadRequest, fmt.Errorf("The Image cannot to be empty")
	}

	if service.Replicas <= 0 {
		return http.StatusInternalServerError, fmt.Errorf("The Replica count cannot be 0 or -ve")
	}

	if service.CpuMillis <= 0 {
		return http.StatusInternalServerError, fmt.Errorf("The CPU usage cannot be 0 or -ve")
	}

	if service.MemoryBytes <= 0 {
		return http.StatusInternalServerError, fmt.Errorf("The Memory usage cannot be 0 or -ve")
	}

	if service.ContainerPort != nil {
		if *service.ContainerPort <= 0 {
			return http.StatusInternalServerError, fmt.Errorf("The Container Port needs to be a valid port")
		}
	}

	if service.RestartPolicy != types.OnFailure && service.RestartPolicy != types.Always && service.RestartPolicy != types.Never {
		return http.StatusInternalServerError, fmt.Errorf("Not a valid restart policy")
	}

	if service.PullPolicy != types.PullAlways && service.PullPolicy != types.PullIfNotPresent && service.PullPolicy != types.PullNever {
		return http.StatusInternalServerError, fmt.Errorf("Not a valid pull policy")
	}

	for i := range 2768 {
		if !portMap.IsUsed(i) {
			port := i + 30000
			service.ServicePort = &port
			portMap.MarkUsed(i)
			break
		}
	}

	replicas := make([]types.Replica, 0)

	for range service.Replicas {
		replica := types.Replica{
			ServiceName: service.Name,
			Status:      types.Pending,
			Health:      types.Unknown,
			Ready:       false,
		}

		replicas = append(replicas, replica)
	}

	serviceRes, replicas, err := s.DeployService(ctx, service, replicas)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	scheduled := storage.SchedulingReplica{
		CpuMillis:   serviceRes.CpuMillis,
		MemoryBytes: serviceRes.MemoryBytes,
		ReplicaIDS:  make([]int, 0),
	}

	for _, replica := range replicas {
		scheduled.ReplicaIDS = append(scheduled.ReplicaIDS, replica.ID)
	}

	if err := sched.Run(ctx, scheduled); err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusCreated, nil
}
