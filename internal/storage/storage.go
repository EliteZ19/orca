package storage

import (
	"context"

	"github.com/EliteZ19/orca/pkg/types"
)

type Storage interface {
	DeployService(ctx context.Context, service types.Service, replicas []types.Replica) (*types.Service, []types.Replica, error)
	ListServices(ctx context.Context) ([]types.Service, error)
	GetService(ctx context.Context, serviceName string) (*types.Service, error)
	DeleteService(ctx context.Context, serviceName string) error

	ListReplicas(ctx context.Context) ([]types.Replica, error)
	ListReplicasByService(ctx context.Context, serviceName string) ([]types.Replica, error)
	ListReplicasByNode(ctx context.Context, nodeName string) ([]types.Replica, error)
	GetReplica(ctx context.Context, replicaID int) (*types.Replica, error)
	DeleteReplica(ctx context.Context, replicaID int) error
	AssignReplica(ctx context.Context, replicaID int, nodeName string) error

	ListNodes(ctx context.Context) ([]types.Node, error)
	GetNode(ctx context.Context, nodeName string) (*types.Node, error)
	DeleteNode(ctx context.Context, nodeName string) error
	UpsertNode(ctx context.Context, node types.Node) (*types.Node, error)
	MarkNodeReady(ctx context.Context, nodeName string) error
	MarkNodeNotReady(ctx context.Context, nodeName string) error
	RecordHeartBeat(ctx context.Context, nodeName string, heartBeat types.HeartBeat) error
	GetNodeResourceUsage(ctx context.Context) (map[string]NodeResource, error)

	InsertMetric()
	PruneOldMetrics()

	GetToken(ctx context.Context) (string, error)
	SetToken(ctx context.Context, token string) error

	WithTx(func(tx Tx) error) error
}

type Tx interface {
	UpdateNodeHeartBeat(ctx context.Context, nodeName string, dockerOk bool) error
	InsertService(ctx context.Context, service types.Service) (*types.Service, error)
	InsertReplica(ctx context.Context, replica types.Replica) (*types.Replica, error)
	UpdateReplicaHeartBeat(ctx context.Context, replica types.Replica) error
}

type NodeResource struct {
	CpuMillis   int64
	MemoryBytes int64
}

type SchedulingReplica struct {
	CpuMillis   int64
	MemoryBytes int64
	ReplicaIDS  []int
}
