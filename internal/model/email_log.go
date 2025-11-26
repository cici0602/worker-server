package model

import (
	"time"
)

// EmailLog 邮件日志状态常量
const (
	EmailStatusPending = 0 // 待发送
	EmailStatusSuccess = 1 // 发送成功
	EmailStatusFailed  = 2 // 发送失败
)

// EmailLog 邮件日志模型
type EmailLog struct {
	ID           uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint       `gorm:"not null;index:idx_email_logs_user_id" json:"user_id"`
	Email        string     `gorm:"type:varchar(255);not null" json:"email"`
	Subject      string     `gorm:"type:varchar(255);not null" json:"subject"`
	Content      string     `gorm:"type:text" json:"content"`
	Status       int        `gorm:"type:smallint;not null;default:0;index:idx_email_logs_status" json:"status"`
	ErrorMessage string     `gorm:"type:text" json:"error_message"`
	SentAt       *time.Time `gorm:"type:timestamp" json:"sent_at"`
	CreatedAt    time.Time  `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP;index:idx_email_logs_created_at" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName 指定表名
func (EmailLog) TableName() string {
	return "email_logs"
}
