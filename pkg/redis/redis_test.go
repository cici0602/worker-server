package redis

import (
	"context"
	"testing"
	"time"

	"github.com/cici0602/worker-server/internal/config"
	"github.com/cici0602/worker-server/pkg/logger"
)

func init() {
	_ = logger.Init(&logger.Config{Level: "error", Output: "console"})
}

func TestNewRedisClient(t *testing.T) {
	cfg := &config.RedisConfig{
		Addr:     "127.0.0.1:36379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	if err := client.Ping(ctx); err != nil {
		t.Errorf("Failed to ping Redis: %v", err)
	}

	redisClient := client.GetClient()
	if redisClient == nil {
		t.Error("GetClient() should return non-nil redis.Client")
	}
}

func TestRedisClient_HealthCheck(t *testing.T) {
	cfg := &config.RedisConfig{
		Addr:     "127.0.0.1:36379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	if err := client.HealthCheck(ctx, 3, time.Millisecond*100); err != nil {
		t.Errorf("HealthCheck failed: %v", err)
	}
}

func TestRedisClient_SetGetDel(t *testing.T) {
	cfg := &config.RedisConfig{
		Addr:     "127.0.0.1:36379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	testKey := "test:key:123"
	testValue := "test-value"

	if err := client.Set(ctx, testKey, testValue, time.Minute); err != nil {
		t.Errorf("Set failed: %v", err)
	}

	val, err := client.Get(ctx, testKey)
	if err != nil {
		t.Errorf("Get failed: %v", err)
	}
	if val != testValue {
		t.Errorf("Expected value %s, got %s", testValue, val)
	}

	exists, err := client.Exists(ctx, testKey)
	if err != nil {
		t.Errorf("Exists failed: %v", err)
	}
	if exists != 1 {
		t.Errorf("Expected key to exist, got %d", exists)
	}

	if err := client.Del(ctx, testKey); err != nil {
		t.Errorf("Del failed: %v", err)
	}

	exists, err = client.Exists(ctx, testKey)
	if err != nil {
		t.Errorf("Exists after Del failed: %v", err)
	}
	if exists != 0 {
		t.Errorf("Expected key to not exist after Del, got %d", exists)
	}
}

func TestRedisClient_SetNX(t *testing.T) {
	cfg := &config.RedisConfig{
		Addr:     "127.0.0.1:36379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	testKey := "test:setnx:key"
	defer client.Del(ctx, testKey)

	ok, err := client.SetNX(ctx, testKey, "value1", time.Minute)
	if err != nil {
		t.Errorf("SetNX failed: %v", err)
	}
	if !ok {
		t.Error("First SetNX should return true")
	}

	ok, err = client.SetNX(ctx, testKey, "value2", time.Minute)
	if err != nil {
		t.Errorf("Second SetNX failed: %v", err)
	}
	if ok {
		t.Error("Second SetNX should return false")
	}
}

func TestNewRedisClient_InvalidConfig(t *testing.T) {
	cfg := &config.RedisConfig{
		Addr:     "invalid-host:6379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	_, err := NewRedisClient(cfg)
	if err == nil {
		t.Error("Expected error for invalid redis config, got nil")
	}
}
