package database

import (
	"testing"
	"time"

	"github.com/cici0602/worker-server/internal/config"
	"github.com/cici0602/worker-server/pkg/logger"
)

func init() {
	_ = logger.Init(&logger.Config{Level: "error", Output: "console"})
}

func TestNewPostgresDB(t *testing.T) {
	cfg := &config.DatabaseConfig{
		Host:            "127.0.0.1",
		Port:            5432,
		User:            "postgres",
		Password:        "postgres123",
		DBName:          "worker_db",
		SSLMode:         "disable",
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		ConnMaxLifetime: 3600,
	}

	db, err := NewPostgresDB(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Errorf("Failed to ping PostgreSQL: %v", err)
	}

	gormDB := db.GetDB()
	if gormDB == nil {
		t.Error("GetDB() should return non-nil gorm.DB")
	}
}

func TestPostgresDB_HealthCheck(t *testing.T) {
	cfg := &config.DatabaseConfig{
		Host:            "127.0.0.1",
		Port:            5432,
		User:            "postgres",
		Password:        "postgres123",
		DBName:          "worker_db",
		SSLMode:         "disable",
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		ConnMaxLifetime: 3600,
	}

	db, err := NewPostgresDB(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	if err := db.HealthCheck(3, time.Millisecond*100); err != nil {
		t.Errorf("HealthCheck failed: %v", err)
	}
}

func TestNewPostgresDB_InvalidConfig(t *testing.T) {
	cfg := &config.DatabaseConfig{
		Host:     "invalid-host",
		Port:     5432,
		User:     "postgres",
		Password: "wrong",
		DBName:   "nonexistent",
		SSLMode:  "disable",
	}

	_, err := NewPostgresDB(cfg)
	if err == nil {
		t.Error("Expected error for invalid database config, got nil")
	}
}
