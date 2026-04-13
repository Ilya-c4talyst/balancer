package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/Ilya-c4talyst/balancer/internal/backends"
)

// BackendSelector abstracts backend selection, enabling mock injection in tests.
type BackendSelector interface {
	NextActive() (*backends.BackendInfo, error)
}

type Proxy struct {
	balancer BackendSelector
}

func NewProxy(balancer BackendSelector) *Proxy {
	return &Proxy{
		balancer: balancer,
	}
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	backend, err := p.balancer.NextActive()
	if err != nil {
		http.Error(w, "No available backends", http.StatusServiceUnavailable)
		return
	}
	targetURL, err := url.Parse(backend.URL)
	if err != nil {
		http.Error(w, "Invalid backend URL", http.StatusInternalServerError)
		return
	}
	reverseProxy := httputil.NewSingleHostReverseProxy(targetURL)
	reverseProxy.ServeHTTP(w, r)
}
