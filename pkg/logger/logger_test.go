package logger

import (
	"testing"
)

func TestInit(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
	}{
		{
			name:   "console output with debug level",
			config: &Config{Level: "debug", Output: "console"},
		},
		{
			name:   "json output with info level",
			config: &Config{Level: "info", Output: "json"},
		},
		{
			name:   "console output with warn level",
			config: &Config{Level: "warn", Output: "console"},
		},
		{
			name:   "json output with error level",
			config: &Config{Level: "error", Output: "json"},
		},
		{
			name:   "default level for unknown",
			config: &Config{Level: "unknown", Output: "console"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Init(tt.config)
			if err != nil {
				t.Errorf("Init() error = %v", err)
				return
			}

			if Log == nil {
				t.Error("Log should not be nil after Init()")
			}
			if Sugar == nil {
				t.Error("Sugar should not be nil after Init()")
			}
		})
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"debug", "debug"},
		{"DEBUG", "debug"},
		{"info", "info"},
		{"INFO", "info"},
		{"warn", "warn"},
		{"WARN", "warn"},
		{"error", "error"},
		{"ERROR", "error"},
		{"unknown", "info"},
	}

	for _, tt := range tests {
		level := parseLevel(tt.input)
		if level.String() != tt.expected {
			t.Errorf("parseLevel(%s) = %s, expected %s", tt.input, level.String(), tt.expected)
		}
	}
}

func TestLogFunctions(t *testing.T) {
	if err := Init(&Config{Level: "debug", Output: "console"}); err != nil {
		t.Fatalf("Failed to init logger: %v", err)
	}

	t.Run("Debug", func(t *testing.T) {
		Debug("test debug message")
	})

	t.Run("Info", func(t *testing.T) {
		Info("test info message")
	})

	t.Run("Warn", func(t *testing.T) {
		Warn("test warn message")
	})

	t.Run("Error", func(t *testing.T) {
		Error("test error message")
	})

	t.Run("With", func(t *testing.T) {
		logger := With()
		if logger == nil {
			t.Error("With() should return a non-nil logger")
		}
	})

	t.Run("Named", func(t *testing.T) {
		logger := Named("test")
		if logger == nil {
			t.Error("Named() should return a non-nil logger")
		}
	})

	t.Run("Sync", func(t *testing.T) {
		Sync()
	})
}
