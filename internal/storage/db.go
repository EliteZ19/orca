package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/EliteZ19/orca/pkg/types"
	_ "modernc.org/sqlite"
)

type SQLiteStorage struct {
	db *sql.DB
}

type SQLTx struct {
	tx *sql.Tx
}

func (sTx *SQLTx) UpdateNodeHeartBeat(ctx context.Context, nodeName string, dockerOk bool) error {
	q := "UPDATE nodes SET last_seen=?, docker_ok=? WHERE name=?;"

	if _, err := sTx.tx.ExecContext(ctx, q, formatTime(time.Now()), dockerOk, nodeName); err != nil {
		return err
	}

	return nil
}

func (sTx *SQLTx) InsertService(ctx context.Context, service types.Service) (*types.Service, error) {
	q := "INSERT INTO services (name, image, replicas, container_port, service_port, env_json, command_json, cpu_millis, memory_bytes, restart_policy, pull_policy, liveness_probe_json, readiness_probe_json, autoscale_json, created_at, updated_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING *;"

	var envJson *string
	if service.Env != nil {
		json, err := json.Marshal(service.Env)
		if err != nil {
			return nil, err
		}
		stringVal := string(json)
		envJson = &stringVal
	}

	var commandJson *string
	if service.Command != nil {
		json, err := json.Marshal(service.Command)
		if err != nil {
			return nil, err
		}
		stringVal := string(json)
		commandJson = &stringVal
	}

	var livenessProbeJson *string
	if service.LivenessProbe != nil {
		json, err := json.Marshal(service.LivenessProbe)
		if err != nil {
			return nil, err
		}
		stringVal := string(json)
		livenessProbeJson = &stringVal
	}

	var readinessProbeJson *string
	if service.ReadinessProbe != nil {
		json, err := json.Marshal(service.ReadinessProbe)
		if err != nil {
			return nil, err
		}
		stringVal := string(json)
		readinessProbeJson = &stringVal
	}

	var autoscaleJson *string
	if service.Autoscale != nil {
		json, err := json.Marshal(service.Autoscale)
		if err != nil {
			return nil, err
		}
		stringVal := string(json)
		autoscaleJson = &stringVal
	}

	row := sTx.tx.QueryRowContext(ctx,
		q,
		service.Name,
		service.Image,
		service.Replicas,
		service.ContainerPort,
		service.ServicePort,
		envJson,
		commandJson,
		service.CpuMillis,
		service.MemoryBytes,
		service.RestartPolicy,
		service.PullPolicy,
		livenessProbeJson,
		readinessProbeJson,
		autoscaleJson,
		formatTime(time.Now()),
		formatTime(time.Now()),
	)

	var i types.Service

	var env *string
	var command *string
	var livenessProbe *string
	var readinessProbe *string
	var autoscale *string
	var createdAt *string
	var updatedAt *string

	if err := row.Scan(
		&i.Name,
		&i.Image,
		&i.Replicas,
		&i.ContainerPort,
		&i.ServicePort,
		&env,
		&command,
		&i.CpuMillis,
		&i.MemoryBytes,
		&i.RestartPolicy,
		&i.PullPolicy,
		&livenessProbe,
		&readinessProbe,
		&autoscale,
		&createdAt,
		&updatedAt,
	); err != nil {
		return nil, err
	}

	if createdAt != nil {
		value, err := parseTime(*createdAt)
		if err != nil {
			return nil, err
		}

		i.CreatedAt = value
	}

	if updatedAt != nil {
		value, err := parseTime(*updatedAt)
		if err != nil {
			return nil, err
		}
		i.UpdatedAt = value
	}

	if env != nil {
		if err := json.Unmarshal([]byte(*env), &i.Env); err != nil {
			return nil, err
		}
	}

	if command != nil {
		if err := json.Unmarshal([]byte(*command), &i.Command); err != nil {
			return nil, err
		}
	}

	if readinessProbe != nil {
		if err := json.Unmarshal([]byte(*readinessProbe), &i.ReadinessProbe); err != nil {
			return nil, err
		}
	}

	if livenessProbe != nil {
		if err := json.Unmarshal([]byte(*livenessProbe), &i.LivenessProbe); err != nil {
			return nil, err
		}
	}

	if autoscale != nil {
		if err := json.Unmarshal([]byte(*autoscale), &i.Autoscale); err != nil {
			return nil, err
		}
	}
	return &i, nil
}

func (sTx *SQLTx) InsertReplica(ctx context.Context, replica types.Replica) (*types.Replica, error) {
	q := "INSERT INTO replicas (service_name, status, health, ready, restart_count, reschedule_count, created_at) VALUES(?, ?, ?, ?, ?, ?, ?) RETURNING *;"

	row := sTx.tx.QueryRowContext(ctx,
		q,
		replica.ServiceName,
		replica.Status,
		replica.Health,
		replica.Ready,
		replica.RestartCount,
		replica.RescheduleCount,
		formatTime(time.Now()),
	)

	var i types.Replica

	var createdAt *string
	var startedAt *string
	var lastRescheduledAt *string

	if err := row.Scan(
		&i.ID,
		&i.ServiceName,
		&i.NodeName,
		&i.ContainerID,
		&i.HostPort,
		&i.Status,
		&i.Health,
		&i.Ready,
		&i.RestartCount,
		&i.RescheduleCount,
		&lastRescheduledAt,
		&i.ExitCode,
		&i.Message,
		&createdAt,
		&startedAt,
	); err != nil {
		return nil, err
	}

	if lastRescheduledAt != nil {
		value, err := parseTime(*lastRescheduledAt)
		if err != nil {
			return nil, err
		}
		i.LastRescheduledAt = &value
	}

	if createdAt != nil {
		value, err := parseTime(*createdAt)
		if err != nil {
			return nil, err
		}
		i.CreatedAt = value
	}

	if startedAt != nil {
		value, err := parseTime(*startedAt)
		if err != nil {
			return nil, err
		}
		i.StartedAt = &value
	}

	return &i, nil
}

func (sTx *SQLTx) UpdateReplicaHeartBeat(ctx context.Context, replica types.Replica) error {
	part1 := "UPDATE replicas SET container_id=?, host_port=?, "
	part2 := "restart_count=?, exit_code=?, started_at=? WHERE id=?;"

	changeState := replica.Status != "" && replica.Health != ""
	if changeState {
		part1 += "status=?, health=?, ready=?, "
	}

	q := part1 + part2

	var startedAt *string

	if replica.StartedAt != nil {
		value := formatTime(*replica.StartedAt)
		startedAt = &value
	}

	if changeState {
		if _, err := sTx.tx.ExecContext(ctx, q, replica.ContainerID, replica.HostPort, replica.Status, replica.Health, replica.Ready, replica.RestartCount, replica.ExitCode, startedAt, replica.ID); err != nil {
			return err
		}
	} else {
		if _, err := sTx.tx.ExecContext(ctx, q, replica.ContainerID, replica.HostPort, replica.RestartCount, replica.ExitCode, startedAt, replica.ID); err != nil {
			return err
		}
	}

	return nil
}

func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}

func (s *SQLiteStorage) DeployService(ctx context.Context, service types.Service, replicas []types.Replica) (*types.Service, []types.Replica, error) {

	resultList := make([]types.Replica, 0)

	serviceRes := &types.Service{}

	if err := s.WithTx(func(tx Tx) error {
		res, err := tx.InsertService(ctx, service)
		if err != nil {
			return err
		}

		serviceRes = res

		for _, replica := range replicas {
			replica, err := tx.InsertReplica(ctx, replica)
			if err != nil {
				return err
			}

			resultList = append(resultList, *replica)
		}

		return nil
	}); err != nil {
		return nil, nil, err
	}

	return serviceRes, resultList, nil
}

func (s *SQLiteStorage) ListServices(ctx context.Context) ([]types.Service, error) {
	q := "SELECT * FROM services ORDER BY created_at;"

	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var services []types.Service

	for rows.Next() {
		var env *string
		var command *string
		var livenessProbe *string
		var readinessProbe *string
		var autoscale *string
		var createdAt *string
		var updatedAt *string
		var i types.Service
		if err = rows.Scan(
			&i.Name,
			&i.Image,
			&i.Replicas,
			&i.ContainerPort,
			&i.ServicePort,
			&env,
			&command,
			&i.CpuMillis,
			&i.MemoryBytes,
			&i.RestartPolicy,
			&i.PullPolicy,
			&livenessProbe,
			&readinessProbe,
			&autoscale,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, err
		}

		if createdAt != nil {
			value, err := parseTime(*createdAt)
			if err != nil {
				return nil, err
			}

			i.CreatedAt = value
		}

		if updatedAt != nil {
			value, err := parseTime(*updatedAt)
			if err != nil {
				return nil, err
			}
			i.UpdatedAt = value
		}

		if env != nil {
			if err := json.Unmarshal([]byte(*env), &i.Env); err != nil {
				return nil, err
			}
		}

		if command != nil {
			if err := json.Unmarshal([]byte(*command), &i.Command); err != nil {
				return nil, err
			}
		}

		if readinessProbe != nil {
			if err := json.Unmarshal([]byte(*readinessProbe), &i.ReadinessProbe); err != nil {
				return nil, err
			}
		}

		if livenessProbe != nil {
			if err := json.Unmarshal([]byte(*livenessProbe), &i.LivenessProbe); err != nil {
				return nil, err
			}
		}

		if autoscale != nil {
			if err := json.Unmarshal([]byte(*autoscale), &i.Autoscale); err != nil {
				return nil, err
			}
		}

		services = append(services, i)
	}

	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return services, nil
}

func (s *SQLiteStorage) GetService(ctx context.Context, serviceName string) (*types.Service, error) {

	q := "SELECT * FROM services WHERE name=?;"

	row := s.db.QueryRowContext(ctx, q, serviceName)

	var i types.Service

	var env *string
	var command *string
	var livenessProbe *string
	var readinessProbe *string
	var autoscale *string
	var createdAt *string
	var updatedAt *string

	if err := row.Scan(
		&i.Name,
		&i.Image,
		&i.Replicas,
		&i.ContainerPort,
		&i.ServicePort,
		&env,
		&command,
		&i.CpuMillis,
		&i.MemoryBytes,
		&i.RestartPolicy,
		&i.PullPolicy,
		&livenessProbe,
		&readinessProbe,
		&autoscale,
		&createdAt,
		&updatedAt,
	); err != nil {
		return nil, err
	}

	if createdAt != nil {
		value, err := parseTime(*createdAt)
		if err != nil {
			return nil, err
		}

		i.CreatedAt = value
	}

	if updatedAt != nil {
		value, err := parseTime(*updatedAt)
		if err != nil {
			return nil, err
		}
		i.UpdatedAt = value
	}

	if env != nil {
		if err := json.Unmarshal([]byte(*env), &i.Env); err != nil {
			return nil, err
		}
	}

	if command != nil {
		if err := json.Unmarshal([]byte(*command), &i.Command); err != nil {
			return nil, err
		}
	}

	if readinessProbe != nil {
		if err := json.Unmarshal([]byte(*readinessProbe), &i.ReadinessProbe); err != nil {
			return nil, err
		}
	}

	if livenessProbe != nil {
		if err := json.Unmarshal([]byte(*livenessProbe), &i.LivenessProbe); err != nil {
			return nil, err
		}
	}

	if autoscale != nil {
		if err := json.Unmarshal([]byte(*autoscale), &i.Autoscale); err != nil {
			return nil, err
		}
	}

	return &i, nil
}

func (s *SQLiteStorage) DeleteService(ctx context.Context, serviceName string) error {
	q := "DELETE FROM services WHERE name=?;"

	if _, err := s.db.ExecContext(ctx, q, serviceName); err != nil {
		return err
	}

	return nil
}

func (s *SQLiteStorage) ListReplicas(ctx context.Context) ([]types.Replica, error) {
	q := "SELECT * FROM replicas ORDER BY created_at;"

	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var replicas []types.Replica

	for rows.Next() {
		var createdAt *string
		var startedAt *string
		var lastRescheduledAt *string
		var i types.Replica

		if err := rows.Scan(
			&i.ID,
			&i.ServiceName,
			&i.NodeName,
			&i.ContainerID,
			&i.HostPort,
			&i.Status,
			&i.Health,
			&i.Ready,
			&i.RestartCount,
			&i.RescheduleCount,
			&lastRescheduledAt,
			&i.ExitCode,
			&i.Message,
			&createdAt,
			&startedAt,
		); err != nil {
			return nil, err
		}

		if lastRescheduledAt != nil {
			value, err := parseTime(*lastRescheduledAt)
			if err != nil {
				return nil, err
			}
			i.LastRescheduledAt = &value
		}

		if createdAt != nil {
			value, err := parseTime(*createdAt)
			if err != nil {
				return nil, err
			}
			i.CreatedAt = value
		}

		if startedAt != nil {
			value, err := parseTime(*startedAt)
			if err != nil {
				return nil, err
			}
			i.StartedAt = &value
		}

		replicas = append(replicas, i)
	}

	if err := rows.Close(); err != nil {
		return nil, err
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return replicas, nil
}

func (s *SQLiteStorage) ListReplicasByService(ctx context.Context, serviceName string) ([]types.Replica, error) {
	q := "SELECT * FROM replicas WHERE service_name=? ORDER BY created_at;"

	rows, err := s.db.QueryContext(ctx, q, serviceName)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var replicas []types.Replica

	for rows.Next() {
		var createdAt *string
		var startedAt *string
		var lastRescheduledAt *string
		var i types.Replica

		if err := rows.Scan(
			&i.ID,
			&i.ServiceName,
			&i.NodeName,
			&i.ContainerID,
			&i.HostPort,
			&i.Status,
			&i.Health,
			&i.Ready,
			&i.RestartCount,
			&i.RescheduleCount,
			&lastRescheduledAt,
			&i.ExitCode,
			&i.Message,
			&createdAt,
			&startedAt,
		); err != nil {
			return nil, err
		}

		if lastRescheduledAt != nil {
			value, err := parseTime(*lastRescheduledAt)
			if err != nil {
				return nil, err
			}
			i.LastRescheduledAt = &value
		}

		if createdAt != nil {
			value, err := parseTime(*createdAt)
			if err != nil {
				return nil, err
			}
			i.CreatedAt = value
		}

		if startedAt != nil {
			value, err := parseTime(*startedAt)
			if err != nil {
				return nil, err
			}
			i.StartedAt = &value
		}

		replicas = append(replicas, i)
	}

	if err := rows.Close(); err != nil {
		return nil, err
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return replicas, nil
}

func (s *SQLiteStorage) ListReplicasByNode(ctx context.Context, nodeName string) ([]types.Replica, error) {
	q := "SELECT * FROM replicas WHERE node_name=? ORDER BY created_at;"

	rows, err := s.db.QueryContext(ctx, q, nodeName)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var replicas []types.Replica

	for rows.Next() {
		var createdAt *string
		var startedAt *string
		var lastRescheduledAt *string
		var i types.Replica

		if err := rows.Scan(
			&i.ID,
			&i.ServiceName,
			&i.NodeName,
			&i.ContainerID,
			&i.HostPort,
			&i.Status,
			&i.Health,
			&i.Ready,
			&i.RestartCount,
			&i.RescheduleCount,
			&lastRescheduledAt,
			&i.ExitCode,
			&i.Message,
			&createdAt,
			&startedAt,
		); err != nil {
			return nil, err
		}

		if lastRescheduledAt != nil {
			value, err := parseTime(*lastRescheduledAt)
			if err != nil {
				return nil, err
			}
			i.LastRescheduledAt = &value
		}

		if createdAt != nil {
			value, err := parseTime(*createdAt)
			if err != nil {
				return nil, err
			}
			i.CreatedAt = value
		}

		if startedAt != nil {
			value, err := parseTime(*startedAt)
			if err != nil {
				return nil, err
			}
			i.StartedAt = &value
		}

		replicas = append(replicas, i)
	}

	if err := rows.Close(); err != nil {
		return nil, err
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return replicas, nil
}

func (s *SQLiteStorage) GetReplica(ctx context.Context, replicaID int) (*types.Replica, error) {
	q := "SELECT * FROM replicas WHERE id=?;"

	row := s.db.QueryRowContext(ctx, q, replicaID)

	var i types.Replica

	var createdAt *string
	var startedAt *string
	var lastRescheduledAt *string

	if err := row.Scan(
		&i.ID,
		&i.ServiceName,
		&i.NodeName,
		&i.ContainerID,
		&i.HostPort,
		&i.Status,
		&i.Health,
		&i.Ready,
		&i.RestartCount,
		&i.RescheduleCount,
		&lastRescheduledAt,
		&i.ExitCode,
		&i.Message,
		&createdAt,
		&startedAt,
	); err != nil {
		return nil, err
	}

	if lastRescheduledAt != nil {
		value, err := parseTime(*lastRescheduledAt)
		if err != nil {
			return nil, err
		}
		i.LastRescheduledAt = &value
	}

	if createdAt != nil {
		value, err := parseTime(*createdAt)
		if err != nil {
			return nil, err
		}
		i.CreatedAt = value
	}

	if startedAt != nil {
		value, err := parseTime(*startedAt)
		if err != nil {
			return nil, err
		}
		i.StartedAt = &value
	}

	return &i, nil
}

func (s *SQLiteStorage) DeleteReplica(ctx context.Context, replicaID int) error {
	q := "DELETE FROM replicas WHERE id=?;"

	if _, err := s.db.ExecContext(ctx, q, replicaID); err != nil {
		return err
	}

	return nil
}

func (s *SQLiteStorage) AssignReplica(ctx context.Context, replicaID int, nodename string) error {
	q := "UPDATE replicas SET node_name=?, status=? WHERE id=?;"

	if _, err := s.db.ExecContext(ctx, q, nodename, types.Starting, replicaID); err != nil {
		return err
	}

	return nil
}

func (s *SQLiteStorage) ListNodes(ctx context.Context) ([]types.Node, error) {
	q := "SELECT * FROM nodes;"

	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var nodes []types.Node

	for rows.Next() {
		var lastSeen *string
		var notReadySince *string
		var i types.Node
		if err := rows.Scan(
			&i.Name,
			&i.Address,
			&i.CapacityCpuMillis,
			&i.CapacityMemoryBytes,
			&i.Status,
			&lastSeen,
			&notReadySince,
			&i.DockerOk,
		); err != nil {
			return nil, err
		}

		if lastSeen != nil {
			value, err := parseTime(*lastSeen)
			if err != nil {
				return nil, err
			}
			i.LastSeen = value
		}

		if notReadySince != nil {
			value, err := parseTime(*notReadySince)
			if err != nil {
				return nil, err
			}
			i.NotReadySince = &value
		}

		nodes = append(nodes, i)
	}

	if err := rows.Close(); err != nil {
		return nil, err
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return nodes, nil
}

func (s *SQLiteStorage) GetNode(ctx context.Context, nodeName string) (*types.Node, error) {
	q := "SELECT * FROM nodes WHERE name=?;"

	row := s.db.QueryRowContext(ctx, q, nodeName)

	var lastSeen *string
	var notReadySince *string
	var i types.Node
	if err := row.Scan(
		&i.Name,
		&i.Address,
		&i.CapacityCpuMillis,
		&i.CapacityMemoryBytes,
		&i.Status,
		&lastSeen,
		&notReadySince,
		&i.DockerOk,
	); err != nil {
		return nil, err
	}

	if lastSeen != nil {
		value, err := parseTime(*lastSeen)
		if err != nil {
			return nil, err
		}
		i.LastSeen = value
	}

	if notReadySince != nil {
		value, err := parseTime(*notReadySince)
		if err != nil {
			return nil, err
		}
		i.NotReadySince = &value
	}

	return &i, nil
}

func (s *SQLiteStorage) DeleteNode(ctx context.Context, nodeName string) error {
	q := "DELETE FROM nodes WHERE name=?;"

	if _, err := s.db.ExecContext(ctx, q, nodeName); err != nil {
		return err
	}

	return nil
}

func (s *SQLiteStorage) UpsertNode(ctx context.Context, node types.Node) (*types.Node, error) {
	q := "INSERT INTO nodes (name, address, capacity_cpu_millis, capacity_memory_bytes, status, last_seen, not_ready_since, docker_ok) VALUES(?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (name) DO UPDATE SET capacity_cpu_millis = excluded.capacity_cpu_millis, capacity_memory_bytes = excluded.capacity_memory_bytes, last_seen = excluded.last_seen RETURNING *;"

	var notReadySince *string

	if node.NotReadySince != nil {
		value := formatTime(*node.NotReadySince)
		notReadySince = &value
	}

	lastSeen := formatTime(node.LastSeen)

	row := s.db.QueryRowContext(ctx,
		q,
		node.Name,
		node.Address,
		node.CapacityCpuMillis,
		node.CapacityMemoryBytes,
		node.Status,
		lastSeen,
		notReadySince,
		node.DockerOk,
	)
	var i types.Node
	if err := row.Scan(
		&i.Name,
		&i.Address,
		&i.CapacityCpuMillis,
		&i.CapacityMemoryBytes,
		&i.Status,
		&lastSeen,
		&notReadySince,
		&i.DockerOk,
	); err != nil {
		return nil, err
	}

	value, err := parseTime(lastSeen)
	if err != nil {
		return nil, err
	}
	i.LastSeen = value

	if notReadySince != nil {
		value, err := parseTime(*notReadySince)
		if err != nil {
			return nil, err
		}
		i.NotReadySince = &value
	}
	return &i, nil
}

func (s *SQLiteStorage) MarkNodeReady(ctx context.Context, nodeName string) error {
	q := "UPDATE nodes SET status=?, not_ready_since=NULL WHERE name=?;"

	if _, err := s.db.ExecContext(ctx, q, types.Ready, nodeName); err != nil {
		return err
	}

	return nil
}

func (s *SQLiteStorage) MarkNodeNotReady(ctx context.Context, nodeName string) error {
	q := "UPDATE nodes SET status=?, not_ready_since=? WHERE name=?;"

	if _, err := s.db.ExecContext(ctx, q, types.NotReady, formatTime(time.Now()), nodeName); err != nil {
		return err
	}

	return nil
}

func (s *SQLiteStorage) RecordHeartBeat(ctx context.Context, nodeName string, heartBeat types.HeartBeat) error {
	return s.WithTx(func(tx Tx) error {
		if err := tx.UpdateNodeHeartBeat(ctx, nodeName, heartBeat.DockerOk); err != nil {
			return err
		}

		for _, replica := range heartBeat.Replicas {
			if err := tx.UpdateReplicaHeartBeat(ctx, replica); err != nil {
				return err
			}
		}

		return nil
	})
}

func (s *SQLiteStorage) GetNodeResourceUsage(ctx context.Context) (map[string]NodeResource, error) {
	q := "SELECT r.node_name, SUM(s.cpu_millis) as cpu_millis, SUM(s.memory_bytes) as memory_bytes FROM services s  INNER JOIN replicas r ON r.service_name=s.name WHERE r.status=? AND r.node_name IS NOT NULL GROUP BY r.node_name;"

	rows, err := s.db.QueryContext(ctx, q, types.Running)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	nodeResourceUsage := make(map[string]NodeResource)

	for rows.Next() {
		var nodeName string
		var cpuMillis int64
		var memoryBytes int64
		if err := rows.Scan(
			&nodeName,
			&cpuMillis,
			&memoryBytes,
		); err != nil {
			return nil, err
		}

		nodeResourceUsage[nodeName] = NodeResource{
			CpuMillis:   cpuMillis,
			MemoryBytes: memoryBytes,
		}

	}

	if err := rows.Close(); err != nil {
		return nil, err
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return nodeResourceUsage, nil
}

func (s *SQLiteStorage) InsertMetric() {

}

func (s *SQLiteStorage) PruneOldMetrics() {

}

func (s *SQLiteStorage) GetToken(ctx context.Context) (string, error) {
	var token string

	q := "SELECT value FROM config WHERE key='api_token';"

	row := s.db.QueryRowContext(ctx, q)

	if err := row.Scan(&token); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}

	return token, nil
}

func (s *SQLiteStorage) SetToken(ctx context.Context, token string) error {
	q := "INSERT INTO config (key, value) VALUES(?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value;"

	_, err := s.db.ExecContext(ctx, q, "api_token", token)
	if err != nil {
		return err
	}

	return nil
}

func (s *SQLiteStorage) WithTx(fn func(tx Tx) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer sTx.Rollback()

	sqlTx := &SQLTx{
		tx: sTx,
	}

	if err = fn(sqlTx); err != nil {
		return err
	}

	return sTx.Commit()
}

func NewSQLiteStorage(dataDir string) (*SQLiteStorage, error) {
	err := os.MkdirAll(dataDir, 0755)
	if err != nil {
		return nil, err
	}

	dbPath := filepath.Join(dataDir, "orca.db")

	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	initialized := false
	defer func() {
		if !initialized {
			db.Close()
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		return nil, err
	}

	queries := []string{
		`CREATE TABLE IF NOT EXISTS services (
			name TEXT PRIMARY KEY,
			image TEXT NOT NULL,
			replicas INTEGER NOT NULL,
			container_port INTEGER,
			service_port INTEGER,
			env_json TEXT,
			command_json TEXT,
			cpu_millis INTEGER NOT NULL,
			memory_bytes INTEGER NOT NULL,
			restart_policy TEXT NOT NULL,
			pull_policy TEXT NOT NULL,
			liveness_probe_json TEXT,
			readiness_probe_json TEXT,
			autoscale_json TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS replicas (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			service_name TEXT NOT NULL,
			node_name TEXT,
			container_id TEXT,
			host_port INTEGER,
			status TEXT NOT NULL,
			health TEXT NOT NULL,
			ready INTEGER NOT NULL,
			restart_count INTEGER NOT NULL,
			reschedule_count INTEGER NOT NULL,
			last_rescheduled_at TEXT,
			exit_code INTEGER,
			message TEXT,
			created_at TEXT NOT NULL,
			started_at TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS nodes (
			name TEXT PRIMARY KEY,
			address TEXT NOT NULL,
			capacity_cpu_millis INTEGER NOT NULL,
			capacity_memory_bytes INTEGER NOT NULL,
			status TEXT NOT NULL,
			last_seen TEXT NOT NULL,
			not_ready_since TEXT,
			docker_ok INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS metrics (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			replica_id INTEGER NOT NULL,
			ts TEXT NOT NULL,
			cpu_cores REAL NOT NULL,
			memory_bytes INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS config (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_metrics_replica_ts
		ON metrics (replica_id, ts);`,
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	for _, query := range queries {
		if _, err := tx.ExecContext(ctx, query); err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	initialized = true
	return &SQLiteStorage{db: db}, nil
}

func parseTime(value string) (time.Time, error) {
	return time.Parse(time.RFC3339, value)
}

func formatTime(value time.Time) string {
	return value.Format(time.RFC3339)
}
