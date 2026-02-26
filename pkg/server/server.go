package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 5 * time.Second
)

// Server provides HTTP endpoints for metrics, health checks, and status.
type Server struct {
	httpServer *http.Server
}

// NewServer creates a new Server listening on the given address.
func NewServer(addr string) (server *Server) {
	mux := http.NewServeMux()

	mux.Handle("GET /metrics", promhttp.Handler())
	mux.HandleFunc("GET /healthz", handleHealthz)

	server = &Server{
		httpServer: &http.Server{
			Addr:              addr,
			Handler:           mux,
			ReadHeaderTimeout: readHeaderTimeout,
		},
	}

	return server
}

// Start begins serving HTTP requests.
func (s *Server) Start() (err error) {
	listenConfig := &net.ListenConfig{}

	var listener net.Listener

	listener, err = listenConfig.Listen(context.Background(), "tcp", s.httpServer.Addr)
	if err != nil {
		return err
	}

	err = s.httpServer.Serve(listener)

	return err
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) (err error) {
	err = s.httpServer.Shutdown(ctx)

	return err
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	resp := map[string]string{"status": "ok"}

	_ = json.NewEncoder(w).Encode(resp)
}
