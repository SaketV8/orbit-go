package backend

import (
	"fmt"
	"sync"
)

type ServerPool struct {
	backends []*Backend

	// RWMutex --> Can be read my many but write by one
	// and also while being written cannot be accessed
	// we can use Mutex too (-_-)
	mu sync.RWMutex
}

func NewServerPool() *ServerPool {
	return &ServerPool{
		backends: make([]*Backend, 0),
	}
}

func (serverpool *ServerPool) AddBackend(b *Backend) error {
	serverpool.mu.Lock()
	defer serverpool.mu.Unlock()
	// checking if <backend> already exist in <[]backends>
	for _, backend := range serverpool.backends {
		// if utils.UrlAreEqual(backend.Url, b.Url) {
		if backend.Url.String() == b.Url.String() {
			return fmt.Errorf("This backend %v already exist in the server pool :)", b.Url)
		}
	}

	// appending the backend to serverpool if it does not exist already
	serverpool.backends = append(serverpool.backends, b)
	// log.Printf("🌸 Backend %v added in the server pool :)", b.Url)
	return nil
}

func (serverpool *ServerPool) RemoveBackend(b *Backend) error {
	serverpool.mu.Lock()
	defer serverpool.mu.Unlock()

	count := 0
	removed := false // default, this <param> backend is not avalable
	for _, backend := range serverpool.backends {
		// inplace removal of backend in the slice
		// if backend != b {
		// if !utils.UrlAreEqual(backend.Url, b.Url) {
		if backend != b {
			if backend.Url.String() != b.Url.String() {
				serverpool.backends[count] = backend
				count++
			} else {
				// <param> backend found, it means, we removed it
				removed = true
			}
		}
	}
	// now we need only the <count> no of element
	// shrink slice to only have <count> no of element
	serverpool.backends = serverpool.backends[:count]

	// log.Printf("🌸 Backend %v removed from the server pool :)", b.Url)

	if removed {
		return nil
	} else {
		return fmt.Errorf("Backend already removed or does not exist in severpool")
	}
}

// func (serverpool *ServerPool) GetAllBackend() []*Backend {
func (serverpool *ServerPool) GetAllBackend() []*Backend {
	// serverpool.mu.Lock()
	// defer serverpool.mu.Unlock()
	serverpool.mu.RLock()
	defer serverpool.mu.RUnlock()

	// directly returning the pointer to the backend
	// avoid, as it can allow the other func to mutate the slice structure
	// return serverpool.backends

	// creating a copy of slice
	// but underlying container the same pointer or Backend as in orginal <serverpool.backends>
	// length = len(p.backends), capicity = length
	temp := make([]*Backend, len(serverpool.backends))
	copy(temp, serverpool.backends)

	return temp
}

func (serverpool *ServerPool) GetAliveBackend() []*Backend {
	// serverpool.mu.Lock()
	// defer serverpool.mu.Unlock()
	//
	// to avoid deadloack, cause the GetAliveBackend also lock the mutex, so use Rlock, which allow Read (except some case)
	serverpool.mu.RLock()
	defer serverpool.mu.RUnlock()

	all := serverpool.GetAllBackend()
	// length = 0, capicity = len(p.backends)
	res := make([]*Backend, 0, len(all))
	for _, backend := range all {
		if backend.IsAlive() {
			res = append(res, backend)
		}
	}
	return res
}
