# Round Robin Load Balancer

A simple yet robust HTTP load balancer implementation in Go that distributes incoming requests across multiple backend servers using a round-robin algorithm.

## Features

- **Round-Robin Distribution**: Evenly distributes requests across available backend servers
- **Health Checking**: Automatically monitors backend server health every 20 seconds
- **Automatic Failover**: Redirects traffic away from unhealthy servers
- **Retry Mechanism**: Attempts to retry failed requests up to 3 times
- **Concurrent Safe**: Thread-safe operations using atomic counters and mutexes
- **Comprehensive Logging**: Detailed logs for monitoring and debugging

## Architecture

```
                    ┌─────────────────┐
                    │                 │
                    │   Client        │
                    │                 │
                    └─────────┬───────┘
                              │
                              │ HTTP Request
                              ▼
                    ┌─────────────────┐
                    │                 │
                    │ Load Balancer   │
                    │   (Port 7070)   │
                    │                 │
                    └─────────┬───────┘
                              │
                   ┌──────────┼──────────┐
                   │          │          │
          ┌────────▼───┐ ┌────▼────┐ ┌───▼─────┐
          │            │ │         │ │         │
          │ Backend 1  │ │Backend 2│ │Backend N│
          │(Port 8081) │ │(Port    │ │(Port    │
          │            │ │ 8082)   │ │ 808X)   │
          └────────────┘ └─────────┘ └─────────┘

         Round-Robin Algorithm:
         Request 1 → Backend 1
         Request 2 → Backend 2  
         Request 3 → Backend 1
         Request 4 → Backend 2
         ...
```

## How It Works

### 1. Round-Robin Algorithm
The load balancer maintains an atomic counter that increments with each request, ensuring thread-safe distribution of requests across backends.

### 2. Health Monitoring
- Every 20 seconds, the load balancer checks each backend's health
- Uses TCP connection attempts to determine if a backend is alive
- Automatically marks unhealthy backends as "down"

### 3. Error Handling & Retries
- If a request fails, it retries up to 3 times on the same backend
- After 3 failed retries, marks the backend as down
- Attempts the request on the next available backend
- Maximum of 3 total attempts across all backends

### 4. Automatic Recovery
- Health checks continuously monitor backend status
- Automatically brings backends back online when they recover

## Getting Started

### Prerequisites
- Go 1.16 or higher

### Running the Load Balancer

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd round-robin-lb
   ```

2. **Start the load balancer**
   ```bash
   go run main.go
   ```
   The load balancer will start on port `7070`

3. **Set up backend servers**
   
   Create simple backend servers for testing:
   
   **Backend Server 1** (save as `backend1.go`):
   ```go
   package main
   
   import (
       "fmt"
       "log"
       "net/http"
   )
   
   func main() {
       http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
           fmt.Fprintf(w, "Response from Backend Server 1\n")
       })
       log.Println("Backend Server 1 starting on :8081")
       log.Fatal(http.ListenAndServe(":8081", nil))
   }
   ```
   
   **Backend Server 2** (save as `backend2.go`):
   ```go
   package main
   
   import (
       "fmt"
       "log"
       "net/http"
   )
   
   func main() {
       http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
           fmt.Fprintf(w, "Response from Backend Server 2\n")
       })
       log.Println("Backend Server 2 starting on :8082")
       log.Fatal(http.ListenAndServe(":8082", nil))
   }
   ```

4. **Start backend servers** (in separate terminals):
   ```bash
   go run backend1.go
   ```
   ```bash
   go run backend2.go
   ```

5. **Test the load balancer**:
   ```bash
   curl http://localhost:7070
   curl http://localhost:7070
   curl http://localhost:7070
   ```
   
   You should see responses alternating between Backend Server 1 and 2.

## Configuration

The load balancer is currently configured for two backend servers:
- `http://localhost:8081`
- `http://localhost:8082`

To add more backends or change URLs, modify the `main()` function in `main.go`:

```go
// Add more backends
backend3URL, _ := url.Parse("http://localhost:8083")
serverPool.AddBackend(&Backend{
    URL:          backend3URL,
    alive:        true,
    ReverseProxy: httputil.NewSingleHostReverseProxy(backend3URL),
})
```

## Monitoring

The load balancer provides comprehensive logging:

```
2025/08/06 14:37:12 Load Balancer started at :7070
2025/08/06 14:37:32 Starting health check...
2025/08/06 14:37:32 http://localhost:8081 [up]
2025/08/06 14:37:32 http://localhost:8082 [up]
2025/08/06 14:37:32 Health check completed
```

## Key Components

### Backend
Represents a backend server with:
- URL and alive status
- Thread-safe status updates using mutex
- Reverse proxy for request forwarding

### ServerPool
Manages the collection of backends:
- Round-robin selection algorithm
- Atomic operations for thread safety
- Health checking capabilities

### Load Balancer Function
- Handles incoming HTTP requests
- Implements retry logic
- Manages request context and attempts

## Learning Objectives

This project demonstrates:

1. **Load Balancing Algorithms**: Round-robin implementation
2. **Reverse Proxy**: Using Go's `httputil.ReverseProxy`
3. **Concurrency**: Thread-safe operations with mutexes and atomic operations
4. **Health Monitoring**: TCP-based health checks
5. **Error Handling**: Graceful degradation and retry mechanisms
6. **HTTP Server Development**: Building robust HTTP services in Go

## Contributing

Feel free to fork this project and submit pull requests for improvements or additional features!

## License

This project is open source and available under the [MIT License](LICENSE).
