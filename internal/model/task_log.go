package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// TaskLog 任务日志状态常量
const (
	TaskStatusPending    = 0 // 待处理
	TaskStatusProcessing = 1 // 处理中
	TaskStatusSuccess    = 2 // 成功
	TaskStatusFailed     = 3 // 失败
)

// JSONB 自定义类型用于处理 PostgreSQL JSONB 字段
type JSONB map[string]interface{}

// Value 实现 driver.Valuer 接口
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan 实现 sql.Scanner 接口
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}

	return json.Unmarshal(bytes, j)
}

// TaskLog 任务日志模型
type TaskLog struct {
	ID           uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	TaskID       string     `gorm:"type:varchar(255);not null;unique;index:idx_task_logs_task_id" json:"task_id"`
	TaskType     string     `gorm:"type:varchar(100);not null;index:idx_task_logs_task_type" json:"task_type"`
	Payload      JSONB      `gorm:"type:jsonb" json:"payload"`
	Status       int        `gorm:"type:smallint;not null;default:0;index:idx_task_logs_status" json:"status"`
	ErrorMessage string     `gorm:"type:text" json:"error_message"`
	RetryCount   int        `gorm:"type:integer;not null;default:0" json:"retry_count"`
	MaxRetry     int        `gorm:"type:integer;not null;default:3" json:"max_retry"`
	QueueName    string     `gorm:"type:varchar(50);not null;default:'default';index:idx_task_logs_queue_name" json:"queue_name"`
	DurationMs   int64      `gorm:"type:bigint" json:"duration_ms"`
	CompletedAt  *time.Time `gorm:"type:timestamp" json:"completed_at"`
	CreatedAt    time.Time  `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP;index:idx_task_logs_created_at" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName 指定表名
func (TaskLog) TableName() string {
	return "task_logs"
}
