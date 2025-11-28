package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	configContent := `app:
  name: "test-server"
  env: "test"
server:
  concurrency: 5
database:
  host: "localhost"
  port: 5432
  user: "testuser"
  password: "testpass"
  dbname: "testdb"
  sslmode: "disable"
  max_idle_conns: 5
  max_open_conns: 50
  conn_max_lifetime: 1800
redis:
  addr: "localhost:6379"
  password: "redispass"
  db: 1
  pool_size: 5
email:
  smtp_host: "smtp.test.com"
  smtp_port: 587
  username: "test@test.com"
  password: "emailpass"
  from: "noreply@test.com"
log:
  level: "info"
  output: "json"
`

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write test config file: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if cfg.App.Name != "test-server" {
		t.Errorf("expected app.name to be test-server, got %s", cfg.App.Name)
	}
	if cfg.Server.Concurrency != 5 {
		t.Errorf("expected server.concurrency to be 5, got %d", cfg.Server.Concurrency)
	}
	if cfg.Database.Host != "localhost" {
		t.Errorf("expected database.host to be localhost, got %s", cfg.Database.Host)
	}
	if cfg.Redis.Addr != "localhost:6379" {
		t.Errorf("expected redis.addr to be localhost:6379, got %s", cfg.Redis.Addr)
	}
}

func TestDatabaseConfig_DSN(t *testing.T) {
	cfg := &DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "secret",
		DBName:   "mydb",
		SSLMode:  "disable",
	}

	expected := "host=localhost port=5432 user=postgres password=secret dbname=mydb sslmode=disable"
	if dsn := cfg.DSN(); dsn != expected {
		t.Errorf("expected DSN to be %s, got %s", expected, dsn)
	}
}

func TestConfig_IsDevelopment(t *testing.T) {
	cfg := &Config{App: AppConfig{Env: "development"}}
	if !cfg.IsDevelopment() {
		t.Error("expected IsDevelopment to return true for development env")
	}

	cfg.App.Env = "production"
	if cfg.IsDevelopment() {
		t.Error("expected IsDevelopment to return false for production env")
	}
}

func TestSetDefaults(t *testing.T) {
	cfg := &Config{}
	setDefaults(cfg)

	if cfg.Server.Concurrency != 10 {
		t.Errorf("expected default concurrency to be 10, got %d", cfg.Server.Concurrency)
	}
	if cfg.Database.MaxIdleConns != 10 {
		t.Errorf("expected default max_idle_conns to be 10, got %d", cfg.Database.MaxIdleConns)
	}
	if cfg.Database.MaxOpenConns != 100 {
		t.Errorf("expected default max_open_conns to be 100, got %d", cfg.Database.MaxOpenConns)
	}
	if cfg.Redis.PoolSize != 10 {
		t.Errorf("expected default pool_size to be 10, got %d", cfg.Redis.PoolSize)
	}
}
