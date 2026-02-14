package logger

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/sirupsen/logrus"
	"inventory-management-system/internal/config"
)

func TestInit(t *testing.T) {
	// Test JSON format
	cfg := &config.LogConfig{
		Level:  "info",
		Format: "json",
	}

	Init(cfg)
	logger := GetLogger()

	if logger.Level != logrus.InfoLevel {
		t.Errorf("Expected log level Info, got %v", logger.Level)
	}

	// Check if formatter is JSON
	if _, ok := logger.Formatter.(*logrus.JSONFormatter); !ok {
		t.Error("Expected JSON formatter")
	}

	// Test text format
	cfg.Format = "text"
	Init(cfg)
	logger = GetLogger()

	if _, ok := logger.Formatter.(*logrus.TextFormatter); !ok {
		t.Error("Expected text formatter")
	}
}

func TestLogLevels(t *testing.T) {
	// Capture log output
	var buf bytes.Buffer
	
	cfg := &config.LogConfig{
		Level:  "debug",
		Format: "json",
	}
	
	Init(cfg)
	logger := GetLogger()
	logger.SetOutput(&buf)

	// Test different log levels
	Info("test info message")
	Error("test error message")
	Debug("test debug message")

	output := buf.String()
	
	// Should contain all messages since level is debug
	if output == "" {
		t.Error("Expected log output, got empty string")
	}

	// Parse JSON logs to verify structure
	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		
		var logEntry map[string]interface{}
		if err := json.Unmarshal(line, &logEntry); err != nil {
			t.Errorf("Failed to parse JSON log: %v", err)
		}

		// Check required fields
		if _, ok := logEntry["time"]; !ok {
			t.Error("Log entry missing 'time' field")
		}
		if _, ok := logEntry["level"]; !ok {
			t.Error("Log entry missing 'level' field")
		}
		if _, ok := logEntry["msg"]; !ok {
			t.Error("Log entry missing 'msg' field")
		}
	}
}

func TestWithFields(t *testing.T) {
	var buf bytes.Buffer
	
	cfg := &config.LogConfig{
		Level:  "info",
		Format: "json",
	}
	
	Init(cfg)
	logger := GetLogger()
	logger.SetOutput(&buf)

	// Test logging with fields
	WithFields(logrus.Fields{
		"user_id": "123",
		"action":  "login",
	}).Info("User logged in")

	output := buf.String()
	if output == "" {
		t.Error("Expected log output with fields")
	}

	// Parse and verify fields are present
	var logEntry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Errorf("Failed to parse JSON log: %v", err)
	}

	if logEntry["user_id"] != "123" {
		t.Error("Expected user_id field in log entry")
	}
	if logEntry["action"] != "login" {
		t.Error("Expected action field in log entry")
	}
}