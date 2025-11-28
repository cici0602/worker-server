package task

import (
	"time"

	"github.com/cici0602/worker-server/internal/model"
	"gorm.io/gorm"
)

// TaskLogRepository 任务日志数据访问接口
type TaskLogRepository interface {
	CreateTaskLog(log *model.TaskLog) error
	UpdateTaskStatus(taskID string, status int, errorMsg string, completedAt *time.Time, durationMs int64) error
	GetTaskLogByTaskID(taskID string) (*model.TaskLog, bool, error)
	GetTaskLogsByType(taskType string, page, pageSize int) ([]*model.TaskLog, int64, error)
	GetFailedTasks(limit int) ([]*model.TaskLog, error)
	GetTaskStatistics(startTime, endTime time.Time) (map[string]interface{}, error)
}

// taskLogRepository 任务日志数据访问实现
type taskLogRepository struct {
	db *gorm.DB
}

// NewTaskLogRepository 创建任务日志 Repository
func NewTaskLogRepository(db *gorm.DB) TaskLogRepository {
	return &taskLogRepository{db: db}
}

// CreateTaskLog 创建任务日志
func (r *taskLogRepository) CreateTaskLog(log *model.TaskLog) error {
	return r.db.Create(log).Error
}

// UpdateTaskStatus 更新任务状态
func (r *taskLogRepository) UpdateTaskStatus(taskID string, status int, errorMsg string, completedAt *time.Time, durationMs int64) error {
	updates := map[string]interface{}{
		"status": status,
	}

	if errorMsg != "" {
		updates["error_message"] = errorMsg
	}

	if completedAt != nil {
		updates["completed_at"] = completedAt
	}

	if durationMs > 0 {
		updates["duration_ms"] = durationMs
	}

	return r.db.Model(&model.TaskLog{}).Where("task_id = ?", taskID).Updates(updates).Error
}

// GetTaskLogByTaskID 根据任务 ID 获取任务日志
func (r *taskLogRepository) GetTaskLogByTaskID(taskID string) (*model.TaskLog, bool, error) {
	var log model.TaskLog
	err := r.db.Where("task_id = ?", taskID).First(&log).Error

	if err == gorm.ErrRecordNotFound {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, err
	}

	return &log, true, nil
}

// GetTaskLogsByType 根据任务类型分页获取任务日志
func (r *taskLogRepository) GetTaskLogsByType(taskType string, page, pageSize int) ([]*model.TaskLog, int64, error) {
	var logs []*model.TaskLog
	var total int64

	query := r.db.Model(&model.TaskLog{}).Where("task_type = ?", taskType)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// GetFailedTasks 获取失败的任务
func (r *taskLogRepository) GetFailedTasks(limit int) ([]*model.TaskLog, error) {
	var logs []*model.TaskLog
	err := r.db.Where("status = ?", model.TaskStatusFailed).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error

	return logs, err
}

// GetTaskStatistics 获取任务统计信息
func (r *taskLogRepository) GetTaskStatistics(startTime, endTime time.Time) (map[string]interface{}, error) {
	var results []struct {
		TaskType string
		Status   int
		Count    int64
	}

	err := r.db.Model(&model.TaskLog{}).
		Select("task_type, status, COUNT(*) as count").
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Group("task_type, status").
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	// 转换为更友好的格式
	statistics := make(map[string]interface{})
	typeStats := make(map[string]map[string]int64)

	for _, result := range results {
		if _, exists := typeStats[result.TaskType]; !exists {
			typeStats[result.TaskType] = make(map[string]int64)
		}

		switch result.Status {
		case model.TaskStatusPending:
			typeStats[result.TaskType]["pending"] = result.Count
		case model.TaskStatusProcessing:
			typeStats[result.TaskType]["processing"] = result.Count
		case model.TaskStatusSuccess:
			typeStats[result.TaskType]["success"] = result.Count
		case model.TaskStatusFailed:
			typeStats[result.TaskType]["failed"] = result.Count
		}
	}

	statistics["by_type"] = typeStats

	// 计算总计
	var totalStats struct {
		TotalTasks int64
		Success    int64
		Failed     int64
		Pending    int64
		Processing int64
	}

	r.db.Model(&model.TaskLog{}).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Count(&totalStats.TotalTasks)

	r.db.Model(&model.TaskLog{}).
		Where("created_at BETWEEN ? AND ? AND status = ?", startTime, endTime, model.TaskStatusSuccess).
		Count(&totalStats.Success)

	r.db.Model(&model.TaskLog{}).
		Where("created_at BETWEEN ? AND ? AND status = ?", startTime, endTime, model.TaskStatusFailed).
		Count(&totalStats.Failed)

	r.db.Model(&model.TaskLog{}).
		Where("created_at BETWEEN ? AND ? AND status = ?", startTime, endTime, model.TaskStatusPending).
		Count(&totalStats.Pending)

	r.db.Model(&model.TaskLog{}).
		Where("created_at BETWEEN ? AND ? AND status = ?", startTime, endTime, model.TaskStatusProcessing).
		Count(&totalStats.Processing)

	statistics["total"] = map[string]int64{
		"total":      totalStats.TotalTasks,
		"success":    totalStats.Success,
		"failed":     totalStats.Failed,
		"pending":    totalStats.Pending,
		"processing": totalStats.Processing,
	}

	return statistics, nil
}
