package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cici0602/worker-server/internal/model"
	"github.com/cici0602/worker-server/internal/queue/queuetasks"
	"github.com/cici0602/worker-server/internal/repository"
	"github.com/cici0602/worker-server/pkg/email"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// EmailHandler 邮件处理器
type EmailHandler struct {
	repos       repository.Repositories
	emailClient *email.Client
	redisClient *redis.Client
	logger      *zap.Logger
}

// NewEmailHandler 创建邮件处理器
func NewEmailHandler(
	repos repository.Repositories,
	emailClient *email.Client,
	redisClient *redis.Client,
	logger *zap.Logger,
) *EmailHandler {
	return &EmailHandler{
		repos:       repos,
		emailClient: emailClient,
		redisClient: redisClient,
		logger:      logger,
	}
}

// HandleSendLoginEmail 处理登录邮件发送任务
func (h *EmailHandler) HandleSendLoginEmail(ctx context.Context, task *asynq.Task) error {
	// 1. 解析任务载荷
	var payload queuetasks.SendLoginEmailPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		h.logger.Error("failed to unmarshal payload", zap.Error(err))
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	h.logger.Info("processing login email task",
		zap.Uint("user_id", payload.UserID),
		zap.String("email", payload.Email),
		zap.String("login_time", payload.LoginTime))

	// 2. 幂等性检查
	idempotencyKey := fmt.Sprintf("login_email:sent:%d:%s", payload.UserID, payload.LoginTime)
	exists, err := h.redisClient.Exists(ctx, idempotencyKey).Result()
	if err != nil {
		h.logger.Warn("failed to check idempotency",
			zap.String("key", idempotencyKey),
			zap.Error(err))
	} else if exists > 0 {
		h.logger.Info("email already sent (idempotency check)",
			zap.String("key", idempotencyKey))
		return nil // 已发送，直接返回成功
	}

	// 3. 创建邮件日志记录（状态：Pending）
	subject := "登录通知 - 桌宠"
	emailLog := &model.EmailLog{
		UserID:     payload.UserID,
		EmailType:  "login",
		Recipient:  payload.Email,
		Subject:    subject,
		Status:     model.EmailStatusPending,
		IPAddress:  payload.IPAddress,
		DeviceType: payload.DeviceType,
	}

	if err := h.repos.GetEmailLogRepository().CreateEmailLog(emailLog); err != nil {
		h.logger.Error("failed to create email log", zap.Error(err))
		return fmt.Errorf("failed to create email log: %w", err)
	}

	// 4. 构建 HTML 邮件内容
	htmlContent := h.buildLoginEmailHTML(payload)
	emailLog.Content = htmlContent

	// 5. 发送邮件
	if err := h.emailClient.SendHTML(payload.Email, subject, htmlContent); err != nil {
		// 更新邮件日志状态为失败
		h.repos.GetEmailLogRepository().UpdateEmailLogStatus(
			emailLog.ID,
			model.EmailStatusFailed,
			err.Error(),
			nil,
		)
		h.logger.Error("failed to send email",
			zap.Uint("email_log_id", emailLog.ID),
			zap.Error(err))
		return fmt.Errorf("failed to send email: %w", err)
	}

	// 6. 更新邮件日志状态为成功
	now := time.Now()
	if err := h.repos.GetEmailLogRepository().UpdateEmailLogStatus(
		emailLog.ID,
		model.EmailStatusSuccess,
		"",
		&now,
	); err != nil {
		h.logger.Error("failed to update email log status", zap.Error(err))
	}

	// 7. 标记已发送（24小时过期）
	if err := h.redisClient.Set(ctx, idempotencyKey, "1", 24*time.Hour).Err(); err != nil {
		h.logger.Warn("failed to set idempotency key",
			zap.String("key", idempotencyKey),
			zap.Error(err))
	}

	h.logger.Info("login email sent successfully",
		zap.Uint("user_id", payload.UserID),
		zap.String("email", payload.Email))

	return nil
}

// buildLoginEmailHTML 构建登录邮件 HTML 内容
func (h *EmailHandler) buildLoginEmailHTML(payload queuetasks.SendLoginEmailPayload) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>登录通知</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            margin: 0;
            padding: 0;
            background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%);
        }
        .container {
            max-width: 600px;
            margin: 40px auto;
            background: #ffffff;
            border-radius: 10px;
            box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
            overflow: hidden;
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%);
            color: #ffffff;
            padding: 30px;
            text-align: center;
        }
        .header h1 {
            margin: 0;
            font-size: 24px;
        }
        .content {
            padding: 30px;
        }
        .info-box {
            background: #f8f9fa;
            border-left: 4px solid #667eea;
            padding: 15px;
            margin: 20px 0;
        }
        .info-item {
            margin: 10px 0;
        }
        .info-label {
            font-weight: bold;
            color: #667eea;
        }
        .warning {
            background: #fff3cd;
            border-left: 4px solid #ffc107;
            padding: 15px;
            margin: 20px 0;
        }
        .footer {
            background: #f8f9fa;
            padding: 20px;
            text-align: center;
            font-size: 12px;
            color: #6c757d;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔔 登录通知</h1>
        </div>
        <div class="content">
            <p>您好，</p>
            <p>您的账户在以下时间和地点登录：</p>
            
            <div class="info-box">
                <div class="info-item">
                    <span class="info-label">登录时间：</span>
                    <span>%s</span>
                </div>
                <div class="info-item">
                    <span class="info-label">IP 地址：</span>
                    <span>%s</span>
                </div>
                <div class="info-item">
                    <span class="info-label">设备类型：</span>
                    <span>%s</span>
                </div>
                <div class="info-item">
                    <span class="info-label">登录地点：</span>
                    <span>%s</span>
                </div>
            </div>
            
            <div class="warning">
                <strong>⚠️ 安全提示</strong><br>
                如果这不是您本人的操作，请立即修改密码并联系客服。
            </div>
        </div>
        <div class="footer">
            <p>此邮件由系统自动发送，请勿直接回复。</p>
            <p>© 2025 桌宠 - Worker Server</p>
        </div>
    </div>
</body>
</html>
`,
		payload.LoginTime,
		payload.IPAddress,
		payload.DeviceType,
		payload.Location,
	)
}
