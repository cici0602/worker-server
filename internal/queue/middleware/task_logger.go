package middleware

import (
	"context"
	"encoding/json"
	"time"

	"github.com/cici0602/worker-server/internal/model"
	"github.com/cici0602/worker-server/internal/repository"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

// TaskLoggerMiddleware 任务日志中间件
type TaskLoggerMiddleware struct {
	repos  repository.Repositories
	logger *zap.Logger
}

// NewTaskLoggerMiddleware 创建任务日志中间件
func NewTaskLoggerMiddleware(repos repository.Repositories, logger *zap.Logger) *TaskLoggerMiddleware {
	return &TaskLoggerMiddleware{
		repos:  repos,
		logger: logger,
	}
}

// Handle 中间件处理函数
func (m *TaskLoggerMiddleware) Handle(next asynq.Handler) asynq.Handler {
	return asynq.HandlerFunc(func(ctx context.Context, task *asynq.Task) error {
		startTime := time.Now()

		// 从 task 的 Metadata 中获取任务信息
		taskID := task.ResultWriter().TaskID()

		// 序列化 payload 为 JSONB
		var payloadMap map[string]interface{}
		if err := json.Unmarshal(task.Payload(), &payloadMap); err != nil {
			m.logger.Error("failed to unmarshal payload",
				zap.String("task_id", taskID),
				zap.Error(err))
			payloadMap = make(map[string]interface{})
		}

		// 创建任务日志记录
		taskLog := &model.TaskLog{
			TaskID:     taskID,
			TaskType:   task.Type(),
			QueueName:  "default", // 默认队列
			Payload:    model.JSONB(payloadMap),
			Status:     model.TaskStatusProcessing,
			RetryCount: 0,
			MaxRetry:   3,
		}

		// 插入任务日志
		if createErr := m.repos.GetTaskLogRepository().CreateTaskLog(taskLog); createErr != nil {
			m.logger.Error("failed to create task log",
				zap.String("task_id", taskID),
				zap.Error(createErr))
		}

		// 执行任务
		err := next.ProcessTask(ctx, task)

		// 计算执行耗时
		completedAt := time.Now()
		durationMs := completedAt.Sub(startTime).Milliseconds()

		// 更新任务状态
		var status int
		var errorMsg string

		if err != nil {
			status = model.TaskStatusFailed
			errorMsg = err.Error()
			m.logger.Error("task execution failed",
				zap.String("task_id", taskID),
				zap.String("task_type", task.Type()),
				zap.Int64("duration_ms", durationMs),
				zap.Error(err))
		} else {
			status = model.TaskStatusSuccess
			m.logger.Info("task execution succeeded",
				zap.String("task_id", taskID),
				zap.String("task_type", task.Type()),
				zap.Int64("duration_ms", durationMs))
		}

		// 更新任务日志
		if updateErr := m.repos.GetTaskLogRepository().UpdateTaskStatus(
			taskID,
			status,
			errorMsg,
			&completedAt,
			durationMs,
		); updateErr != nil {
			m.logger.Error("failed to update task log",
				zap.String("task_id", taskID),
				zap.Error(updateErr))
		}

		return err
	})
}
