package email

import (
	"time"

	"github.com/cici0602/worker-server/internal/model"
	"gorm.io/gorm"
)

// EmailLogRepository 邮件日志数据访问接口
type EmailLogRepository interface {
	CreateEmailLog(log *model.EmailLog) error
	UpdateEmailLogStatus(id uint, status int, errorMsg string, sentAt *time.Time) error
	GetEmailLogByID(id uint) (*model.EmailLog, bool, error)
	GetEmailLogsByUserID(userID uint, page, pageSize int) ([]*model.EmailLog, int64, error)
	GetFailedEmailLogs(limit int) ([]*model.EmailLog, error)
}

// emailLogRepository 邮件日志数据访问实现
type emailLogRepository struct {
	db *gorm.DB
}

// NewEmailLogRepository 创建邮件日志 Repository
func NewEmailLogRepository(db *gorm.DB) EmailLogRepository {
	return &emailLogRepository{db: db}
}

// CreateEmailLog 创建邮件日志
func (r *emailLogRepository) CreateEmailLog(log *model.EmailLog) error {
	return r.db.Create(log).Error
}

// UpdateEmailLogStatus 更新邮件日志状态
func (r *emailLogRepository) UpdateEmailLogStatus(id uint, status int, errorMsg string, sentAt *time.Time) error {
	updates := map[string]interface{}{
		"status": status,
	}

	if errorMsg != "" {
		updates["error_message"] = errorMsg
	}

	if sentAt != nil {
		updates["sent_at"] = sentAt
	}

	return r.db.Model(&model.EmailLog{}).Where("id = ?", id).Updates(updates).Error
}

// GetEmailLogByID 根据 ID 获取邮件日志
func (r *emailLogRepository) GetEmailLogByID(id uint) (*model.EmailLog, bool, error) {
	var log model.EmailLog
	err := r.db.Where("id = ?", id).First(&log).Error

	if err == gorm.ErrRecordNotFound {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, err
	}

	return &log, true, nil
}

// GetEmailLogsByUserID 根据用户 ID 分页获取邮件日志
func (r *emailLogRepository) GetEmailLogsByUserID(userID uint, page, pageSize int) ([]*model.EmailLog, int64, error) {
	var logs []*model.EmailLog
	var total int64

	query := r.db.Model(&model.EmailLog{}).Where("user_id = ?", userID)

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

// GetFailedEmailLogs 获取失败的邮件日志
func (r *emailLogRepository) GetFailedEmailLogs(limit int) ([]*model.EmailLog, error) {
	var logs []*model.EmailLog
	err := r.db.Where("status = ?", model.EmailStatusFailed).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error

	return logs, err
}
