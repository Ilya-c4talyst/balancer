package backends

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

type Balancer struct {
	backends      []*BackendInfo
	currentActive int
	count         int
	mu            sync.Mutex
}

func (b *Balancer) AddBackend(backend *BackendInfo) {
	b.backends = append(b.backends, backend)
	b.count++
}

func (b *Balancer) NextActive() (*BackendInfo, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.count == 0 {
		return nil, errors.New("no active backends")
	}
	start := b.currentActive
	for i := 0; i < b.count; i++ {
		idx := (start + i) % b.count
		if b.backends[idx].Active {
			b.currentActive = (idx + 1) % b.count
			return b.backends[idx], nil
		}
	}
	return nil, errors.New("no active backends")
}

func (b *Balancer) BackendsChecker(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for i := range b.backends {
				go b.healthCheck(ctx, i)
			}
		}
	}
}

func NewBackends(backends string) *Balancer {
	backendsList := &Balancer{}
	for i, backend := range strings.Split(backends, ",") {
		backendsList.AddBackend(&BackendInfo{id: i, URL: backend, Active: true})
	}
	backendsList.currentActive = 0
	return backendsList
}
