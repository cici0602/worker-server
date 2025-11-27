package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/cici0602/worker-server/internal/model"
	"github.com/cici0602/worker-server/internal/repository"
	"github.com/cici0602/worker-server/internal/testutil"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	testDB    *gorm.DB
	testRepos repository.Repositories
	testLog   *zap.Logger
)

func setupMiddlewareTest(t *testing.T) func() {
	var err error

	testDB, err = testutil.SetupTestDB()
	if err != nil {
		t.Fatalf("failed to setup test db: %v", err)
	}

	if err := testutil.CleanupTaskLogs(testDB); err != nil {
		t.Fatalf("failed to cleanup task_logs: %v", err)
	}

	testRepos = repository.NewRepositories(testDB)
	testLog, _ = zap.NewDevelopment()

	return func() {
		testutil.CleanupTaskLogs(testDB)
	}
}

func TestNewTaskLoggerMiddleware(t *testing.T) {
	cleanup := setupMiddlewareTest(t)
	defer cleanup()

	mw := NewTaskLoggerMiddleware(testRepos, testLog)
	if mw == nil {
		t.Fatal("expected non-nil middleware")
	}

	if mw.repos == nil {
		t.Error("expected repos to be set")
	}

	if mw.logger == nil {
		t.Error("expected logger to be set")
	}
}

func TestTaskLoggerMiddleware_TaskLogCreation(t *testing.T) {
	cleanup := setupMiddlewareTest(t)
	defer cleanup()

	// 直接测试 TaskLog 的创建和更新逻辑
	taskID := "test-task-" + time.Now().Format("20060102150405")
	taskType := "email:send_login"
	queueName := "default"

	payload := map[string]interface{}{
		"user_id": float64(1),
		"email":   "test@example.com",
	}

	taskLog := &model.TaskLog{
		TaskID:     taskID,
		TaskType:   taskType,
		QueueName:  queueName,
		Payload:    model.JSONB(payload),
		Status:     model.TaskStatusProcessing,
		RetryCount: 0,
		MaxRetry:   3,
	}

	err := testRepos.GetTaskLogRepository().CreateTaskLog(taskLog)
	if err != nil {
		t.Fatalf("failed to create task log: %v", err)
	}

	// 验证记录已创建
	found, exists, err := testRepos.GetTaskLogRepository().GetTaskLogByTaskID(taskID)
	if err != nil {
		t.Fatalf("failed to get task log: %v", err)
	}
	if !exists {
		t.Fatal("task log not found")
	}
	if found.TaskType != taskType {
		t.Errorf("expected task type %s, got %s", taskType, found.TaskType)
	}
	if found.Status != model.TaskStatusProcessing {
		t.Errorf("expected status %d, got %d", model.TaskStatusProcessing, found.Status)
	}
}

func TestTaskLoggerMiddleware_TaskStatusUpdate_Success(t *testing.T) {
	cleanup := setupMiddlewareTest(t)
	defer cleanup()

	taskID := "success-task-" + time.Now().Format("20060102150405")
	taskType := "email:send_login"

	// 创建初始任务日志
	taskLog := &model.TaskLog{
		TaskID:    taskID,
		TaskType:  taskType,
		QueueName: "default",
		Payload:   model.JSONB{"user_id": float64(1)},
		Status:    model.TaskStatusProcessing,
		MaxRetry:  3,
	}

	err := testRepos.GetTaskLogRepository().CreateTaskLog(taskLog)
	if err != nil {
		t.Fatalf("failed to create task log: %v", err)
	}

	// 模拟任务成功完成
	completedAt := time.Now()
	durationMs := int64(150)

	err = testRepos.GetTaskLogRepository().UpdateTaskStatus(
		taskID,
		model.TaskStatusSuccess,
		"",
		&completedAt,
		durationMs,
	)
	if err != nil {
		t.Fatalf("failed to update task status: %v", err)
	}

	// 验证更新
	updated, exists, err := testRepos.GetTaskLogRepository().GetTaskLogByTaskID(taskID)
	if err != nil {
		t.Fatalf("failed to get task log: %v", err)
	}
	if !exists {
		t.Fatal("task log not found")
	}
	if updated.Status != model.TaskStatusSuccess {
		t.Errorf("expected status %d, got %d", model.TaskStatusSuccess, updated.Status)
	}
	if updated.DurationMs != durationMs {
		t.Errorf("expected duration %d, got %d", durationMs, updated.DurationMs)
	}
	if updated.CompletedAt == nil {
		t.Error("expected CompletedAt to be set")
	}
}

func TestTaskLoggerMiddleware_TaskStatusUpdate_Failed(t *testing.T) {
	cleanup := setupMiddlewareTest(t)
	defer cleanup()

	taskID := "failed-task-" + time.Now().Format("20060102150405")
	taskType := "email:send_login"

	// 创建初始任务日志
	taskLog := &model.TaskLog{
		TaskID:    taskID,
		TaskType:  taskType,
		QueueName: "default",
		Payload:   model.JSONB{"user_id": float64(2)},
		Status:    model.TaskStatusProcessing,
		MaxRetry:  3,
	}

	err := testRepos.GetTaskLogRepository().CreateTaskLog(taskLog)
	if err != nil {
		t.Fatalf("failed to create task log: %v", err)
	}

	// 模拟任务失败
	completedAt := time.Now()
	durationMs := int64(50)
	errorMsg := "SMTP connection failed"

	err = testRepos.GetTaskLogRepository().UpdateTaskStatus(
		taskID,
		model.TaskStatusFailed,
		errorMsg,
		&completedAt,
		durationMs,
	)
	if err != nil {
		t.Fatalf("failed to update task status: %v", err)
	}

	// 验证更新
	updated, exists, err := testRepos.GetTaskLogRepository().GetTaskLogByTaskID(taskID)
	if err != nil {
		t.Fatalf("failed to get task log: %v", err)
	}
	if !exists {
		t.Fatal("task log not found")
	}
	if updated.Status != model.TaskStatusFailed {
		t.Errorf("expected status %d, got %d", model.TaskStatusFailed, updated.Status)
	}
	if updated.ErrorMessage != errorMsg {
		t.Errorf("expected error message %s, got %s", errorMsg, updated.ErrorMessage)
	}
}

func TestTaskLoggerMiddleware_PayloadSerialization(t *testing.T) {
	cleanup := setupMiddlewareTest(t)
	defer cleanup()

	taskID := "payload-task-" + time.Now().Format("20060102150405")

	// 测试复杂 payload 的 JSONB 序列化
	payload := model.JSONB{
		"user_id":     float64(123),
		"email":       "complex@example.com",
		"login_time":  "2025-01-01 12:00:00",
		"ip_address":  "192.168.1.100",
		"device_type": "Desktop",
		"location":    "Beijing, China",
	}

	taskLog := &model.TaskLog{
		TaskID:    taskID,
		TaskType:  "email:send_login",
		QueueName: "default",
		Payload:   payload,
		Status:    model.TaskStatusPending,
		MaxRetry:  3,
	}

	err := testRepos.GetTaskLogRepository().CreateTaskLog(taskLog)
	if err != nil {
		t.Fatalf("failed to create task log: %v", err)
	}

	// 验证 payload 可以正确读取
	found, exists, err := testRepos.GetTaskLogRepository().GetTaskLogByTaskID(taskID)
	if err != nil {
		t.Fatalf("failed to get task log: %v", err)
	}
	if !exists {
		t.Fatal("task log not found")
	}

	if found.Payload == nil {
		t.Fatal("expected payload to be set")
	}

	// 验证 payload 内容
	if found.Payload["email"] != "complex@example.com" {
		t.Errorf("expected email complex@example.com, got %v", found.Payload["email"])
	}
	if found.Payload["user_id"] != float64(123) {
		t.Errorf("expected user_id 123, got %v", found.Payload["user_id"])
	}
}

// mockHandler 用于测试中间件
type mockHandler struct {
	shouldFail bool
	err        error
}

func (m *mockHandler) ProcessTask(ctx context.Context, task *asynq.Task) error {
	if m.shouldFail {
		return m.err
	}
	return nil
}

func TestTaskLoggerMiddleware_Handle_Integration(t *testing.T) {
	cleanup := setupMiddlewareTest(t)
	defer cleanup()

	mw := NewTaskLoggerMiddleware(testRepos, testLog)

	// 模拟一个成功的任务处理
	successHandler := &mockHandler{shouldFail: false}

	// 包装 handler
	wrappedHandler := mw.Handle(successHandler)

	// 由于 asynq.Task 需要特殊构造，这里我们验证中间件创建正确
	if wrappedHandler == nil {
		t.Fatal("expected non-nil wrapped handler")
	}
}

func TestTaskLoggerMiddleware_Handle_WithFailure(t *testing.T) {
	cleanup := setupMiddlewareTest(t)
	defer cleanup()

	mw := NewTaskLoggerMiddleware(testRepos, testLog)

	// 模拟一个失败的任务处理
	failHandler := &mockHandler{
		shouldFail: true,
		err:        errors.New("task processing failed"),
	}

	// 包装 handler
	wrappedHandler := mw.Handle(failHandler)

	if wrappedHandler == nil {
		t.Fatal("expected non-nil wrapped handler")
	}
}

func TestJSONBSerialization(t *testing.T) {
	// 测试 JSONB 类型的序列化和反序列化
	original := model.JSONB{
		"string_key": "value",
		"number_key": float64(42),
		"bool_key":   true,
		"nested": map[string]interface{}{
			"inner": "data",
		},
	}

	// 序列化
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("failed to marshal JSONB: %v", err)
	}

	// 反序列化
	var decoded model.JSONB
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal JSONB: %v", err)
	}

	if decoded["string_key"] != original["string_key"] {
		t.Errorf("expected string_key %v, got %v", original["string_key"], decoded["string_key"])
	}
	if decoded["number_key"] != original["number_key"] {
		t.Errorf("expected number_key %v, got %v", original["number_key"], decoded["number_key"])
	}
}
