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
	count := flag.Int("count", 50, "number of tasks to create")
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

	log.Printf("Connected to Redis, creating %d test tasks...\n", *count)

	successCount := 0
	failCount := 0
	startTime := time.Now()

	// 批量创建任务
	for i := 1; i <= *count; i++ {
		payload := &queuetasks.SendLoginEmailPayload{
			UserID:     uint(1000 + i),
			Email:      fmt.Sprintf("user%d@example.com", i),
			LoginTime:  time.Now().Format("2006-01-02 15:04:05"),
			IPAddress:  "192.168.1.100",
			DeviceType: "Desktop",
			Location:   "北京",
		}

		task, err := queuetasks.NewSendLoginEmailTask(payload)
		if err != nil {
			log.Printf("❌ Failed to create task %d: %v\n", i, err)
			failCount++
			continue
		}

		// 投递任务
		_, err = client.Enqueue(task, asynq.Queue("default"))
		if err != nil {
			log.Printf("❌ Failed to enqueue task %d: %v\n", i, err)
			failCount++
			continue
		}

		successCount++
		if i%10 == 0 {
			log.Printf("Progress: %d/%d tasks created", i, *count)
		}
	}

	duration := time.Since(startTime)

	fmt.Printf("\n✅ Batch task creation completed!\n")
	fmt.Printf("   Total: %d tasks\n", *count)
	fmt.Printf("   Success: %d tasks\n", successCount)
	fmt.Printf("   Failed: %d tasks\n", failCount)
	fmt.Printf("   Duration: %s\n", duration)
	fmt.Printf("   Rate: %.2f tasks/second\n\n", float64(successCount)/duration.Seconds())
	fmt.Println("Check worker logs for processing status.")
}
