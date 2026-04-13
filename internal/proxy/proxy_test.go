package proxy_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Ilya-c4talyst/balancer/internal/backends"
	"github.com/Ilya-c4talyst/balancer/internal/proxy"
)

type mockSelector struct {
	backend *backends.BackendInfo
	err     error
}

func (m *mockSelector) NextActive() (*backends.BackendInfo, error) {
	return m.backend, m.err
}

func TestServeHTTP_ProxiesToBackend(t *testing.T) {
	backendSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("hello from backend"))
	}))
	defer backendSrv.Close()

	p := proxy.NewProxy(&mockSelector{
		backend: &backends.BackendInfo{URL: backendSrv.URL, Active: true},
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	p.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
	if rr.Body.String() != "hello from backend" {
		t.Errorf("unexpected body: %q", rr.Body.String())
	}
}

func TestServeHTTP_ForwardsRequestPath(t *testing.T) {
	var receivedPath string
	backendSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer backendSrv.Close()

	p := proxy.NewProxy(&mockSelector{
		backend: &backends.BackendInfo{URL: backendSrv.URL, Active: true},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/resource", nil)
	rr := httptest.NewRecorder()
	p.ServeHTTP(rr, req)

	if receivedPath != "/api/v1/resource" {
		t.Errorf("backend received path %q, want /api/v1/resource", receivedPath)
	}
}

func TestServeHTTP_NoActiveBackends(t *testing.T) {
	p := proxy.NewProxy(&mockSelector{
		err: errors.New("no active backends"),
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	p.ServeHTTP(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", rr.Code)
	}
}

func TestServeHTTP_RealBalancer_RoundRobin(t *testing.T) {
	hits := make([]int, 2)

	srv0 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[0]++
		w.WriteHeader(http.StatusOK)
	}))
	defer srv0.Close()

	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[1]++
		w.WriteHeader(http.StatusOK)
	}))
	defer srv1.Close()

	b := backends.NewBackends(srv0.URL + "," + srv1.URL)
	p := proxy.NewProxy(b)

	for range 4 {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rr := httptest.NewRecorder()
		p.ServeHTTP(rr, req)
	}

	if hits[0] != 2 || hits[1] != 2 {
		t.Errorf("expected 2 hits per backend, got %v", hits)
	}
}
