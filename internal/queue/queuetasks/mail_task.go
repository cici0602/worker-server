package queuetasks

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

// SendLoginEmailPayload 登录邮件任务载荷
type SendLoginEmailPayload struct {
	UserID     uint   `json:"user_id"`
	Email      string `json:"email"`
	LoginTime  string `json:"login_time"`
	IPAddress  string `json:"ip_address"`
	DeviceType string `json:"device_type"`
	Location   string `json:"location"`
}

// NewSendLoginEmailTask 创建登录邮件发送任务
func NewSendLoginEmailTask(payload *SendLoginEmailPayload) (*asynq.Task, error) {
	// 序列化载荷
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	// 生成唯一任务ID: login_email:{user_id}:{timestamp}
	taskID := fmt.Sprintf("login_email:%d:%d", payload.UserID, time.Now().Unix())

	// 创建任务
	task := asynq.NewTask(
		TypeEmailSendLogin,
		payloadBytes,
		asynq.TaskID(taskID),          // 设置唯一任务ID
		asynq.MaxRetry(3),             // 最大重试3次
		asynq.Timeout(30*time.Second), // 超时30秒
		asynq.Queue("default"),        // 使用 default 队列
	)

	return task, nil
}
