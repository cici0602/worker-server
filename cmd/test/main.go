package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/cici0602/worker-server/internal/config"
	"github.com/cici0602/worker-server/internal/queue/queuetasks"
	"github.com/hibiken/asynq"
)

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "configs/config.yaml", "path to config file")
	userID := flag.Uint("user_id", 1001, "User ID")
	email := flag.String("email", "test@example.com", "Email address")
	loginTime := flag.String("login_time", "", "Login time (default: now)")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 创建 Asynq Client
	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr: cfg.Redis.Addr,
		DB:   cfg.Redis.DB,
	})
	defer client.Close()

	log.Println("Connected to Redis, creating test task...")

	// 处理默认时间
	lt := *loginTime
	if lt == "" {
		lt = time.Now().Format("2006-01-02 15:04:05")
	}

	// 创建测试登录邮件任务
	payload := &queuetasks.SendLoginEmailPayload{
		UserID:     *userID,
		Email:      *email,
		LoginTime:  lt,
		IPAddress:  "192.168.1.100",
		DeviceType: "Desktop - Chrome",
		Location:   "北京市海淀区",
	}

	task, err := queuetasks.NewSendLoginEmailTask(payload)
	if err != nil {
		log.Fatalf("Failed to create task: %v", err)
	}

	// 投递任务
	info, err := client.Enqueue(task, asynq.Queue("default"))
	if err != nil {
		log.Fatalf("Failed to enqueue task: %v", err)
	}

	fmt.Printf("✅ Task enqueued successfully!\n")
	fmt.Printf("   Task ID: %s\n", info.ID)
	fmt.Printf("   Task Type: %s\n", info.Type)
	fmt.Printf("   Queue: %s\n", info.Queue)
	fmt.Printf("   Max Retry: %d\n", info.MaxRetry)
	fmt.Printf("   Timeout: %s\n", info.Timeout)

	log.Println("Test task created. Check worker logs for processing status.")
}
