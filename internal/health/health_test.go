package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cici0602/worker-server/internal/config"
	"github.com/cici0602/worker-server/pkg/database"
	"github.com/cici0602/worker-server/pkg/logger"
	pkgredis "github.com/cici0602/worker-server/pkg/redis"
	"go.uber.org/zap"
)

func init() {
	// 初始化全局 logger 避免 nil pointer
	logger.Init(&logger.Config{
		Level:  "info",
		Output: "console",
	})
}

func setupHealthTest(t *testing.T) (*database.PostgresDB, *pkgredis.RedisClient, *zap.Logger) {
	// 设置数据库 - 使用真实配置
	dbConfig := &config.DatabaseConfig{
		Host:            "localhost",
		Port:            5432,
		User:            "postgres",
		Password:        "postgres123",
		DBName:          "worker_db",
		SSLMode:         "disable",
		MaxIdleConns:    5,
		MaxOpenConns:    10,
		ConnMaxLifetime: 3600,
	}

	postgresDB, err := database.NewPostgresDB(dbConfig)
	if err != nil {
		t.Fatalf("failed to setup test db: %v", err)
	}

	// 设置 Redis
	redisConfig := &config.RedisConfig{
		Addr:     "localhost:36379",
		Password: "",
		DB:       0,
		PoolSize: 5,
	}

	redisClient, err := pkgredis.NewRedisClient(redisConfig)
	if err != nil {
		t.Fatalf("failed to setup test redis: %v", err)
	}

	logger, _ := zap.NewDevelopment()

	return postgresDB, redisClient, logger
}

func TestHealthServer_LivenessHandler(t *testing.T) {
	postgresDB, redisClient, logger := setupHealthTest(t)
	defer postgresDB.Close()
	defer redisClient.Close()

	server := NewServer(&Config{
		Port:        ":8081",
		Postgres:    postgresDB,
		Redis:       redisClient,
		Logger:      logger,
		HTTPTimeout: 5 * time.Second,
	})

	req := httptest.NewRequest(http.MethodGet, "/liveness", nil)
	w := httptest.NewRecorder()

	server.livenessHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response["status"] != "alive" {
		t.Errorf("expected status 'alive', got %s", response["status"])
	}
}

func TestHealthServer_HealthHandler_AllHealthy(t *testing.T) {
	postgresDB, redisClient, logger := setupHealthTest(t)
	defer postgresDB.Close()
	defer redisClient.Close()

	server := NewServer(&Config{
		Port:        ":8081",
		Postgres:    postgresDB,
		Redis:       redisClient,
		Logger:      logger,
		HTTPTimeout: 5 * time.Second,
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	server.healthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.Status != StatusHealthy {
		t.Errorf("expected status %s, got %s", StatusHealthy, response.Status)
	}

	if response.Services["postgres"].Status != StatusHealthy {
		t.Errorf("expected postgres status %s, got %s", StatusHealthy, response.Services["postgres"].Status)
	}

	if response.Services["redis"].Status != StatusHealthy {
		t.Errorf("expected redis status %s, got %s", StatusHealthy, response.Services["redis"].Status)
	}
}

func TestHealthServer_ReadinessHandler(t *testing.T) {
	postgresDB, redisClient, logger := setupHealthTest(t)
	defer postgresDB.Close()
	defer redisClient.Close()

	server := NewServer(&Config{
		Port:        ":8081",
		Postgres:    postgresDB,
		Redis:       redisClient,
		Logger:      logger,
		HTTPTimeout: 5 * time.Second,
	})

	req := httptest.NewRequest(http.MethodGet, "/readiness", nil)
	w := httptest.NewRecorder()

	server.readinessHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.Status != StatusHealthy {
		t.Errorf("expected status %s, got %s", StatusHealthy, response.Status)
	}
}

func TestHealthResponse_Structure(t *testing.T) {
	response := &HealthResponse{
		Status: StatusHealthy,
		Services: map[string]ServiceStatus{
			"postgres": {Status: StatusHealthy},
			"redis":    {Status: StatusHealthy},
		},
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}

	var decoded HealthResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if decoded.Status != StatusHealthy {
		t.Errorf("expected status %s, got %s", StatusHealthy, decoded.Status)
	}
}

func TestServiceStatus_WithMessage(t *testing.T) {
	status := ServiceStatus{
		Status:  StatusUnhealthy,
		Message: "connection refused",
	}

	data, err := json.Marshal(status)
	if err != nil {
		t.Fatalf("failed to marshal status: %v", err)
	}

	var decoded ServiceStatus
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal status: %v", err)
	}

	if decoded.Status != StatusUnhealthy {
		t.Errorf("expected status %s, got %s", StatusUnhealthy, decoded.Status)
	}
	if decoded.Message != "connection refused" {
		t.Errorf("expected message 'connection refused', got %s", decoded.Message)
	}
}

func TestNewServer_DefaultTimeout(t *testing.T) {
	postgresDB, redisClient, logger := setupHealthTest(t)
	defer postgresDB.Close()
	defer redisClient.Close()

	server := NewServer(&Config{
		Port:     ":8081",
		Postgres: postgresDB,
		Redis:    redisClient,
		Logger:   logger,
	})

	if server.httpTimeout != 5*time.Second {
		t.Errorf("expected default timeout 5s, got %v", server.httpTimeout)
	}
}
