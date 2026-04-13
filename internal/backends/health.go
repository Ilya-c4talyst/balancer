package backends

import (
	"context"
	"math/rand"
	"net/http"
	"time"
)

func (b *Balancer) healthCheck(ctx context.Context, index int) {
	if ctx.Err() != nil {
		return
	}

	checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Добавляем джиттер
	jitter := time.Duration(rand.Intn(500)) * time.Millisecond
	select {
	case <-time.After(jitter):
	case <-checkCtx.Done():
		return
	}

	b.mu.Lock()
	backendURL := b.backends[index].URL
	b.mu.Unlock()

	req, err := http.NewRequestWithContext(checkCtx, http.MethodGet, backendURL, nil)
	if err != nil {
		b.mu.Lock()
		b.backends[index].FailedCount++
		b.backends[index].CheckActive()
		b.mu.Unlock()
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		b.mu.Lock()
		b.backends[index].FailedCount++
		b.backends[index].CheckActive()
		b.mu.Unlock()
		return
	}
	defer resp.Body.Close()

	b.mu.Lock()
	defer b.mu.Unlock()
	if resp.StatusCode != http.StatusOK {
		b.backends[index].FailedCount++
		b.backends[index].CheckActive()
		return
	}

	b.backends[index].RecoverActive()
}
