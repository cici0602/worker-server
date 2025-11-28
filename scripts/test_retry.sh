#!/bin/bash

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${GREEN}Starting Retry Mechanism Test...${NC}"

# 1. 停止现有 Worker
echo "Stopping existing worker..."
pkill worker-server || true
sleep 2

# 2. 启动 Worker (使用错误 SMTP 配置)
echo "Starting worker with BAD SMTP config..."
./bin/worker-server -config configs/config_bad_smtp.yaml > logs/worker_retry.log 2>&1 &
WORKER_PID=$!
echo "Worker started with PID $WORKER_PID"
sleep 2

# 3. 发送测试任务
echo "Enqueuing task..."
./bin/test-client -user_id 9999 -email "retry@test.com"

# 4. 监控日志 (等待几秒看是否报错)
echo "Monitoring logs for failure..."
sleep 5
if grep -q "connection refused" logs/worker_retry.log || grep -q "retry" logs/worker_retry.log; then
    echo -e "${GREEN}✅ Success: Task failed and retry triggered as expected.${NC}"
    grep "connection refused" logs/worker_retry.log | head -n 1
else
    echo -e "${RED}❌ Failure: Did not find expected error in logs.${NC}"
    cat logs/worker_retry.log
fi

# 5. 清理
echo "Stopping worker..."
kill $WORKER_PID
wait $WORKER_PID 2>/dev/null

echo -e "${GREEN}Retry Test Completed.${NC}"
