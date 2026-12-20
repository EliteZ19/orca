package storage

import (
	"context"
	"maps"
	"sync"

	"github.com/EliteZ19/orca/pkg/types"
)

type MapStorage struct {
	mu       sync.RWMutex
	config   map[string]string
	services map[string]types.Service
	replicas map[string]types.Replica
	nodes    map[string]types.Node
}

type MapTx struct {
	services map[string]types.Service
	replicas map[string]types.Replica
	nodes    map[string]types.Node
}

func (mTx *MapTx) UpdateNodeHeartBeat(ctx context.Context, nodeName string, dockerOk bool) error {

	return nil
}

func (mTx *MapTx) InsertService(ctx context.Context, service types.Service) (*types.Service, error) {

	var i types.Service

	return &i, nil
}

func (mTx *MapTx) InsertReplica(ctx context.Context, replica types.Replica) (*types.Replica, error) {

	var i types.Replica

	return &i, nil
}

func (mTx *MapTx) UpdateReplicaHeartBeat(ctx context.Context, replica types.Replica) error {

	return nil
}

func (m *MapStorage) DeployService() {

}

func (m *MapStorage) ListServices(ctx context.Context) ([]types.Service, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	m.mu.RLock()

	defer m.mu.RUnlock()

	var servies []types.Service

	for _, service := range m.services {
		servies = append(servies, service)
	}

	return servies, nil
}

func (m *MapStorage) GetService() {

}

func (m *MapStorage) DeleteService() {

}

func (m *MapStorage) ListReplicas(ctx context.Context) ([]types.Replica, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	m.mu.RLock()

	defer m.mu.RUnlock()

	var replicas []types.Replica

	for _, replica := range m.replicas {
		replicas = append(replicas, replica)
	}

	return replicas, nil
}

func (m *MapStorage) ListReplicasByService(ctx context.Context, serviceName string) ([]types.Replica, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	m.mu.RLock()

	defer m.mu.RUnlock()

	var replicas []types.Replica

	for _, replica := range m.replicas {
		if replica.ServiceName == serviceName {
			replicas = append(replicas, replica)
		}
	}

	return replicas, nil
}

func (m *MapStorage) GetReplica() {

}

func (m *MapStorage) UpsertReplica() {

}

func (m *MapStorage) DeleteReplica() {

}

func (m *MapStorage) ListNodes(ctx context.Context) ([]types.Node, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	m.mu.RLock()

	defer m.mu.RUnlock()

	var nodes []types.Node

	for _, node := range m.nodes {
		nodes = append(nodes, node)
	}

	return nodes, nil
}

func (m *MapStorage) GetNode(ctx context.Context, nodeName string) (types.Node, error) {
	if err := ctx.Err(); err != nil {
		return types.Node{}, err
	}

	m.mu.RLock()

	defer m.mu.RUnlock()

	var node types.Node

	node = m.nodes[nodeName]

	return node, nil
}

func (m *MapStorage) UpsertNode(ctx context.Context, node types.Node) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()

	m.nodes[node.Name] = node

	m.mu.Unlock()

	return nil
}

func (m *MapStorage) MarkNodeReady() {

}

func (m *MapStorage) MarkNodeNotReady() {

}

func (m *MapStorage) RecordHeartBeat(ctx context.Context, node types.Node, replicas []types.Replica) error {

	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()

	defer m.mu.Unlock()

	return nil
}

func (m *MapStorage) InsertMetric() {

}

func (m *MapStorage) PruneOldMetrics() {

}

func (m *MapStorage) GetToken(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	m.mu.RLock()
	var token string

	if _, ok := m.config["api_token"]; !ok {
		m.mu.RUnlock()
		return "", nil
	}

	token = m.config["api_token"]

	m.mu.RUnlock()

	return token, nil
}

func (m *MapStorage) SetToken(ctx context.Context, token string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()

	m.config["api_token"] = token

	m.mu.Unlock()

	return nil
}

func (m *MapStorage) WithTx(fn func(tx Tx) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tx := &MapTx{
		services: cloneMap(m.services),
		replicas: cloneMap(m.replicas),
		nodes:    cloneMap(m.nodes),
	}

	if err := fn(tx); err != nil {
		return err
	}

	m.services = tx.services
	m.replicas = tx.replicas
	m.nodes = tx.nodes

	return nil
}

func cloneMap[K comparable, V any](src map[K]V) map[K]V {
	dst := make(map[K]V, len(src))

	maps.Copy(dst, src)

	return dst
}

func NewMapStorage() *MapStorage {
	return &MapStorage{
		services: make(map[string]types.Service),
		replicas: make(map[string]types.Replica),
		nodes:    make(map[string]types.Node),
	}
}
