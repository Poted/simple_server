package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

type server struct {
	name   string
	host   string
	port   int
	tls    bool
	router *http.ServeMux
	logger *slog.Logger
}

type serverOption func(*server)

func NewServer(options ...serverOption) *server {

	defaultLogger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	srv := &server{
		name:   "my-server",
		host:   "localhost",
		port:   80,
		tls:    false,
		router: http.NewServeMux(),
		logger: defaultLogger,
	}

	for _, opt := range options {
		opt(srv)
	}

	srv.routes()

	return srv
}

func WithHost(host string) serverOption {
	return func(s *server) {
		s.host = host
	}
}

func WithPort(port int) serverOption {
	return func(s *server) {
		s.port = port
	}
}

func WithTLS() serverOption {
	return func(s *server) {
		s.tls = true
	}
}

func WithLogger(l *slog.Logger) serverOption {
	return func(s *server) {
		s.logger = l
	}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *server) routes() {
	s.router.HandleFunc("GET /", s.handleIndex)
	s.router.HandleFunc("GET /status", s.handleStatus)
	s.router.HandleFunc("GET /hello", s.handleHello)
}

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.logger.Info(
		"request received",
		"path", r.URL.Path,
		"method", r.Method,
		"client_ip", r.RemoteAddr,
	)

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "Welcome to %s!", s.name)
}

func (s *server) handleStatus(w http.ResponseWriter, r *http.Request) {
	s.logger.Info(
		"request received",
		"path", r.URL.Path,
		"method", r.Method,
		"client_ip", r.RemoteAddr,
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"server": s.name,
	})
}

func (s *server) handleHello(w http.ResponseWriter, r *http.Request) {
	s.logger.Info(
		"request received",
		"path", r.URL.Path,
		"method", r.Method,
		"client_ip", r.RemoteAddr,
	)

	fmt.Fprintf(w, "Hello from %s!", s.name)
}

func (s *server) Run() error {
	addr := fmt.Sprintf("%s:%d", s.host, s.port)

	s.logger.Info("server starting",
		"address", addr,
		"tls", s.tls,
		"env", "production",
	)

	if s.tls {
		return http.ListenAndServeTLS(addr, "server.crt", "server.key", s)
	}
	return http.ListenAndServe(addr, s)
}
