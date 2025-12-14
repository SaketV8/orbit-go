package backend

import (
	// "log"
	"net/url"
	"sync"
	"sync/atomic"

	"github.com/saketV8/orbit-go/internal/logger"
)

var log = logger.NewLog("")

type Backend struct {
	Url             *url.URL
	Alive           atomic.Bool
	ConnectionCount atomic.Int64 // int64 have default value 0, so no need to set when initializing
	Weight          atomic.Int32

	// using when trying to acess multiple fields to have consistent result
	// at given time
	mu sync.RWMutex
}

func NewBackend(rawUrl string) *Backend {
	finalUrl, err := url.Parse(rawUrl)
	if err != nil {
		log.Printf("Error in parsing backend url %v", err)
	}

	backend := &Backend{
		Url: finalUrl,
	}

	// later this will be updated by the health checker
	backend.Alive.Store(true)

	// TODO:
	// get this weight from the function param
	backend.Weight.Store(1)

	return backend
}

func NewBackendWithWeight(rawUrl string, weight int32) *Backend {
	finalUrl, err := url.Parse(rawUrl)
	if err != nil {
		log.Printf("Error in parsing backend url %v", err)
	}

	backend := &Backend{
		Url: finalUrl,
	}

	// later this will be updated by the health checker
	backend.Alive.Store(true)

	// TODO:
	// get this weight from the function param
	// backend.Weight.Store(1)

	// getting weight from param
	if weight >= 0 {
		backend.Weight.Store(weight)
	} else {
		backend.Weight.Store(1)
	}

	return backend
}

// getter of Alive
func (backend *Backend) IsAlive() bool {
	return backend.Alive.Load()
}

// setter of Alive
func (backend *Backend) SetAlive(alive bool) {
	backend.Alive.Store(alive)
}

// getter of ConnectionCount
func (backend *Backend) GetConnCount() int64 {
	return backend.ConnectionCount.Load()
}

// setter of ConnectionCount [Increment]
func (backend *Backend) IncConnCount() {
	backend.ConnectionCount.Add(1)
}

// setter of ConnectionCount [Decrement]
func (backend *Backend) DecConnCount() {
	backend.ConnectionCount.Add(-1)
}
