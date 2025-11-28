#!/bin/bash

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${GREEN}Starting Idempotency Test...${NC}"

# 1. 确保 Worker 正常运行
echo "Restarting worker with NORMAL config..."
pkill worker-server || true
sleep 2
./bin/worker-server -config configs/config.yaml > logs/worker.log 2>&1 &
sleep 2

# 2. 定义固定参数
USER_ID=8888
LOGIN_TIME="2025-01-01 10:00:00"

# 3. 发送第一个任务
echo "Sending Task 1..."
./bin/test-client -user_id $USER_ID -login_time "$LOGIN_TIME"
sleep 2

# 4. 发送第二个任务 (完全相同)
echo "Sending Task 2 (Duplicate)..."
./bin/test-client -user_id $USER_ID -login_time "$LOGIN_TIME"
sleep 2

# 5. 检查日志
echo "Checking logs for idempotency message..."
if grep -q "email already sent (idempotency check)" logs/worker.log; then
    echo -e "${GREEN}✅ Success: Idempotency check passed.${NC}"
else
    echo -e "${RED}❌ Failure: Idempotency check failed.${NC}"
    tail -n 20 logs/worker.log
fi

echo -e "${GREEN}Idempotency Test Completed.${NC}"
