package testutil

import (
	"context"
	"fmt"
	"time"

	"github.com/cici0602/worker-server/internal/config"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestConfig 测试环境配置（连接 Docker 容器）
var TestConfig = struct {
	PostgresDSN string
	RedisAddr   string
}{
	PostgresDSN: "host=localhost port=5432 user=postgres password=postgres123 dbname=worker_db sslmode=disable",
	RedisAddr:   "localhost:36379",
}

// SetupTestDB 创建测试数据库连接
func SetupTestDB() (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(TestConfig.PostgresDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to test database: %w", err)
	}

	// 表已通过迁移脚本创建，无需 AutoMigrate

	return db, nil
}

// SetupTestRedis 创建测试 Redis 连接
func SetupTestRedis() (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr: TestConfig.RedisAddr,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to test redis: %w", err)
	}

	return client, nil
}

// CleanupEmailLogs 清理 email_logs 表
func CleanupEmailLogs(db *gorm.DB) error {
	return db.Exec("TRUNCATE TABLE email_logs RESTART IDENTITY CASCADE").Error
}

// CleanupTaskLogs 清理 task_logs 表
func CleanupTaskLogs(db *gorm.DB) error {
	return db.Exec("TRUNCATE TABLE task_logs RESTART IDENTITY CASCADE").Error
}

// CleanupAllTables 清理所有测试表
func CleanupAllTables(db *gorm.DB) error {
	if err := CleanupEmailLogs(db); err != nil {
		return err
	}
	return CleanupTaskLogs(db)
}

// FlushRedis 清理 Redis 测试数据
func FlushRedis(client *redis.Client) error {
	ctx := context.Background()
	return client.FlushDB(ctx).Err()
}

// GetTestEmailConfig 获取测试邮件配置（mock）
func GetTestEmailConfig() *config.EmailConfig {
	return &config.EmailConfig{
		SMTPHost: "localhost",
		SMTPPort: 1025,
		Username: "test",
		Password: "test",
		From:     "test@example.com",
	}
}
