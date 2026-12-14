package proxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/EliteZ19/orca/internal/storage"
	"github.com/EliteZ19/orca/pkg/types"
)

type closeWriter interface {
	CloseWrite() error
}

type EndpointProvider struct {
	storage       storage.Storage
	endpointCache []Endpoint
	lastRefreshed time.Time
	mu            sync.RWMutex
	serviceName   string
}

func (e *EndpointProvider) RefreshEndpoints(ctx context.Context) ([]Endpoint, error) {

	e.mu.Lock()

	defer e.mu.Unlock()

	endpointCache := []Endpoint{}

	if time.Since(e.lastRefreshed) < 1*time.Second {
		endpointCache := make([]Endpoint, len(e.endpointCache))
		copy(endpointCache, e.endpointCache)
		return endpointCache, nil
	}

	replicas, err := e.storage.ListReplicasByService(ctx, e.serviceName)
	if err != nil {
		return nil, err
	}

	nodes, err := e.storage.ListNodes(ctx)
	if err != nil {
		return nil, err
	}

	nodeMap := make(map[string]types.Node)
	for _, node := range nodes {
		nodeMap[node.Name] = node
	}

	for _, replica := range replicas {
		if replica.Status != types.Running {
			continue
		}
		if replica.Health != types.Healthy {
			continue
		}
		if replica.Ready != true {
			continue
		}
		if replica.HostPort == nil {
			continue
		}
		if replica.NodeName == nil {
			continue
		}
		node, ok := nodeMap[*replica.NodeName]
		if !ok || node.Status != types.Ready {
			continue
		}
		endpoint := Endpoint{
			ReplicaID:   replica.ID,
			HostPort:    *replica.HostPort,
			NodeAddress: node.Address,
		}

		endpointCache = append(endpointCache, endpoint)
	}

	e.endpointCache = endpointCache
	e.lastRefreshed = time.Now()

	copyCache := make([]Endpoint, len(e.endpointCache))
	copy(copyCache, e.endpointCache)

	return copyCache, nil
}

type Endpoint struct {
	ReplicaID   string
	HostPort    int
	NodeAddress string
}

type listenerState string

const (
	lstInactive listenerState = "Inactive"
	lstStarting listenerState = "Starting"
	lstActive   listenerState = "Active"
)

type Listener struct {
	port       int
	lst        net.Listener
	active     listenerState
	generation uint64
	mu         sync.RWMutex
}

func (l *Listener) GetPort() int {
	l.mu.RLock()

	port := l.port

	l.mu.RUnlock()

	return port
}

func (l *Listener) SetActive(lst net.Listener, cGen uint64) bool {
	l.mu.Lock()

	if l.generation != cGen || l.active != lstStarting {
		l.mu.Unlock()
		lst.Close()
		return false
	}

	l.active = lstActive
	l.lst = lst

	l.mu.Unlock()

	return true

}

func (l *Listener) SetStarting() (uint64, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.active != lstInactive {
		cGen := l.generation
		return cGen, false
	}
	l.active = lstStarting
	l.generation++
	cGen := l.generation
	return cGen, true
}

func (l *Listener) SetInactive() error {
	l.mu.Lock()

	l.active = lstInactive

	lst := l.lst
	l.lst = nil

	l.generation++

	l.mu.Unlock()

	if lst == nil {
		return nil
	}

	return lst.Close()
}

func (l *Listener) UpdatePort(port int) {
	l.mu.Lock()

	if l.port == port {
		l.mu.Unlock()
		return
	}

	l.active = lstInactive

	lst := l.lst
	l.lst = nil

	l.generation++
	l.port = port

	l.mu.Unlock()

	if lst == nil {
		return
	}

	lst.Close()
}

func ManageListners(ctx context.Context, storage storage.Storage, graceTime time.Time) {
	listners := make(map[string]*Listener)
	providers := make(map[string]*EndpointProvider)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	defer func() {
		for _, listner := range listners {
			listner.SetInactive()
		}
	}()
outer:
	for {
		if err := ctx.Err(); err != nil {
			return
		}

		services, err := storage.ListServices(ctx)
		if err != nil {
			log.Println(err)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				continue
			}
		}

		removedServices := make(map[string]bool)

		for serviceName := range listners {
			removedServices[serviceName] = true
		}

		endpointCache := make(map[string][]Endpoint)
		for _, service := range services {
			if service.ServicePort != nil {
				if *service.ServicePort < 30000 {
					continue
				}
				delete(removedServices, service.Name)

				if _, ok := listners[service.Name]; !ok {
					listner := &Listener{
						port:       *service.ServicePort,
						active:     lstInactive,
						lst:        nil,
						generation: 0,
					}
					listners[service.Name] = listner
				} else {
					listners[service.Name].UpdatePort(*service.ServicePort)
				}

				if _, ok := providers[service.Name]; !ok {
					provider := &EndpointProvider{
						storage:     storage,
						serviceName: service.Name,
					}
					providers[service.Name] = provider
				}

				endpointCache[service.Name], err = providers[service.Name].RefreshEndpoints(ctx)
				if err != nil {
					log.Printf("%v", err)
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						continue outer
					}
				}

			} else if listener, ok := listners[service.Name]; ok {
				listener.SetInactive()
				delete(listners, service.Name)
				delete(providers, service.Name)
			}
		}

		for serviceName := range removedServices {
			if listener, ok := listners[serviceName]; ok {
				listener.SetInactive()
				delete(listners, serviceName)
			}
			delete(providers, serviceName)
		}

		for _, service := range services {
			listner, okListener := listners[service.Name]
			provider, okProvider := providers[service.Name]
			if okListener && okProvider {
				if len(endpointCache[service.Name]) > 0 {
					if cGen, ok := listner.SetStarting(); ok {
						go CreateListners(provider, listner, ctx, graceTime, cGen)
					}
				} else {
					listner.SetInactive()
				}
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

func CreateListners(provider *EndpointProvider, listener *Listener, ctx context.Context, graceTime time.Time, cGen uint64) {
	defer func() {
		listener.mu.Lock()

		if cGen != listener.generation {
			listener.mu.Unlock()
			return
		}

		listener.active = lstInactive

		lst := listener.lst
		listener.lst = nil

		listener.mu.Unlock()

		if lst == nil {
			return
		}

		lst.Close()
	}()

	servicePort := listener.GetPort()

	serviceName := provider.serviceName

	address := fmt.Sprintf("0.0.0.0:%d", servicePort)
	network := "tcp"

	lst, err := net.Listen(network, address)
	if err != nil {
		log.Printf("Failed to bind proxy listener on port %d: %v", servicePort, err)
		return
	}

	ok := listener.SetActive(lst, cGen)
	if !ok {
		log.Printf("Listener Closed by another go routine")
		return
	}

	log.Printf("Proxy listening on Port %d (service: %s)", servicePort, serviceName)

	counter := &atomic.Uint64{}
	semaphore := make(chan struct{}, 100)
	for {

		userConn, err := lst.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break
			}
			log.Printf("Error accepting from listener on port %d: %v", servicePort, err)
			return
		}
		select {
		case <-ctx.Done():
			log.Printf("%v", ctx.Err())
			return
		case semaphore <- struct{}{}:
		}
		go func() {
			defer userConn.Close()
			defer func() {
				<-semaphore
			}()

			serviceEndpoints, err := provider.RefreshEndpoints(ctx)
			if err != nil {
				log.Printf("%v", err)
				return
			}

			counterVal := counter.Add(1) - 1

			var serviceConn net.Conn

			var index int
			endpointsCount := len(serviceEndpoints)
			if endpointsCount > 0 {
				index = int(counterVal) % endpointsCount
			} else {
				return
			}
			for range endpointsCount {

				index %= endpointsCount

				endpointsAddress := net.JoinHostPort(serviceEndpoints[index].NodeAddress, fmt.Sprintf("%d", serviceEndpoints[index].HostPort))

				serviceConn, err = net.DialTimeout(network, endpointsAddress, 2*time.Second)
				if err != nil {
					if time.Now().Before(graceTime) {
						if !errors.Is(err, syscall.ECONNREFUSED) {
							log.Printf("Error Dialing to endpoint %s: %v", endpointsAddress, err)
						}
					} else {
						log.Printf("Error Dialing to endpoint %s: %v", endpointsAddress, err)
					}
					index++
					continue
				}

				break
			}

			if err != nil {
				return
			}

			defer serviceConn.Close()

			wg := sync.WaitGroup{}
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := io.Copy(userConn, serviceConn); err != nil {
					log.Printf("%v", err)
				}
				if cw, ok := userConn.(closeWriter); ok {
					if err := cw.CloseWrite(); err != nil {
						log.Printf("%v", err)
					}
				}
			}()

			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := io.Copy(serviceConn, userConn); err != nil {
					log.Printf("%v", err)
				}
				if cw, ok := serviceConn.(closeWriter); ok {
					if err := cw.CloseWrite(); err != nil {
						log.Printf("%v", err)
					}
				}
			}()

			wg.Wait()

		}()

	}

	log.Printf("Proxy listener closed on port %d (service: %s)", servicePort, serviceName)
}
