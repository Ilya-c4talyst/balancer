package backends

import (
	"testing"
)

func TestNextActive_RoundRobin(t *testing.T) {
	b := NewBackends("http://a,http://b,http://c")

	want := []string{"http://a", "http://b", "http://c", "http://a"}
	for i, wantURL := range want {
		got, err := b.NextActive()
		if err != nil {
			t.Fatalf("step %d: unexpected error: %v", i, err)
		}
		if got.URL != wantURL {
			t.Errorf("step %d: got %s, want %s", i, got.URL, wantURL)
		}
	}
}

func TestNextActive_SkipsInactive(t *testing.T) {
	b := NewBackends("http://a,http://b,http://c")
	b.backends[1].Active = false

	first, err := b.NextActive()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if first.URL != "http://a" {
		t.Errorf("got %s, want http://a", first.URL)
	}

	second, err := b.NextActive()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if second.URL != "http://c" {
		t.Errorf("got %s, want http://c", second.URL)
	}
}

func TestNextActive_AllInactive(t *testing.T) {
	b := NewBackends("http://a,http://b")
	b.backends[0].Active = false
	b.backends[1].Active = false

	_, err := b.NextActive()
	if err == nil {
		t.Fatal("expected error when all backends inactive, got nil")
	}
}

func TestNextActive_Empty(t *testing.T) {
	b := &Balancer{}
	_, err := b.NextActive()
	if err == nil {
		t.Fatal("expected error on empty balancer, got nil")
	}
}

func TestCheckActive_ThresholdNotReached(t *testing.T) {
	b := &BackendInfo{Active: true, FailedCount: 2}
	b.CheckActive()
	if !b.Active {
		t.Error("backend should stay active at FailedCount=2")
	}
}

func TestCheckActive_ThresholdReached(t *testing.T) {
	b := &BackendInfo{Active: true, FailedCount: 3}
	b.CheckActive()
	if b.Active {
		t.Error("backend should be inactive at FailedCount=3")
	}
}

func TestRecoverActive(t *testing.T) {
	b := &BackendInfo{Active: false, FailedCount: 5}
	b.RecoverActive()

	if !b.Active {
		t.Error("backend should be active after RecoverActive")
	}
	if b.FailedCount != 0 {
		t.Errorf("FailedCount should be 0, got %d", b.FailedCount)
	}
}

func TestNewBackends_ParsesURLs(t *testing.T) {
	b := NewBackends("http://a,http://b")

	if b.count != 2 {
		t.Fatalf("expected 2 backends, got %d", b.count)
	}
	if b.backends[0].URL != "http://a" {
		t.Errorf("unexpected URL[0]: %s", b.backends[0].URL)
	}
	if b.backends[1].URL != "http://b" {
		t.Errorf("unexpected URL[1]: %s", b.backends[1].URL)
	}
}

func TestNewBackends_AllActiveByDefault(t *testing.T) {
	b := NewBackends("http://a,http://b,http://c")
	for i, backend := range b.backends {
		if !backend.Active {
			t.Errorf("backend[%d] should be active by default", i)
		}
	}
}
