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
	UpsertReplica()
	DeleteReplica()

	ListNodes(context.Context) ([]types.Node, error)
	UpsertNode()
	MarkNodeReady()
	MarkNodeNotReady()
	RecordHeartBeat()

	InsertMetric()
	PruneOldMetrics()

	GetToken(context.Context) (string, error)
	SetToken(context.Context, string) error

	WithTx(func(tx Tx) error) error
}

type Tx interface {
}
