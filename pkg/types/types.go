package types

import (
	"time"

	"github.com/google/uuid"
)

type RestartPolicy string

const (
	Always    RestartPolicy = "always"
	OnFailure RestartPolicy = "onfailure"
	Never     RestartPolicy = "never"
)

type HealthStatus string

const (
	Healthy   HealthStatus = "healthy"
	UnHealthy HealthStatus = "unhealthy"
	Unknown   HealthStatus = "Unknown"
)

type PodStatus string

const (
	Pending   PodStatus = "pending"
	Starting  PodStatus = "starting"
	Running   PodStatus = "running"
	Failed    PodStatus = "failed"
	Completed PodStatus = "completed"
)

type Readiness string

const (
	Ready    Readiness = "ready"
	NotReady Readiness = "not_ready"
	Deleting Readiness = "deleting"
)

type ProbeKind string

const (
	LiveProbe  ProbeKind = "liveness"
	ReadyProbe ProbeKind = "readiness"
)

type Service struct {
	Name               string        `json:"name"`
	Image              string        `json:"image"`
	Replicas           string        `json:"replicas"`
	ContainerPort      string        `json:"container_port"`
	ServicePort        string        `json:"service_port"`
	EnvJson            string        `json:"env_json"`
	CommandJson        string        `json:"command_json"`
	CpuMillis          string        `json:"cpu_millis"`
	MemoryBytes        string        `json:"memory_bytes"`
	RestartPolicy      RestartPolicy `json:"resart_policy"`
	PullPolicy         string        `json:"pull_policy"`
	LivenessProbeJson  string        `json:"liveness_probe_json"`
	ReadinessProbeJson string        `json:"readiness_probe_json"`
	AutoscaleJson      string        `json:"autoscale_json"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
}

type Replica struct {
	ID                uuid.UUID     `json:"id"`
	ServiceName       string        `json:"service_name"`
	NodeName          string        `json:"node_name"`
	ContainerId       uuid.NullUUID `json:"container_id"`
	HostPort          string        `json:"host_port"`
	Status            PodStatus     `json:"status"`
	Health            HealthStatus  `json:"health"`
	Ready             bool          `json:"ready"`
	RestartCount      int           `json:"restart_count"`
	RescheduleCount   int           `json:"reschedule_count"`
	LastRescheduledAt time.Time     `json:"last_rescheduled_at"`
	ExitCode          int           `json:"exit_code"`
	Message           string        `json:"message"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

type Node struct {
	Name                string    `json:"name"`
	Address             string    `json:"address"`
	CapacityCpuMillis   string    `json:"capacity_cpu_millis"`
	CapacityMemoryBytes string    `json:"capacity_memory_bytes"`
	Status              Readiness `json:"status"`
	LastSeen            time.Time `json:"last_seen"`
	NotReadySince       time.Time `json:"not_ready_since"`
	DockerOk            bool      `json:"docker_ok"`
}

type Probe struct {
	Kind                ProbeKind `json:"kind"`
	Type                string    `json:"type"`
	Path                string    `json:"path"`
	Port                string    `json:"port"`
	Command             string    `json:"command"`
	InitialDelaySeconds int       `json:"initial_delay_seconds"`
	PeriodSeconds       int       `json:"period_seconds"`
	TimeoutSeconds      int       `json:"timeout_seconds"`
	FailureThreshold    int       `json:"failure_threshold"`
	SuccessThreshold    int       `json:"success_threshold"`
}

type Metric struct {
	ID          uuid.UUID `json:"id"`
	ReplicaID   uuid.UUID `json:"replica_id"`
	Ts          time.Time `json:"ts"`
	CpuCores    string    `json:"cpu_cores"`
	MemoryBytes string    `json:"memory_bytes"`
}
