package scheduler

import (
	"context"
	"math"
	"sync"

	"github.com/EliteZ19/orca/internal/storage"
	"github.com/EliteZ19/orca/pkg/types"
)

type Scheduler struct {
	mu sync.Mutex
	S  storage.Storage
}

func (sched *Scheduler) Run(ctx context.Context, scheduled storage.SchedulingReplica) error {
	sched.mu.Lock()
	defer sched.mu.Unlock()

	nodes, err := sched.S.ListNodes(ctx)
	if err != nil {
		return err
	}

	usageMap, err := sched.S.GetNodeResourceUsage(ctx)
	if err != nil {
		return err
	}

	type NodeFilter struct {
		CpuMillis   int64
		MemoryBytes int64
		TotalCpu    int64
		TotalMemory int64
	}

	nodeFilter := make(map[string]NodeFilter)
	for _, node := range nodes {
		if node.Status != types.Ready {
			continue
		}
		marginalCpu := (node.CapacityCpuMillis * 95) / 100
		availableCpu := marginalCpu - usageMap[node.Name].CpuMillis
		if availableCpu <= 0 {
			continue
		}
		marginalMemory := (node.CapacityMemoryBytes * 95) / 100
		availableMemory := marginalMemory - usageMap[node.Name].MemoryBytes
		if availableMemory <= 0 {
			continue
		}

		nodeFilter[node.Name] = NodeFilter{
			TotalCpu:    marginalCpu,
			TotalMemory: marginalMemory,
			CpuMillis:   availableCpu,
			MemoryBytes: availableMemory,
		}
	}

	for _, id := range scheduled.ReplicaIDS {

		bestNode := ""
		bestScore := math.Inf(1)
		for nodeName, nodeCapacities := range nodeFilter {
			remainingCPU := nodeCapacities.CpuMillis - scheduled.CpuMillis
			if remainingCPU < 0 {
				continue
			}
			remainingMemory := nodeCapacities.MemoryBytes - scheduled.MemoryBytes
			if remainingMemory < 0 {
				continue
			}

			cpuUtilization := 1 - float64(remainingCPU)/float64(nodeCapacities.TotalCpu)

			memoryUtilization := 1 - float64(remainingMemory)/float64(nodeCapacities.TotalMemory)

			score := max(cpuUtilization, memoryUtilization)

			if bestScore > score {
				bestNode = nodeName
				bestScore = score
			} else if bestScore == score {
				newBest := min(bestNode, nodeName)
				bestNode = newBest
			}

		}

		if bestNode == "" {
			continue
		}

		if err := sched.S.AssignReplica(ctx, id, bestNode); err != nil {
			return err
		}

		nodeCapacities := nodeFilter[bestNode]
		nodeCapacities.CpuMillis -= scheduled.CpuMillis
		nodeCapacities.MemoryBytes -= scheduled.MemoryBytes

		nodeFilter[bestNode] = nodeCapacities

	}

	return nil
}
