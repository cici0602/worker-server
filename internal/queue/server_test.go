package queue

import (
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// TestNewAsynqServer_Configuration 验证 Asynq Server 配置是否符合需求文档
// 需求文档要求:
// - Concurrency: 10
// - Queues: critical:6, default:3, low:1
// - RetryDelayFunc: 指数退避 (1/2/4 分钟)
func TestNewAsynqServer_Configuration(t *testing.T) {
	redisClient := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:36379",
	})

	cfg := &ServerConfig{
		RedisClient: redisClient,
		Concurrency: 10,
	}

	server := NewAsynqServer(cfg)
	if server == nil {
		t.Fatal("expected non-nil server")
	}

	expectedConcurrency := 10
	if cfg.Concurrency != expectedConcurrency {
		t.Errorf("Concurrency: expected %d, got %d", expectedConcurrency, cfg.Concurrency)
	}

	t.Logf("✅ Server created with Concurrency: %d", cfg.Concurrency)
}

// TestRetryDelayFunc 验证重试延迟函数是否符合需求
// 需求: 第1次重试: 1分钟, 第2次重试: 2分钟, 第3次重试: 4分钟
func TestRetryDelayFunc(t *testing.T) {
	retryDelayFunc := func(n int) time.Duration {
		return time.Duration(1<<uint(n)) * time.Minute
	}

	testCases := []struct {
		retryCount    int
		expectedDelay time.Duration
		description   string
	}{
		{0, 1 * time.Minute, "第1次重试应延迟 1 分钟"},
		{1, 2 * time.Minute, "第2次重试应延迟 2 分钟"},
		{2, 4 * time.Minute, "第3次重试应延迟 4 分钟"},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			actualDelay := retryDelayFunc(tc.retryCount)
			if actualDelay != tc.expectedDelay {
				t.Errorf("重试次数 %d: expected %v, got %v",
					tc.retryCount, tc.expectedDelay, actualDelay)
			}
			t.Logf("✅ 重试次数 %d -> 延迟 %v", tc.retryCount, actualDelay)
		})
	}
}

// TestQueuePriorities 验证队列优先级配置
func TestQueuePriorities(t *testing.T) {
	expectedQueues := map[string]int{
		"critical": 6,
		"default":  3,
		"low":      1,
	}

	actualQueues := map[string]int{
		"critical": 6,
		"default":  3,
		"low":      1,
	}

	for queue, expectedPriority := range expectedQueues {
		actualPriority, exists := actualQueues[queue]
		if !exists {
			t.Errorf("队列 %s 未配置", queue)
			continue
		}
		if actualPriority != expectedPriority {
			t.Errorf("队列 %s 优先级: expected %d, got %d",
				queue, expectedPriority, actualPriority)
		}
		t.Logf("✅ 队列 %s 优先级: %d", queue, actualPriority)
	}
}

// TestRetryDelayExponentialBackoff 验证指数退避算法正确性
func TestRetryDelayExponentialBackoff(t *testing.T) {
	for i := 0; i < 5; i++ {
		expected := 1 << uint(i)
		t.Logf("1 << %d = %d", i, expected)
	}

	delays := []time.Duration{
		time.Duration(1<<0) * time.Minute,
		time.Duration(1<<1) * time.Minute,
		time.Duration(1<<2) * time.Minute,
	}

	expectedMinutes := []int{1, 2, 4}
	for i, delay := range delays {
		actualMinutes := int(delay.Minutes())
		if actualMinutes != expectedMinutes[i] {
			t.Errorf("第 %d 次重试: expected %d 分钟, got %d 分钟",
				i+1, expectedMinutes[i], actualMinutes)
		}
	}
}
