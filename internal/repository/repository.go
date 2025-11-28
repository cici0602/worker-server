package repository

import (
	"github.com/cici0602/worker-server/internal/repository/email"
	"github.com/cici0602/worker-server/internal/repository/task"
	"gorm.io/gorm"
)

// Repositories 统一的 Repository 管理接口
type Repositories interface {
	GetEmailLogRepository() email.EmailLogRepository
	GetTaskLogRepository() task.TaskLogRepository
}

// repositories Repository 管理器实现
type repositories struct {
	emailLogRepo email.EmailLogRepository
	taskLogRepo  task.TaskLogRepository
}

// NewRepositories 创建 Repository 管理器
func NewRepositories(db *gorm.DB) Repositories {
	return &repositories{
		emailLogRepo: email.NewEmailLogRepository(db),
		taskLogRepo:  task.NewTaskLogRepository(db),
	}
}

// GetEmailLogRepository 获取邮件日志 Repository
func (r *repositories) GetEmailLogRepository() email.EmailLogRepository {
	return r.emailLogRepo
}

// GetTaskLogRepository 获取任务日志 Repository
func (r *repositories) GetTaskLogRepository() task.TaskLogRepository {
	return r.taskLogRepo
}
