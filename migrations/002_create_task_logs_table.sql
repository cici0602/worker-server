-- 创建任务日志表
CREATE TABLE IF NOT EXISTS task_logs (
    id BIGSERIAL PRIMARY KEY,
    task_id VARCHAR(255) NOT NULL UNIQUE,
    task_type VARCHAR(100) NOT NULL,
    payload JSONB,
    status SMALLINT NOT NULL DEFAULT 0,
    error_message TEXT,
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retry INTEGER NOT NULL DEFAULT 3,
    queue_name VARCHAR(50) NOT NULL DEFAULT 'default',
    duration_ms BIGINT,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE UNIQUE INDEX idx_task_logs_task_id ON task_logs(task_id);
CREATE INDEX idx_task_logs_task_type ON task_logs(task_type);
CREATE INDEX idx_task_logs_status ON task_logs(status);
CREATE INDEX idx_task_logs_created_at ON task_logs(created_at);
CREATE INDEX idx_task_logs_queue_name ON task_logs(queue_name);
CREATE INDEX idx_task_logs_payload ON task_logs USING GIN (payload);

-- 创建更新时间触发器
CREATE OR REPLACE FUNCTION update_task_logs_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_task_logs_updated_at
    BEFORE UPDATE ON task_logs
    FOR EACH ROW
    EXECUTE FUNCTION update_task_logs_updated_at();
