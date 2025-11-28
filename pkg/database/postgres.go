package database

import (
	"fmt"
	"time"

	"github.com/cici0602/worker-server/internal/config"
	"github.com/cici0602/worker-server/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// PostgresDB PostgreSQL 数据库连接封装
type PostgresDB struct {
	DB *gorm.DB
}

// NewPostgresDB 创建新的 PostgreSQL 连接
func NewPostgresDB(cfg *config.DatabaseConfig) (*PostgresDB, error) {
	// 配置 GORM 日志
	gormConfig := &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Info),
	}

	// 连接数据库
	db, err := gorm.Open(postgres.Open(cfg.DSN()), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	// 获取底层 SQL DB
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	// 配置连接池
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.GetConnMaxLifetime())

	// 测试连接
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	logger.Info("PostgreSQL connected successfully",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.String("database", cfg.DBName),
	)

	return &PostgresDB{DB: db}, nil
}

// Close 关闭数据库连接
func (p *PostgresDB) Close() error {
	sqlDB, err := p.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Ping 检查数据库连接
func (p *PostgresDB) Ping() error {
	sqlDB, err := p.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

// HealthCheck 健康检查，带重试机制
func (p *PostgresDB) HealthCheck(retries int, interval time.Duration) error {
	var lastErr error
	for i := 0; i < retries; i++ {
		if err := p.Ping(); err != nil {
			lastErr = err
			logger.Warn("PostgreSQL health check failed, retrying...",
				zap.Int("attempt", i+1),
				zap.Error(err),
			)
			time.Sleep(interval)
			continue
		}
		return nil
	}
	return fmt.Errorf("postgres health check failed after %d retries: %w", retries, lastErr)
}

// GetDB 获取 GORM DB 实例
func (p *PostgresDB) GetDB() *gorm.DB {
	return p.DB
}
