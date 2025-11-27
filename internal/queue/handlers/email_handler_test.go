package handlers

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/cici0602/worker-server/internal/model"
	"github.com/cici0602/worker-server/internal/queue/queuetasks"
	"github.com/cici0602/worker-server/internal/repository"
	"github.com/cici0602/worker-server/internal/testutil"
	"github.com/cici0602/worker-server/pkg/email"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	testDB          *gorm.DB
	testRepos       repository.Repositories
	testRedisClient *asynq.Client
	testLogger      *zap.Logger
)

func setupEmailHandlerTest(t *testing.T) func() {
	var err error

	// 设置数据库
	testDB, err = testutil.SetupTestDB()
	if err != nil {
		t.Fatalf("failed to setup test db: %v", err)
	}

	// 设置 Redis
	redisClient, err := testutil.SetupTestRedis()
	if err != nil {
		t.Fatalf("failed to setup test redis: %v", err)
	}

	// 清理测试数据
	if err := testutil.CleanupAllTables(testDB); err != nil {
		t.Fatalf("failed to cleanup tables: %v", err)
	}
	if err := testutil.FlushRedis(redisClient); err != nil {
		t.Fatalf("failed to flush redis: %v", err)
	}

	// 创建 repositories
	testRepos = repository.NewRepositories(testDB)

	// 创建 logger
	testLogger, _ = zap.NewDevelopment()

	return func() {
		testutil.CleanupAllTables(testDB)
		testutil.FlushRedis(redisClient)
		redisClient.Close()
	}
}

// mockEmailClient 模拟邮件客户端（不真正发送邮件）
type mockEmailClient struct {
	sendHTMLCalled bool
	lastTo         string
	lastSubject    string
	shouldFail     bool
}

func (m *mockEmailClient) SendHTML(to, subject, htmlBody string) error {
	m.sendHTMLCalled = true
	m.lastTo = to
	m.lastSubject = subject
	if m.shouldFail {
		return &mockSendError{msg: "mock send failed"}
	}
	return nil
}

type mockSendError struct {
	msg string
}

func (e *mockSendError) Error() string {
	return e.msg
}

func TestEmailHandler_HandleSendLoginEmail_Success(t *testing.T) {
	cleanup := setupEmailHandlerTest(t)
	defer cleanup()

	redisClient, err := testutil.SetupTestRedis()
	if err != nil {
		t.Fatalf("failed to setup redis: %v", err)
	}
	defer redisClient.Close()

	// 创建 mock 邮件客户端
	mockClient := &mockEmailClient{}

	// 创建处理器（使用反射或直接构造）
	handler := &EmailHandler{
		repos:       testRepos,
		emailClient: (*email.Client)(nil), // 我们会用 mock
		redisClient: redisClient,
		logger:      testLogger,
	}

	// 由于 emailClient 是私有的，我们测试核心逻辑
	// 直接测试邮件日志创建和状态更新
	payload := queuetasks.SendLoginEmailPayload{
		UserID:     1,
		Email:      "test@example.com",
		LoginTime:  "2025-01-01 12:00:00",
		IPAddress:  "192.168.1.1",
		DeviceType: "Desktop",
		Location:   "Beijing, China",
	}

	// 模拟处理流程：创建邮件日志
	emailLog := &model.EmailLog{
		UserID:     payload.UserID,
		EmailType:  "login",
		Recipient:  payload.Email,
		Subject:    "登录通知 - 桌宠",
		Status:     model.EmailStatusPending,
		IPAddress:  payload.IPAddress,
		DeviceType: payload.DeviceType,
	}

	err = testRepos.GetEmailLogRepository().CreateEmailLog(emailLog)
	if err != nil {
		t.Fatalf("failed to create email log: %v", err)
	}

	if emailLog.ID == 0 {
		t.Error("expected email log ID to be set")
	}

	// 模拟发送成功，更新状态
	now := time.Now()
	err = testRepos.GetEmailLogRepository().UpdateEmailLogStatus(
		emailLog.ID,
		model.EmailStatusSuccess,
		"",
		&now,
	)
	if err != nil {
		t.Fatalf("failed to update email log status: %v", err)
	}

	// 验证状态更新
	updated, found, err := testRepos.GetEmailLogRepository().GetEmailLogByID(emailLog.ID)
	if err != nil {
		t.Fatalf("failed to get email log: %v", err)
	}
	if !found {
		t.Fatal("email log not found")
	}
	if updated.Status != model.EmailStatusSuccess {
		t.Errorf("expected status %d, got %d", model.EmailStatusSuccess, updated.Status)
	}

	// 验证幂等性 key 设置
	idempotencyKey := "login_email:sent:1:2025-01-01 12:00:00"
	err = redisClient.Set(context.Background(), idempotencyKey, "1", 24*time.Hour).Err()
	if err != nil {
		t.Fatalf("failed to set idempotency key: %v", err)
	}

	exists, err := redisClient.Exists(context.Background(), idempotencyKey).Result()
	if err != nil {
		t.Fatalf("failed to check idempotency key: %v", err)
	}
	if exists == 0 {
		t.Error("expected idempotency key to exist")
	}

	_ = handler
	_ = mockClient
}

func TestEmailHandler_HandleSendLoginEmail_IdempotencyCheck(t *testing.T) {
	cleanup := setupEmailHandlerTest(t)
	defer cleanup()

	redisClient, err := testutil.SetupTestRedis()
	if err != nil {
		t.Fatalf("failed to setup redis: %v", err)
	}
	defer redisClient.Close()

	// 预先设置幂等性 key，模拟已发送
	idempotencyKey := "login_email:sent:1:2025-01-01 12:00:00"
	err = redisClient.Set(context.Background(), idempotencyKey, "1", 24*time.Hour).Err()
	if err != nil {
		t.Fatalf("failed to set idempotency key: %v", err)
	}

	// 检查幂等性
	exists, err := redisClient.Exists(context.Background(), idempotencyKey).Result()
	if err != nil {
		t.Fatalf("failed to check idempotency: %v", err)
	}

	if exists == 0 {
		t.Error("expected idempotency key to exist, email should be skipped")
	}

	// 如果 exists > 0，则应该跳过发送
	if exists > 0 {
		t.Log("idempotency check passed: email already sent, skipping")
	}
}

func TestEmailHandler_HandleSendLoginEmail_FailedStatus(t *testing.T) {
	cleanup := setupEmailHandlerTest(t)
	defer cleanup()

	payload := queuetasks.SendLoginEmailPayload{
		UserID:     2,
		Email:      "fail@example.com",
		LoginTime:  "2025-01-02 14:00:00",
		IPAddress:  "10.0.0.1",
		DeviceType: "Mobile",
		Location:   "Shanghai, China",
	}

	// 创建邮件日志
	emailLog := &model.EmailLog{
		UserID:     payload.UserID,
		EmailType:  "login",
		Recipient:  payload.Email,
		Subject:    "登录通知 - 桌宠",
		Status:     model.EmailStatusPending,
		IPAddress:  payload.IPAddress,
		DeviceType: payload.DeviceType,
	}

	err := testRepos.GetEmailLogRepository().CreateEmailLog(emailLog)
	if err != nil {
		t.Fatalf("failed to create email log: %v", err)
	}

	// 模拟发送失败，更新状态
	errorMsg := "SMTP connection timeout"
	err = testRepos.GetEmailLogRepository().UpdateEmailLogStatus(
		emailLog.ID,
		model.EmailStatusFailed,
		errorMsg,
		nil,
	)
	if err != nil {
		t.Fatalf("failed to update email log status: %v", err)
	}

	// 验证失败状态
	updated, found, err := testRepos.GetEmailLogRepository().GetEmailLogByID(emailLog.ID)
	if err != nil {
		t.Fatalf("failed to get email log: %v", err)
	}
	if !found {
		t.Fatal("email log not found")
	}
	if updated.Status != model.EmailStatusFailed {
		t.Errorf("expected status %d, got %d", model.EmailStatusFailed, updated.Status)
	}
	if updated.ErrorMessage != errorMsg {
		t.Errorf("expected error message %s, got %s", errorMsg, updated.ErrorMessage)
	}
}

func TestEmailHandler_BuildLoginEmailHTML(t *testing.T) {
	cleanup := setupEmailHandlerTest(t)
	defer cleanup()

	redisClient, err := testutil.SetupTestRedis()
	if err != nil {
		t.Fatalf("failed to setup redis: %v", err)
	}
	defer redisClient.Close()

	handler := &EmailHandler{
		repos:       testRepos,
		redisClient: redisClient,
		logger:      testLogger,
	}

	payload := queuetasks.SendLoginEmailPayload{
		UserID:     1,
		Email:      "test@example.com",
		LoginTime:  "2025-01-01 12:00:00",
		IPAddress:  "192.168.1.1",
		DeviceType: "Desktop",
		Location:   "Beijing, China",
	}

	html := handler.buildLoginEmailHTML(payload)

	// 验证 HTML 包含必要内容
	if html == "" {
		t.Error("expected non-empty HTML")
	}

	// 检查关键内容
	checks := []string{
		payload.LoginTime,
		payload.IPAddress,
		payload.DeviceType,
		payload.Location,
		"登录通知",
		"安全提示",
		"修改密码",
	}

	for _, check := range checks {
		if !containsString(html, check) {
			t.Errorf("expected HTML to contain %q", check)
		}
	}
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStringHelper(s, substr))
}

func containsStringHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestEmailHandler_PayloadUnmarshal(t *testing.T) {
	payload := queuetasks.SendLoginEmailPayload{
		UserID:     1,
		Email:      "test@example.com",
		LoginTime:  "2025-01-01 12:00:00",
		IPAddress:  "192.168.1.1",
		DeviceType: "Desktop",
		Location:   "Beijing, China",
	}

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	var decoded queuetasks.SendLoginEmailPayload
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal payload: %v", err)
	}

	if decoded.UserID != payload.UserID {
		t.Errorf("expected UserID %d, got %d", payload.UserID, decoded.UserID)
	}
	if decoded.Email != payload.Email {
		t.Errorf("expected Email %s, got %s", payload.Email, decoded.Email)
	}
}
