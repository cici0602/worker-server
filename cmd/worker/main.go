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
	"github.com/cici0602/worker-server/internal/health"
	"github.com/cici0602/worker-server/internal/queue"
	"github.com/cici0602/worker-server/internal/queue/handlers"
	"github.com/cici0602/worker-server/internal/queue/middleware"
	"github.com/cici0602/worker-server/internal/repository"
	"github.com/cici0602/worker-server/pkg/database"
	"github.com/cici0602/worker-server/pkg/email"
	"github.com/cici0602/worker-server/pkg/logger"
	"github.com/cici0602/worker-server/pkg/redis"
	"github.com/hibiken/asynq"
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

	// 初始化 Repositories
	repos := repository.NewRepositories(postgresDB.GetDB())
	logger.Info("Repositories initialized")

	// 创建邮件客户端
	emailClient := email.NewClient(&email.Config{
		SMTPHost: cfg.Email.SMTPHost,
		SMTPPort: cfg.Email.SMTPPort,
		Username: cfg.Email.Username,
		Password: cfg.Email.Password,
		From:     cfg.Email.From,
	})
	logger.Info("Email client created")

	// 创建 Asynq Server
	asynqServer := queue.NewAsynqServer(&queue.ServerConfig{
		RedisClient: redisClient.GetClient(),
		Concurrency: cfg.Server.Concurrency,
	})
	logger.Info("Asynq server created",
		zap.Int("concurrency", cfg.Server.Concurrency))

	// 创建 ServeMux
	mux := asynq.NewServeMux()

	// 注册任务日志中间件
	taskLoggerMw := middleware.NewTaskLoggerMiddleware(repos, logger.GetLogger())
	mux.Use(taskLoggerMw.Handle)
	logger.Info("Task logger middleware registered")

	// 注册所有 Handler
	handlerRegistry := handlers.NewHandlerRegistry(
		repos,
		emailClient,
		redisClient.GetClient(),
		logger.GetLogger(),
	)
	handlerRegistry.RegisterAll(mux)
	logger.Info("All handlers registered")

	// 创建健康检查服务器
	healthServer := health.NewServer(&health.Config{
		Port:     ":8081",
		Postgres: postgresDB,
		Redis:    redisClient,
		Logger:   logger.GetLogger(),
	})

	// 启动健康检查服务器 (非阻塞)
	go func() {
		logger.Info("Starting health check server on :8081")
		if err := healthServer.Start(); err != nil {
			logger.Error("Health check server error", zap.Error(err))
		}
	}()

	// 启动 Asynq Server (非阻塞)
	go func() {
		logger.Info("Starting Asynq server...")
		if err := asynqServer.Run(mux); err != nil {
			logger.Fatal("Failed to run Asynq server", zap.Error(err))
		}
	}()

	logger.Info("Worker server started successfully")

	// 等待系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("Worker server is running. Press Ctrl+C to exit.")

	<-sigChan
	logger.Info("Shutting down worker server...")

	// 优雅关闭 (最多等待30秒)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 关闭健康检查服务器
	logger.Info("Stopping health check server...")
	if err := healthServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("Failed to shutdown health check server", zap.Error(err))
	}

	// 关闭 Asynq Server
	logger.Info("Stopping Asynq server...")
	asynqServer.Shutdown()

	// 等待关闭完成或超时
	select {
	case <-shutdownCtx.Done():
		logger.Warn("Shutdown timeout exceeded, forcing exit")
	case <-time.After(100 * time.Millisecond):
		logger.Info("Asynq server stopped")
	}

	logger.Info("Worker server stopped gracefully")
}
