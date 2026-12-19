package liveness

import (
	"context"
	"log"
	"time"

	"github.com/EliteZ19/orca/internal/storage"
	"github.com/EliteZ19/orca/pkg/types"
)

func LivenessLoop(ctx context.Context, s storage.Storage) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {

		if err := ctx.Err(); err != nil {
			return
		}

		nodes, err := s.ListNodes(ctx)
		if err != nil {
			log.Printf("%v", err)
			return
		}

		for _, node := range nodes {
			const heartBeatTimeout = 15 * time.Second
			isTimedOut := time.Since(node.LastSeen) > heartBeatTimeout
			switch {
			case isTimedOut && node.Status == types.Ready:
				if err := s.MarkNodeNotReady(ctx, node.Name); err != nil {
					log.Printf("%v", err)
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						continue
					}
				}
				log.Printf("Node %s (%s) Marked as Not Ready", node.Name, node.Address)
			case !isTimedOut && node.Status == types.NotReady:
				if err := s.MarkNodeReady(ctx, node.Name); err != nil {
					log.Printf("%v", err)
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						continue
					}
				}
				log.Printf("Node %s (%s) Marked as Ready", node.Name, node.Address)
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			continue
		}

	}

}
