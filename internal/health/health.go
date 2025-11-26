package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/cici0602/worker-server/pkg/database"
	"github.com/cici0602/worker-server/pkg/redis"
	"go.uber.org/zap"
)

type Status string

const (
	StatusHealthy   Status = "healthy"
	StatusUnhealthy Status = "unhealthy"
)

type ServiceStatus struct {
	Status  Status `json:"status"`
	Message string `json:"message,omitempty"`
}

type HealthResponse struct {
	Status   Status                   `json:"status"`
	Services map[string]ServiceStatus `json:"services"`
}

type Server struct {
	server      *http.Server
	postgres    *database.PostgresDB
	redis       *redis.RedisClient
	logger      *zap.Logger
	httpTimeout time.Duration
}

type Config struct {
	Port        string
	Postgres    *database.PostgresDB
	Redis       *redis.RedisClient
	Logger      *zap.Logger
	HTTPTimeout time.Duration
}

func NewServer(cfg *Config) *Server {
	if cfg.HTTPTimeout == 0 {
		cfg.HTTPTimeout = 5 * time.Second
	}

	s := &Server{
		postgres:    cfg.Postgres,
		redis:       cfg.Redis,
		logger:      cfg.Logger,
		httpTimeout: cfg.HTTPTimeout,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.healthHandler)
	mux.HandleFunc("/readiness", s.readinessHandler)
	mux.HandleFunc("/liveness", s.livenessHandler)

	s.server = &http.Server{
		Addr:         cfg.Port,
		Handler:      mux,
		ReadTimeout:  cfg.HTTPTimeout,
		WriteTimeout: cfg.HTTPTimeout,
	}

	return s
}

func (s *Server) Start() error {
	s.logger.Info("starting health check server", zap.String("addr", s.server.Addr))
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down health check server")
	return s.server.Shutdown(ctx)
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), s.httpTimeout)
	defer cancel()

	response := s.checkHealth(ctx)

	w.Header().Set("Content-Type", "application/json")
	if response.Status == StatusHealthy {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	json.NewEncoder(w).Encode(response)
}

func (s *Server) readinessHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), s.httpTimeout)
	defer cancel()

	response := s.checkHealth(ctx)

	w.Header().Set("Content-Type", "application/json")
	if response.Status == StatusHealthy {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	json.NewEncoder(w).Encode(response)
}

func (s *Server) livenessHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "alive",
	})
}

func (s *Server) checkHealth(ctx context.Context) *HealthResponse {
	response := &HealthResponse{
		Status:   StatusHealthy,
		Services: make(map[string]ServiceStatus),
	}

	if err := s.postgres.HealthCheck(3, time.Second); err != nil {
		response.Status = StatusUnhealthy
		response.Services["postgres"] = ServiceStatus{
			Status:  StatusUnhealthy,
			Message: err.Error(),
		}
		s.logger.Error("postgres health check failed", zap.Error(err))
	} else {
		response.Services["postgres"] = ServiceStatus{
			Status: StatusHealthy,
		}
	}

	if err := s.redis.HealthCheck(ctx, 3, time.Second); err != nil {
		response.Status = StatusUnhealthy
		response.Services["redis"] = ServiceStatus{
			Status:  StatusUnhealthy,
			Message: err.Error(),
		}
		s.logger.Error("redis health check failed", zap.Error(err))
	} else {
		response.Services["redis"] = ServiceStatus{
			Status: StatusHealthy,
		}
	}

	return response
}
