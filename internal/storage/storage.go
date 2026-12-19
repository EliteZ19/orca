package storage

import (
	"context"

	"github.com/EliteZ19/orca/pkg/types"
)

type Storage interface {
	DeployService()
	ListServices(context.Context) ([]types.Service, error)
	GetService()
	DeleteService()

	ListReplicas(context.Context) ([]types.Replica, error)
	ListReplicasByService(context.Context, string) ([]types.Replica, error)
	GetReplica()
	DeleteReplica()

	ListNodes(context.Context) ([]types.Node, error)
	GetNode(context.Context, string) (*types.Node, error)
	DeleteNode(context.Context, string) error
	UpsertNode(context.Context, types.Node) (*types.Node, error)
	MarkNodeReady(context.Context, string) error
	MarkNodeNotReady(context.Context, string) error
	RecordHeartBeat(context.Context, string, types.HeartBeat) error

	InsertMetric()
	PruneOldMetrics()

	GetToken(context.Context) (string, error)
	SetToken(context.Context, string) error

	WithTx(func(tx Tx) error) error
}

type Tx interface {
	UpdateNodeHeartBeat(context.Context, string, bool) error
	InsertReplica(context.Context, types.Replica) (*types.Replica, error)
	UpdateReplicaHeartBeat(context.Context, types.Replica) error
}
