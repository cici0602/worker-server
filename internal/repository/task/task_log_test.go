package task

import (
	"testing"
	"time"

	"github.com/cici0602/worker-server/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB 创建测试数据库
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// 自动迁移
	if err := db.AutoMigrate(&model.TaskLog{}); err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	return db
}

func TestCreateTaskLog(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskLogRepository(db)

	log := &model.TaskLog{
		TaskID:    "task-123",
		TaskType:  "email:send_login",
		Payload:   model.JSONB{"user_id": 1, "email": "test@example.com"},
		Status:    model.TaskStatusPending,
		QueueName: "default",
		MaxRetry:  3,
	}

	err := repo.CreateTaskLog(log)
	if err != nil {
		t.Errorf("CreateTaskLog failed: %v", err)
	}

	if log.ID == 0 {
		t.Error("Expected log ID to be set after creation")
	}
}

func TestUpdateTaskStatus(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskLogRepository(db)

	// 创建测试日志
	log := &model.TaskLog{
		TaskID:    "task-123",
		TaskType:  "email:send_login",
		Status:    model.TaskStatusPending,
		QueueName: "default",
	}
	repo.CreateTaskLog(log)

	// 更新状态
	completedAt := time.Now()
	err := repo.UpdateTaskStatus(log.TaskID, model.TaskStatusSuccess, "", &completedAt, 1500)
	if err != nil {
		t.Errorf("UpdateTaskStatus failed: %v", err)
	}

	// 验证更新
	updated, found, err := repo.GetTaskLogByTaskID(log.TaskID)
	if err != nil {
		t.Errorf("GetTaskLogByTaskID failed: %v", err)
	}
	if !found {
		t.Error("Log not found after update")
	}
	if updated.Status != model.TaskStatusSuccess {
		t.Errorf("Expected status %d, got %d", model.TaskStatusSuccess, updated.Status)
	}
	if updated.DurationMs != 1500 {
		t.Errorf("Expected duration 1500ms, got %d", updated.DurationMs)
	}
	if updated.CompletedAt == nil {
		t.Error("Expected CompletedAt to be set")
	}
}

func TestGetTaskLogByTaskID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskLogRepository(db)

	// 创建测试日志
	log := &model.TaskLog{
		TaskID:    "task-123",
		TaskType:  "email:send_login",
		Status:    model.TaskStatusPending,
		QueueName: "default",
	}
	repo.CreateTaskLog(log)

	// 查询存在的日志
	found, exists, err := repo.GetTaskLogByTaskID(log.TaskID)
	if err != nil {
		t.Errorf("GetTaskLogByTaskID failed: %v", err)
	}
	if !exists {
		t.Error("Expected log to exist")
	}
	if found.TaskType != log.TaskType {
		t.Errorf("Expected task type %s, got %s", log.TaskType, found.TaskType)
	}

	// 查询不存在的日志
	_, exists, err = repo.GetTaskLogByTaskID("nonexistent-task")
	if err != nil {
		t.Errorf("GetTaskLogByTaskID failed: %v", err)
	}
	if exists {
		t.Error("Expected log to not exist")
	}
}

func TestGetTaskLogsByType(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskLogRepository(db)

	// 创建多个测试日志
	taskType := "email:send_login"
	for i := 0; i < 5; i++ {
		log := &model.TaskLog{
			TaskID:    "task-" + string(rune(i)),
			TaskType:  taskType,
			Status:    model.TaskStatusPending,
			QueueName: "default",
		}
		repo.CreateTaskLog(log)
	}

	// 分页查询
	logs, total, err := repo.GetTaskLogsByType(taskType, 1, 3)
	if err != nil {
		t.Errorf("GetTaskLogsByType failed: %v", err)
	}
	if total != 5 {
		t.Errorf("Expected total 5, got %d", total)
	}
	if len(logs) != 3 {
		t.Errorf("Expected 3 logs in first page, got %d", len(logs))
	}

	// 查询第二页
	logs, total, err = repo.GetTaskLogsByType(taskType, 2, 3)
	if err != nil {
		t.Errorf("GetTaskLogsByType failed: %v", err)
	}
	if len(logs) != 2 {
		t.Errorf("Expected 2 logs in second page, got %d", len(logs))
	}
}

func TestGetFailedTasks(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskLogRepository(db)

	// 创建失败和成功的任务
	for i := 0; i < 3; i++ {
		repo.CreateTaskLog(&model.TaskLog{
			TaskID:       "failed-task-" + string(rune(i)),
			TaskType:     "email:send_login",
			Status:       model.TaskStatusFailed,
			ErrorMessage: "SMTP connection failed",
			QueueName:    "default",
		})
	}
	for i := 0; i < 2; i++ {
		repo.CreateTaskLog(&model.TaskLog{
			TaskID:    "success-task-" + string(rune(i)),
			TaskType:  "email:send_login",
			Status:    model.TaskStatusSuccess,
			QueueName: "default",
		})
	}

	// 获取失败的任务
	logs, err := repo.GetFailedTasks(10)
	if err != nil {
		t.Errorf("GetFailedTasks failed: %v", err)
	}
	if len(logs) != 3 {
		t.Errorf("Expected 3 failed logs, got %d", len(logs))
	}
	for _, log := range logs {
		if log.Status != model.TaskStatusFailed {
			t.Errorf("Expected status %d, got %d", model.TaskStatusFailed, log.Status)
		}
	}
}

func TestGetTaskStatistics(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTaskLogRepository(db)

	// 创建各种状态的任务
	taskType := "email:send_login"
	statuses := []int{
		model.TaskStatusSuccess,
		model.TaskStatusSuccess,
		model.TaskStatusFailed,
		model.TaskStatusPending,
		model.TaskStatusProcessing,
	}

	now := time.Now()
	for i, status := range statuses {
		log := &model.TaskLog{
			TaskID:    "stat-task-" + string(rune(i)),
			TaskType:  taskType,
			Status:    status,
			QueueName: "default",
		}
		// SQLite 不会自动设置 created_at，需要手动设置
		db.Create(log)
		// 确保 created_at 在时间范围内
		db.Model(log).Update("created_at", now)
	}

	// 获取统计信息
	startTime := now.Add(-1 * time.Hour)
	endTime := now.Add(1 * time.Hour)
	stats, err := repo.GetTaskStatistics(startTime, endTime)
	if err != nil {
		t.Errorf("GetTaskStatistics failed: %v", err)
	}

	// 验证统计数据
	if stats == nil {
		t.Error("Expected statistics to be non-nil")
		return
	}

	total, ok := stats["total"].(map[string]int64)
	if !ok {
		t.Error("Expected total statistics")
		return
	}

	if total["total"] != 5 {
		t.Errorf("Expected total 5 tasks, got %d", total["total"])
	}
	if total["success"] != 2 {
		t.Errorf("Expected 2 success tasks, got %d", total["success"])
	}
	if total["failed"] != 1 {
		t.Errorf("Expected 1 failed task, got %d", total["failed"])
	}
	if total["pending"] != 1 {
		t.Errorf("Expected 1 pending task, got %d", total["pending"])
	}
	if total["processing"] != 1 {
		t.Errorf("Expected 1 processing task, got %d", total["processing"])
	}
}
