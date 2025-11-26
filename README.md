# Worker Server - 异步任务处理系统

基于 Asynq + Redis 的 Go 异步任务处理服务，实现邮件发送等后台任务的异步处理。

## 🚀 快速开始

### 前置要求
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 14+ (通过 Docker 提供)
- Redis 8.0+ (通过 Docker 提供)

### 1. 启动依赖服务

```bash
# 启动 PostgreSQL 和 Redis
docker-compose up -d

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

### 3. 编译项目

```bash
# 编译 Worker Server
go build -o bin/worker cmd/worker/main.go

# 编译测试客户端
go build -o bin/test-client cmd/test/main.go
```

### 4. 启动 Worker Server

```bash
./bin/worker
```

### 5. 投递测试任务

```bash
./bin/test-client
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

## 📚 文档

- [开发需求文档](docs/开发需求文档.md)
- [任务规划文档](docs/task规划文档.md)
- [阶段二完成报告](docs/阶段二完成报告.md)
- [阶段三完成报告](docs/阶段三完成报告.md)

---

## 📄 许可证

MIT License
