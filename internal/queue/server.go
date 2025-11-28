package queue

import (
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

// ServerConfig Asynq Server 配置
type ServerConfig struct {
	RedisClient *redis.Client
	Concurrency int
}

// NewAsynqServer 创建 Asynq Server
func NewAsynqServer(cfg *ServerConfig) *asynq.Server {
	return asynq.NewServer(
		asynq.RedisClientOpt{Addr: cfg.RedisClient.Options().Addr},
		asynq.Config{
			// 并发 Worker 数量
			Concurrency: cfg.Concurrency,
			// 队列优先级权重
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
			// 重试延迟函数（指数退避）
			RetryDelayFunc: func(n int, err error, task *asynq.Task) time.Duration {
				// 第1次重试: 1分钟后
				// 第2次重试: 2分钟后
				// 第3次重试: 4分钟后
				return time.Duration(1<<uint(n)) * time.Minute
			},
		},
	)
}
