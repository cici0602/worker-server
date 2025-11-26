package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cici0602/worker-server/internal/config"
	"github.com/cici0602/worker-server/pkg/database"
	"github.com/cici0602/worker-server/pkg/logger"
	"github.com/cici0602/worker-server/pkg/redis"
	"go.uber.org/zap"
)

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "configs/config.yaml", "path to config file")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	if err := logger.Init(&logger.Config{
		Level:  cfg.Log.Level,
		Output: cfg.Log.Output,
	}); err != nil {
		fmt.Printf("Failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting worker server",
		zap.String("app", cfg.App.Name),
		zap.String("env", cfg.App.Env),
	)

	// 连接 PostgreSQL
	postgresDB, err := database.NewPostgresDB(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to PostgreSQL", zap.Error(err))
	}
	defer func() {
		if err := postgresDB.Close(); err != nil {
			logger.Error("Failed to close PostgreSQL connection", zap.Error(err))
		}
	}()

	// 连接 Redis
	redisClient, err := redis.NewRedisClient(&cfg.Redis)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Error("Failed to close Redis connection", zap.Error(err))
		}
	}()

	// 健康检查
	ctx := context.Background()
	if err := postgresDB.HealthCheck(3, time.Second); err != nil {
		logger.Fatal("PostgreSQL health check failed", zap.Error(err))
	}
	if err := redisClient.HealthCheck(ctx, 3, time.Second); err != nil {
		logger.Fatal("Redis health check failed", zap.Error(err))
	}

	logger.Info("All services connected successfully")

	// 等待系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("Worker server is running. Press Ctrl+C to exit.")

	<-sigChan
	logger.Info("Shutting down worker server...")

	// 优雅关闭 (最多等待30秒)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 这里后续会添加 Asynq Server 的关闭逻辑
	_ = shutdownCtx

	logger.Info("Worker server stopped gracefully")
}
