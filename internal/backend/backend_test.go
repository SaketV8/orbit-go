package backend_test

import (
	"testing"

	"github.com/saketV8/orbit-go/internal/backend"
)

// Backend Tests

func TestNewBackend(t *testing.T) {
	b := backend.NewBackend("http://localhost:8080")

	if b.Url.String() != "http://localhost:8080" {
		t.Errorf("expected URL http://localhost:8080, got %s", b.Url.String())
	}

	if !b.IsAlive() {
		t.Error("expected backend to be alive initially")
	}

	if b.Weight.Load() != 1 {
		t.Errorf("expected weight 1, got %d", b.Weight.Load())
	}

	if b.GetConnCount() != 0 {
		t.Errorf("expected connection count 0, got %d", b.GetConnCount())
	}
}

func TestBackendConnCount(t *testing.T) {
	b := backend.NewBackend("http://localhost:8080")

	b.IncConnCount()
	if b.GetConnCount() != 1 {
		t.Errorf("expected connection count 1, got %d", b.GetConnCount())
	}

	b.DecConnCount()
	if b.GetConnCount() != 0 {
		t.Errorf("expected connection count 0, got %d", b.GetConnCount())
	}
}

func TestBackendAliveSetter(t *testing.T) {
	b := backend.NewBackend("http://localhost:8080")

	b.SetAlive(false)
	if b.IsAlive() {
		t.Error("expected backend to be dead")
	}

	b.SetAlive(true)
	if !b.IsAlive() {
		t.Error("expected backend to be alive")
	}
}
