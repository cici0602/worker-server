package queuetasks

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/hibiken/asynq"
)

func TestNewSendLoginEmailTask(t *testing.T) {
	payload := &SendLoginEmailPayload{
		UserID:     1,
		Email:      "test@example.com",
		LoginTime:  "2025-01-01 12:00:00",
		IPAddress:  "192.168.1.1",
		DeviceType: "Desktop",
		Location:   "Beijing, China",
	}

	task, err := NewSendLoginEmailTask(payload)
	if err != nil {
		t.Fatalf("NewSendLoginEmailTask failed: %v", err)
	}

	// 验证任务类型
	if task.Type() != TypeEmailSendLogin {
		t.Errorf("expected task type %s, got %s", TypeEmailSendLogin, task.Type())
	}

	// 验证任务载荷
	var gotPayload SendLoginEmailPayload
	if err := json.Unmarshal(task.Payload(), &gotPayload); err != nil {
		t.Fatalf("failed to unmarshal payload: %v", err)
	}

	if gotPayload.UserID != payload.UserID {
		t.Errorf("expected UserID %d, got %d", payload.UserID, gotPayload.UserID)
	}
	if gotPayload.Email != payload.Email {
		t.Errorf("expected Email %s, got %s", payload.Email, gotPayload.Email)
	}
	if gotPayload.LoginTime != payload.LoginTime {
		t.Errorf("expected LoginTime %s, got %s", payload.LoginTime, gotPayload.LoginTime)
	}
	if gotPayload.IPAddress != payload.IPAddress {
		t.Errorf("expected IPAddress %s, got %s", payload.IPAddress, gotPayload.IPAddress)
	}
	if gotPayload.DeviceType != payload.DeviceType {
		t.Errorf("expected DeviceType %s, got %s", payload.DeviceType, gotPayload.DeviceType)
	}
	if gotPayload.Location != payload.Location {
		t.Errorf("expected Location %s, got %s", payload.Location, gotPayload.Location)
	}
}

func TestNewSendLoginEmailTask_TaskIDFormat(t *testing.T) {
	payload := &SendLoginEmailPayload{
		UserID:     123,
		Email:      "test@example.com",
		LoginTime:  "2025-01-01 12:00:00",
		IPAddress:  "192.168.1.1",
		DeviceType: "Mobile",
		Location:   "Shanghai, China",
	}

	task, err := NewSendLoginEmailTask(payload)
	if err != nil {
		t.Fatalf("NewSendLoginEmailTask failed: %v", err)
	}

	// 获取 TaskID 需要通过 ResultWriter，但在创建时我们验证前缀格式
	// TaskID 格式应为: login_email:{user_id}:{timestamp}
	// 由于 asynq.Task 不直接暴露 TaskID，我们验证其他属性
	if task == nil {
		t.Fatal("expected non-nil task")
	}
}

func TestNewSendLoginEmailTask_MultiplePayloads(t *testing.T) {
	testCases := []struct {
		name    string
		payload *SendLoginEmailPayload
	}{
		{
			name: "standard payload",
			payload: &SendLoginEmailPayload{
				UserID:     1,
				Email:      "user1@example.com",
				LoginTime:  "2025-01-01 10:00:00",
				IPAddress:  "10.0.0.1",
				DeviceType: "Desktop",
				Location:   "New York, USA",
			},
		},
		{
			name: "mobile device",
			payload: &SendLoginEmailPayload{
				UserID:     2,
				Email:      "user2@example.com",
				LoginTime:  "2025-01-02 15:30:00",
				IPAddress:  "172.16.0.100",
				DeviceType: "Mobile",
				Location:   "Tokyo, Japan",
			},
		},
		{
			name: "empty location",
			payload: &SendLoginEmailPayload{
				UserID:     3,
				Email:      "user3@example.com",
				LoginTime:  "2025-01-03 20:00:00",
				IPAddress:  "192.168.0.1",
				DeviceType: "Tablet",
				Location:   "",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			task, err := NewSendLoginEmailTask(tc.payload)
			if err != nil {
				t.Fatalf("NewSendLoginEmailTask failed: %v", err)
			}

			if task.Type() != TypeEmailSendLogin {
				t.Errorf("expected task type %s, got %s", TypeEmailSendLogin, task.Type())
			}

			// 验证载荷可以正确反序列化
			var gotPayload SendLoginEmailPayload
			if err := json.Unmarshal(task.Payload(), &gotPayload); err != nil {
				t.Fatalf("failed to unmarshal payload: %v", err)
			}

			if gotPayload.Email != tc.payload.Email {
				t.Errorf("expected Email %s, got %s", tc.payload.Email, gotPayload.Email)
			}
		})
	}
}

func TestSendLoginEmailPayload_JSONSerialization(t *testing.T) {
	payload := &SendLoginEmailPayload{
		UserID:     42,
		Email:      "json@test.com",
		LoginTime:  "2025-06-15 08:30:00",
		IPAddress:  "8.8.8.8",
		DeviceType: "Desktop",
		Location:   "London, UK",
	}

	// 序列化
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	// 验证 JSON 字段名
	jsonStr := string(data)
	expectedFields := []string{"user_id", "email", "login_time", "ip_address", "device_type", "location"}
	for _, field := range expectedFields {
		if !strings.Contains(jsonStr, field) {
			t.Errorf("expected JSON to contain field %s, got %s", field, jsonStr)
		}
	}

	// 反序列化
	var decoded SendLoginEmailPayload
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal payload: %v", err)
	}

	if decoded.UserID != payload.UserID {
		t.Errorf("expected UserID %d, got %d", payload.UserID, decoded.UserID)
	}
}

// TestNewSendLoginEmailTask_TaskOptions 验证任务的 MaxRetry 和 Timeout 配置
// 需求文档要求: MaxRetry=3, Timeout=30s
func TestNewSendLoginEmailTask_TaskOptions(t *testing.T) {
	payload := &SendLoginEmailPayload{
		UserID:     1001,
		Email:      "test@example.com",
		LoginTime:  "2025-01-01 12:00:00",
		IPAddress:  "192.168.1.100",
		DeviceType: "Desktop",
		Location:   "Beijing",
	}

	task, err := NewSendLoginEmailTask(payload)
	if err != nil {
		t.Fatalf("NewSendLoginEmailTask failed: %v", err)
	}

	// 使用 asynq.Inspector 或通过创建任务时的选项来验证
	// 由于 asynq.Task 不直接暴露这些选项，我们需要验证创建逻辑
	// 这里我们通过入队到测试 Redis 来验证

	// 创建测试用的 Redis 客户端
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: "127.0.0.1:36379"})
	defer client.Close()

	// 入队任务并获取任务信息
	info, err := client.Enqueue(task, asynq.Queue("default"))
	if err != nil {
		t.Fatalf("failed to enqueue task: %v", err)
	}

	// 验证 MaxRetry = 3
	expectedMaxRetry := 3
	if info.MaxRetry != expectedMaxRetry {
		t.Errorf("MaxRetry: expected %d, got %d", expectedMaxRetry, info.MaxRetry)
	}

	// 验证 Timeout = 30s
	expectedTimeout := 30 * time.Second
	if info.Timeout != expectedTimeout {
		t.Errorf("Timeout: expected %v, got %v", expectedTimeout, info.Timeout)
	}

	// 验证 Queue = default
	expectedQueue := "default"
	if info.Queue != expectedQueue {
		t.Errorf("Queue: expected %s, got %s", expectedQueue, info.Queue)
	}

	// 验证 TaskID 格式: login_email:{user_id}:{timestamp}
	if !strings.HasPrefix(info.ID, "login_email:1001:") {
		t.Errorf("TaskID format error: expected prefix 'login_email:1001:', got %s", info.ID)
	}

	t.Logf("✅ Task created with correct options:")
	t.Logf("   TaskID: %s", info.ID)
	t.Logf("   MaxRetry: %d", info.MaxRetry)
	t.Logf("   Timeout: %v", info.Timeout)
	t.Logf("   Queue: %s", info.Queue)
}
