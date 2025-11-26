package handlers

import (
	"github.com/cici0602/worker-server/internal/queue/queuetasks"
	"github.com/cici0602/worker-server/internal/repository"
	"github.com/cici0602/worker-server/pkg/email"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// HandlerRegistry Handler 注册器接口
type HandlerRegistry interface {
	RegisterAll(mux *asynq.ServeMux)
}

// handlerRegistry Handler 注册器实现
type handlerRegistry struct {
	repos       repository.Repositories
	emailClient *email.Client
	redisClient *redis.Client
	logger      *zap.Logger
}

// NewHandlerRegistry 创建 Handler 注册器
func NewHandlerRegistry(
	repos repository.Repositories,
	emailClient *email.Client,
	redisClient *redis.Client,
	logger *zap.Logger,
) HandlerRegistry {
	return &handlerRegistry{
		repos:       repos,
		emailClient: emailClient,
		redisClient: redisClient,
		logger:      logger,
	}
}

// RegisterAll 注册所有 Handler
func (r *handlerRegistry) RegisterAll(mux *asynq.ServeMux) {
	// 创建邮件处理器
	emailHandler := NewEmailHandler(r.repos, r.emailClient, r.redisClient, r.logger)

	// 注册登录邮件任务处理器
	mux.HandleFunc(queuetasks.TypeEmailSendLogin, emailHandler.HandleSendLoginEmail)
	r.logger.Info("registered handler",
		zap.String("task_type", queuetasks.TypeEmailSendLogin))

	// 未来可以在这里注册更多的 Handler
	// mux.HandleFunc(queuetasks.TypeEmailSendRegister, emailHandler.HandleSendRegisterEmail)
	// mux.HandleFunc(queuetasks.TypeDataExport, dataHandler.HandleDataExport)
}
