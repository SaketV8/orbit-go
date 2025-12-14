package backend_test

import (
	"log"
	"strconv"
	"sync"
	"testing"

	"github.com/saketV8/orbit-go/internal/backend"
)

func TestServerPoolAddRemoveBackend(t *testing.T) {
	sp := backend.NewServerPool()
	b1 := backend.NewBackend("http://localhost:8080")
	b2 := backend.NewBackend("http://localhost:8081")

	sp.AddBackend(b1)
	sp.AddBackend(b2)

	all := sp.GetAllBackend()
	if len(all) != 2 {
		t.Errorf("expected 2 backends, got %d", len(all))
	}

	// Remove one backend
	sp.RemoveBackend(b1)
	all = sp.GetAllBackend()
	if len(all) != 1 {
		t.Errorf("expected 1 backend after removal, got %d", len(all))
	}
	if all[0] != b2 {
		t.Error("expected remaining backend to be b2")
	}
}

func TestServerPoolGetAliveBackend(t *testing.T) {
	sp := backend.NewServerPool()
	b1 := backend.NewBackend("http://localhost:8080")
	b2 := backend.NewBackend("http://localhost:8081")

	b1.SetAlive(true)
	b2.SetAlive(false)

	sp.AddBackend(b1)
	sp.AddBackend(b2)

	alive := sp.GetAliveBackend()
	if len(alive) != 1 {
		t.Errorf("expected 1 alive backend, got %d", len(alive))
	}
	if alive[0] != b1 {
		t.Error("expected alive backend to be b1")
	}
}

func TestServerPoolConcurrency(t *testing.T) {
	sp := backend.NewServerPool()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			urlStr := "http://localhost:" + strconv.Itoa(8000+i)
			b := backend.NewBackend(urlStr)
			sp.AddBackend(b)
		}(i)
	}

	wg.Wait()

	all := sp.GetAllBackend()
	if len(all) != 100 {
		t.Errorf("expected 100 backends, got %d", len(all))
	}
}

func TestGetAllBackendCopySafety(t *testing.T) {
	sp := backend.NewServerPool()
	b := backend.NewBackend("http://localhost:8080")
	sp.AddBackend(b)

	all := sp.GetAllBackend()
	// finalUrl, err := url.Parse("http://malicious:1234")
	// if err != nil {
	// 	log.Fatalf("Error in creating backend instance %v", err)
	// }
	// all[0].Url = finalUrl

	all[0] = backend.NewBackend("http://malicious:1234")

	log.Println("ALL ==>", all[0])

	// original backend should not be affected
	orig := sp.GetAllBackend()

	log.Println("ORGINAL ==>", orig[0])

	if orig[0].Url.String() != "http://localhost:8080" {
		t.Error("original backend slice modified externally")
	}
}
