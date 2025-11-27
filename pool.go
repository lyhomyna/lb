package main

import (
	"log"
	"sync"
	"sync/atomic"
)

type ServerPool struct {
	backends []*Backend
	current uint64
}

func (s *ServerPool) AddBackend(backend *Backend) {
	s.backends = append(s.backends, backend)
}
	
// NextIndex atomically increase the counter and return an index
func (s *ServerPool) NextIndex() int {
	// loop over circle
	return int(atomic.AddUint64(&s.current, uint64(1)) % uint64(len(s.backends)))
}

func (s *ServerPool) GetNextPeer() *Backend {
	// loop entire backends
	next := s.NextIndex()
	// start from the next and a full cycle
	l := len(s.backends) + next

	for i := next; i < l; i++ {
		idx := i % len(s.backends)

		if s.backends[idx].IsAlive() {
			if i != next {
				// update current index
				atomic.StoreUint64(&s.current, uint64(idx))
			}
			return s.backends[idx]
		}
	}
	return nil
}

// HealthCheck pings the backends and update the status
func (s *ServerPool) HealthCheck() {
	var wg sync.WaitGroup

	for _, b := range s.backends {
		wg.Add(1)

		go func(backend *Backend) {
			defer wg.Done()

			alive := isBackendAlive(b.URL)
			b.SetAlive(alive)

			status := "up"
			if !alive {
				status = "down"
			}
			log.Printf("%s [%s]\n", b.URL, status)
		}(b)

		wg.Wait()
	}
}
