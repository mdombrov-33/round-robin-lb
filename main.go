package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

// Keys to use with the context package
const (
	Attempts int = iota
	Retry
)

// Backend holds the details of a backend server
type Backend struct {
	URL          *url.URL
	alive        bool
	mux          sync.RWMutex
	ReverseProxy *httputil.ReverseProxy
}

// SetAlive sets the alive status of a backend
func (b *Backend) SetAlive(alive bool) {
	b.mux.Lock()
	b.alive = alive
	b.mux.Unlock()
}

// IsAlive returns the alive status of a backend
func (b *Backend) IsAlive() (alive bool) {
	b.mux.RLock()
	alive = b.alive
	b.mux.RUnlock()
	return
}

// ServerPool holds the collection of backends
type ServerPool struct {
	backends []*Backend
	current  uint64
}

// NextIndex atomically increments the current index and returns it
func (s *ServerPool) NextIndex() int {
	return int(atomic.AddUint64(&s.current, uint64(1)) % uint64(len(s.backends)))
}

// GetNextPeer returns the next active backend using a round-robin approach
func (s *ServerPool) GetNextPeer() *Backend {
	// Loop the entire backends to find out an Alive backend
	next := s.NextIndex()
	l := len(s.backends) + next // start from next and move a full cycle
	for i := next; i < l; i++ {
		idx := i % len(s.backends) // take an index by modding with length
		// if we have an alive backend, use it and store if its not the original one
		if s.backends[idx].IsAlive() {
			if i != next {
				atomic.StoreUint64(&s.current, uint64(idx)) // mark the current index
			}
			return s.backends[idx]
		}
	}
	return nil // no alive backend found
}

// AddBackend adds a new backend to the server pool
func (s *ServerPool) AddBackend(backend *Backend) {
	s.backends = append(s.backends, backend)
}

// GetAttemptsFromContext returns the attempts for a request
func GetAttemptsFromContext(r *http.Request) int {
	if attempts, ok := r.Context().Value(Attempts).(int); ok {
		return attempts
	}
	return 1
}

// GetRetryFromContext returns the retry count for a request
func GetRetryFromContext(r *http.Request) int {
	if retry, ok := r.Context().Value(Retry).(int); ok {
		return retry
	}
	return 0
}

// lb load balances the incoming request
func lb(w http.ResponseWriter, r *http.Request) {
	attempts := GetAttemptsFromContext(r)
	if attempts > 3 {
		log.Printf("%s(%s) Max attempts reached, terminating\n", r.RemoteAddr, r.URL.Path)
		http.Error(w, "Service not available", http.StatusServiceUnavailable)
		return
	}

	peer := serverPool.GetNextPeer()
	if peer != nil {
		peer.ReverseProxy.ServeHTTP(w, r)
		return
	}

	http.Error(w, "Service not available", http.StatusServiceUnavailable)
}

// isBackendAlive checks whether a backend is Alive by establishing a TCP connection
func isBackendAlive(u *url.URL) bool {
	timeout := 2 * time.Second
	conn, err := net.DialTimeout("tcp", u.Host, timeout)
	if err != nil {
		log.Println("Site unreachable, error: ", err)
		return false
	}
	_ = conn.Close() // close it, we don't need to maintain this connection
	return true
}

// HealthCheck pings the backends and updates the status
func (s *ServerPool) HealthCheck() {
	for _, b := range s.backends {
		status := "up"
		alive := isBackendAlive(b.URL)
		b.SetAlive(alive)
		if !alive {
			status = "down"
		}
		log.Printf("%s [%s]\n", b.URL, status)
	}
}

// healthCheck runs a routine to check the status of the backends every 20 secs
func healthCheck() {
	t := time.NewTicker(time.Second * 20)
	for {
		select {
		case <-t.C:
			log.Println("Starting health check...")
			serverPool.HealthCheck()
			log.Println("Health check completed")
		}
	}
}

// MarkBackendStatus changes a backend's status
func (s *ServerPool) MarkBackendStatus(backendURL *url.URL, alive bool) {
	for _, b := range s.backends {
		if b.URL.String() == backendURL.String() {
			b.SetAlive(alive)
			break
		}
	}
}

var serverPool ServerPool

func main() {
	fmt.Println("Starting load balancer...")

	// Define backend server URLs
	backend1URL, _ := url.Parse("http://localhost:8081")
	backend2URL, _ := url.Parse("http://localhost:8082")

	// Initialize the server pool
	serverPool.AddBackend(&Backend{
		URL:          backend1URL,
		alive:        true,
		ReverseProxy: httputil.NewSingleHostReverseProxy(backend1URL),
	})
	serverPool.AddBackend(&Backend{
		URL:          backend2URL,
		alive:        true,
		ReverseProxy: httputil.NewSingleHostReverseProxy(backend2URL),
	})

	// Set up the error handler for the reverse proxies
	for _, backend := range serverPool.backends {
		b := backend // capture the current backend in a new variable
		b.ReverseProxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
			log.Printf("[%s] %s\n", b.URL.Host, e.Error())
			retries := GetRetryFromContext(r)
			if retries < 3 {
				select {
				case <-time.After(10 * time.Millisecond):
					// Log the retry
					log.Printf("Retrying request to %s\n", b.URL.Host)
					ctx := context.WithValue(r.Context(), Retry, retries+1)
					// Recursive call to ServeHTTP for retry
					b.ReverseProxy.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}

			// After 3 retries, mark this backend as down
			serverPool.MarkBackendStatus(b.URL, false)

			// If the same request routing for a few attempts with different backends, increase the count
			attempts := GetAttemptsFromContext(r)
			log.Printf("%s(%s) Attempting retry %d\n", r.RemoteAddr, r.URL.Path, attempts)
			ctx := context.WithValue(r.Context(), Attempts, attempts+1)
			lb(w, r.WithContext(ctx))
		}
	}

	// Start the health check routine
	go healthCheck()

	// The port the load balancer will run on
	const port = 7070
	log.Printf("Load Balancer started at :%d\n", port)

	// Set the lb function as the handler for all requests
	http.HandleFunc("/", lb)

	// Start the server
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil); err != nil {
		log.Fatal(err)
	}
}
