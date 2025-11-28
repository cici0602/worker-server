# Worker Server - 异步任务处理系统

基于 Asynq + Redis 的 Go 异步任务处理服务，实现邮件发送等后台任务的异步处理。

## 📚 架构说明

详细架构设计请参考 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)。

- **分层架构**: 采用标准的 Go 项目布局，分离 `cmd` (入口), `internal` (业务), `pkg` (基础组件)。
- **Worker/Client 分离**: 生产者与消费者解耦，通过 Redis 队列通信。
- **技术栈**: Go, Redis 8.0, PostgreSQL + GORM, Docker。

## 🚀 快速开始

### 前置要求
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 14+ (通过 Docker 提供)
- Redis 8.0+ (通过 Docker 提供)

### 1. 启动依赖服务

```bash
# 启动 PostgreSQL 和 Redis
make docker-up

# 查看服务状态
docker-compose ps
```

### 2. 运行数据库迁移

```bash
# 创建邮件日志表
docker exec -i worker-postgres psql -U postgres -d worker_db < migrations/001_create_email_logs_table.sql

# 创建任务日志表
docker exec -i worker-postgres psql -U postgres -d worker_db < migrations/002_create_task_logs_table.sql
```

### 3. 编译并启动项目

```bash
# 编译项目（包括 worker 和 test-client）
make build

# 启动 Worker Server
make run

# 或者直接运行
./bin/worker-server -config configs/config.yaml
```

### 4. 投递测试任务

```bash
# 使用 Makefile（推荐）
make test-task

# 或直接运行测试客户端
./bin/test-client -config configs/config.yaml
```

### 5. 健康检查

```bash
# 综合健康检查
curl http://localhost:8081/health

# 存活检查
curl http://localhost:8081/liveness

# 就绪检查
curl http://localhost:8081/readiness
```

### 6. 运行测试

```bash
# 运行单元测试
make test

# 运行带覆盖率报告的测试
make test-cover
```

---

## 🔧 Makefile 命令

```bash
make help          # 显示帮助信息
make build         # 编译项目
make run           # 运行 Worker 服务
make test-task     # 投递测试任务
make test          # 运行所有测试
make clean         # 清理编译产物
make docker-up     # 启动 Docker 服务
make docker-down   # 停止 Docker 服务
```

---

## 📁 项目结构

```
worker-server/
├── cmd/
│   ├── worker/          # Worker Server 主程序
│   └── test/            # 测试客户端
├── configs/
│   └── config.yaml      # 配置文件
├── internal/
│   ├── config/          # 配置加载
│   ├── model/           # 数据模型
│   ├── repository/      # 数据访问层
│   └── queue/           # 队列相关
│       ├── handlers/    # 任务处理器
│       ├── middleware/  # 中间件
│       └── queuetasks/  # 任务定义
├── migrations/          # 数据库迁移脚本
├── pkg/
│   ├── database/        # 数据库连接
│   ├── email/           # 邮件客户端
│   ├── logger/          # 日志系统
│   └── redis/           # Redis 连接
└── docs/                # 文档
```

---

## ✨ 主要特性

- ✅ 基于 Asynq 的异步任务处理
- ✅ 支持任务优先级队列（critical/default/low）
- ✅ 自动重试机制（指数退避策略）
- ✅ 任务执行日志持久化
- ✅ 邮件发送记录追踪
- ✅ 幂等性控制（基于 Redis）
- ✅ 健康检查端点（/health, /liveness, /readiness）
- ✅ 优雅关闭机制
- ✅ 结构化日志（Zap）
- ✅ 完善的错误处理

---

## 🏗️ 技术栈

- **编程语言**: Go 1.21+
- **异步任务框架**: [Asynq](https://github.com/hibiken/asynq)
- **数据库**: PostgreSQL 14+ (GORM)
- **缓存**: Redis 8.0
- **日志**: Zap
- **邮件**: gomail
- **配置**: Viper

---
