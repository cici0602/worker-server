package email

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
	if err := db.AutoMigrate(&model.EmailLog{}); err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	return db
}

func TestCreateEmailLog(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEmailLogRepository(db)

	log := &model.EmailLog{
		UserID:    1,
		EmailType: "login",
		Recipient: "test@example.com",
		Subject:   "Test Email",
		Content:   "This is a test email",
		Status:    model.EmailStatusPending,
	}

	err := repo.CreateEmailLog(log)
	if err != nil {
		t.Errorf("CreateEmailLog failed: %v", err)
	}

	if log.ID == 0 {
		t.Error("Expected log ID to be set after creation")
	}
}

func TestUpdateEmailLogStatus(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEmailLogRepository(db)

	// 创建测试日志
	log := &model.EmailLog{
		UserID:    1,
		EmailType: "login",
		Recipient: "test@example.com",
		Subject:   "Test Email",
		Status:    model.EmailStatusPending,
	}
	repo.CreateEmailLog(log)

	// 更新状态
	sentAt := time.Now()
	err := repo.UpdateEmailLogStatus(log.ID, model.EmailStatusSuccess, "", &sentAt)
	if err != nil {
		t.Errorf("UpdateEmailLogStatus failed: %v", err)
	}

	// 验证更新
	updated, found, err := repo.GetEmailLogByID(log.ID)
	if err != nil {
		t.Errorf("GetEmailLogByID failed: %v", err)
	}
	if !found {
		t.Error("Log not found after update")
	}
	if updated.Status != model.EmailStatusSuccess {
		t.Errorf("Expected status %d, got %d", model.EmailStatusSuccess, updated.Status)
	}
	if updated.SentAt == nil {
		t.Error("Expected SentAt to be set")
	}
}

func TestGetEmailLogByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEmailLogRepository(db)

	// 创建测试日志
	log := &model.EmailLog{
		UserID:    1,
		EmailType: "login",
		Recipient: "test@example.com",
		Subject:   "Test Email",
		Status:    model.EmailStatusPending,
	}
	repo.CreateEmailLog(log)

	// 查询存在的日志
	found, exists, err := repo.GetEmailLogByID(log.ID)
	if err != nil {
		t.Errorf("GetEmailLogByID failed: %v", err)
	}
	if !exists {
		t.Error("Expected log to exist")
	}
	if found.Recipient != log.Recipient {
		t.Errorf("Expected recipient %s, got %s", log.Recipient, found.Recipient)
	}

	// 查询不存在的日志
	_, exists, err = repo.GetEmailLogByID(9999)
	if err != nil {
		t.Errorf("GetEmailLogByID failed: %v", err)
	}
	if exists {
		t.Error("Expected log to not exist")
	}
}

func TestGetEmailLogsByUserID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEmailLogRepository(db)

	// 创建多个测试日志
	for i := 0; i < 5; i++ {
		log := &model.EmailLog{
			UserID:    1,
			EmailType: "login",
			Recipient: "test@example.com",
			Subject:   "Test Email",
			Status:    model.EmailStatusPending,
		}
		repo.CreateEmailLog(log)
	}

	// 分页查询
	logs, total, err := repo.GetEmailLogsByUserID(1, 1, 3)
	if err != nil {
		t.Errorf("GetEmailLogsByUserID failed: %v", err)
	}
	if total != 5 {
		t.Errorf("Expected total 5, got %d", total)
	}
	if len(logs) != 3 {
		t.Errorf("Expected 3 logs in first page, got %d", len(logs))
	}

	// 查询第二页
	logs, total, err = repo.GetEmailLogsByUserID(1, 2, 3)
	if err != nil {
		t.Errorf("GetEmailLogsByUserID failed: %v", err)
	}
	if len(logs) != 2 {
		t.Errorf("Expected 2 logs in second page, got %d", len(logs))
	}
}

func TestGetFailedEmailLogs(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEmailLogRepository(db)

	// 创建失败和成功的日志
	for i := 0; i < 3; i++ {
		repo.CreateEmailLog(&model.EmailLog{
			UserID:       1,
			EmailType:    "login",
			Recipient:    "test@example.com",
			Subject:      "Failed Email",
			Status:       model.EmailStatusFailed,
			ErrorMessage: "SMTP error",
		})
	}
	for i := 0; i < 2; i++ {
		repo.CreateEmailLog(&model.EmailLog{
			UserID:    1,
			EmailType: "login",
			Recipient: "test@example.com",
			Subject:   "Success Email",
			Status:    model.EmailStatusSuccess,
		})
	}

	// 获取失败的日志
	logs, err := repo.GetFailedEmailLogs(10)
	if err != nil {
		t.Errorf("GetFailedEmailLogs failed: %v", err)
	}
	if len(logs) != 3 {
		t.Errorf("Expected 3 failed logs, got %d", len(logs))
	}
	for _, log := range logs {
		if log.Status != model.EmailStatusFailed {
			t.Errorf("Expected status %d, got %d", model.EmailStatusFailed, log.Status)
		}
	}
}
