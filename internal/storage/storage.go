package storage

import (
	"context"

	"github.com/EliteZ19/orca/pkg/types"
)

type Storage interface {
	DeployService(context.Context, types.Service, []types.Replica) (*types.Service, []types.Replica, error)
	ListServices(context.Context) ([]types.Service, error)
	GetService(context.Context, string) (*types.Service, error)
	DeleteService(context.Context, string) error

	ListReplicas(context.Context) ([]types.Replica, error)
	ListReplicasByService(context.Context, string) ([]types.Replica, error)
	GetReplica(context.Context, int) (*types.Replica, error)
	DeleteReplica(context.Context, int) error
	AssignReplica(context.Context, int, string) error

	ListNodes(context.Context) ([]types.Node, error)
	GetNode(context.Context, string) (*types.Node, error)
	DeleteNode(context.Context, string) error
	UpsertNode(context.Context, types.Node) (*types.Node, error)
	MarkNodeReady(context.Context, string) error
	MarkNodeNotReady(context.Context, string) error
	RecordHeartBeat(context.Context, string, types.HeartBeat) error
	GetNodeResourceUsage(context.Context) (map[string]NodeResource, error)

	InsertMetric()
	PruneOldMetrics()

	GetToken(context.Context) (string, error)
	SetToken(context.Context, string) error

	WithTx(func(tx Tx) error) error
}

type Tx interface {
	UpdateNodeHeartBeat(context.Context, string, bool) error
	InsertService(context.Context, types.Service) (*types.Service, error)
	InsertReplica(context.Context, types.Replica) (*types.Replica, error)
	UpdateReplicaHeartBeat(context.Context, types.Replica) error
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
