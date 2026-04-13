package backends

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthCheck_HealthyBackend(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	b := NewBackends(srv.URL)
	b.backends[0].FailedCount = 2
	b.backends[0].Active = false

	b.healthCheck(context.Background(), 0)

	if !b.backends[0].Active {
		t.Error("backend should be active after successful health check")
	}
	if b.backends[0].FailedCount != 0 {
		t.Errorf("FailedCount should be 0, got %d", b.backends[0].FailedCount)
	}
}

func TestHealthCheck_Non200Response(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	b := NewBackends(srv.URL)
	b.healthCheck(context.Background(), 0)

	if b.backends[0].FailedCount != 1 {
		t.Errorf("FailedCount should be 1, got %d", b.backends[0].FailedCount)
	}
	if !b.backends[0].Active {
		t.Error("backend should still be active after 1 failure")
	}
}

func TestHealthCheck_UnreachableBackend(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srvURL := srv.URL
	srv.Close()

	b := NewBackends(srvURL)
	b.healthCheck(context.Background(), 0)

	if b.backends[0].FailedCount != 1 {
		t.Errorf("FailedCount should be 1, got %d", b.backends[0].FailedCount)
	}
}

func TestHealthCheck_DeactivatesAfter3Failures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	b := NewBackends(srv.URL)

	for range 3 {
		b.healthCheck(context.Background(), 0)
	}

	if b.backends[0].Active {
		t.Error("backend should be inactive after 3 consecutive failures")
	}
	if b.backends[0].FailedCount < 3 {
		t.Errorf("FailedCount should be >= 3, got %d", b.backends[0].FailedCount)
	}
}

func TestHealthCheck_RecoveryAfterFailures(t *testing.T) {
	failing := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failing {
			w.WriteHeader(http.StatusInternalServerError)
		} else {
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	b := NewBackends(srv.URL)

	for range 3 {
		b.healthCheck(context.Background(), 0)
	}
	if b.backends[0].Active {
		t.Fatal("backend should be inactive after 3 failures")
	}

	failing = false
	b.healthCheck(context.Background(), 0)

	if !b.backends[0].Active {
		t.Error("backend should be active after successful health check")
	}
	if b.backends[0].FailedCount != 0 {
		t.Errorf("FailedCount should be 0 after recovery, got %d", b.backends[0].FailedCount)
	}
}

func TestHealthCheck_CancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	b := NewBackends(srv.URL)
	b.healthCheck(ctx, 0)

	if b.backends[0].FailedCount != 0 {
		t.Errorf("FailedCount should be 0 on cancelled context, got %d", b.backends[0].FailedCount)
	}
}
