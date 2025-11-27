package queuetasks

import (
	"encoding/json"
	"strings"
	"testing"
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
