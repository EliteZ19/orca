package types

import (
	"time"
)

type RestartPolicy string

const (
	Always    RestartPolicy = "Always"
	OnFailure RestartPolicy = "OnFailure"
	Never     RestartPolicy = "Never"
)

type HealthStatus string

const (
	Healthy   HealthStatus = "healthy"
	Unhealthy HealthStatus = "unhealthy"
	Unknown   HealthStatus = "unknown"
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

type PullPolicy string

const (
	PullAlways       PullPolicy = "Always"
	PullIfNotPresent PullPolicy = "IfNotPresent"
	PullNever        PullPolicy = "Never"
)

type ProbeType string

const (
	ProbeHTTP ProbeType = "http"
	ProbeTCP  ProbeType = "tcp"
	ProbeExec ProbeType = "exec"
)

type Autoscale struct {
	Min                    int `json:"min"`
	Max                    int `json:"max"`
	TargetCPU              int `json:"target_cpu"`
	ScaleDownWindowSeconds int `json:"scale_down_window_seconds"`
	Tolerance              int `json:"tolerance"`
}

type Service struct {
	Name           string            `json:"name"`
	Image          string            `json:"image"`
	Replicas       int               `json:"replicas"`
	ContainerPort  *int              `json:"container_port,omitempty"`
	ServicePort    *int              `json:"service_port,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	Command        []string          `json:"command,omitempty"`
	CpuMillis      int64             `json:"cpu_millis"`
	MemoryBytes    int64             `json:"memory_bytes"`
	RestartPolicy  RestartPolicy     `json:"restart_policy"`
	PullPolicy     PullPolicy        `json:"pull_policy"`
	LivenessProbe  *Probe            `json:"liveness_probe,omitempty"`
	ReadinessProbe *Probe            `json:"readiness_probe,omitempty"`
	Autoscale      *Autoscale        `json:"autoscale,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

type Replica struct {
	ID                int          `json:"id"`
	ServiceName       string       `json:"service_name"`
	NodeName          *string      `json:"node_name,omitempty"`
	ContainerID       *string      `json:"container_id,omitempty"`
	HostPort          *int         `json:"host_port,omitempty"`
	Status            PodStatus    `json:"status"`
	Health            HealthStatus `json:"health"`
	Ready             bool         `json:"ready"`
	RestartCount      int          `json:"restart_count"`
	RescheduleCount   int          `json:"reschedule_count"`
	LastRescheduledAt *time.Time   `json:"last_rescheduled_at,omitempty"`
	ExitCode          *int         `json:"exit_code,omitempty"`
	Message           *string      `json:"message,omitempty"`
	CreatedAt         time.Time    `json:"created_at"`
	StartedAt         *time.Time   `json:"started_at,omitempty"`
}

type Node struct {
	Name                string     `json:"name"`
	Address             string     `json:"address"`
	CapacityCpuMillis   int64      `json:"capacity_cpu_millis"`
	CapacityMemoryBytes int64      `json:"capacity_memory_bytes"`
	Status              Readiness  `json:"status"`
	LastSeen            time.Time  `json:"last_seen"`
	NotReadySince       *time.Time `json:"not_ready_since,omitempty"`
	DockerOk            bool       `json:"docker_ok"`
}

type Probe struct {
	Kind                ProbeKind `json:"kind"`
	Type                ProbeType `json:"type"`
	Path                *string   `json:"path,omitempty"`
	Port                *int      `json:"port,omitempty"`
	Command             []string  `json:"command,omitempty"`
	InitialDelaySeconds int       `json:"initial_delay_seconds"`
	PeriodSeconds       int       `json:"period_seconds"`
	TimeoutSeconds      int       `json:"timeout_seconds"`
	FailureThreshold    int       `json:"failure_threshold"`
	SuccessThreshold    int       `json:"success_threshold"`
}

type Metric struct {
	ID          int       `json:"id"`
	ReplicaID   string    `json:"replica_id"`
	Ts          time.Time `json:"ts"`
	CpuCores    float64   `json:"cpu_cores"`
	MemoryBytes int64     `json:"memory_bytes"`
}

type HeartBeat struct {
	Address  string    `json:"address"`
	DockerOk bool      `json:"docker_ok"`
	Replicas []Replica `json:"replicas"`
}

type WorkResponse struct {
	Services map[string]Service `json:"services"`
	Replicas map[int]Replica    `json:"replicas"`
}
