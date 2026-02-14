package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"inventory-management-system/internal/config"
)

func TestHealthCheckHandler(t *testing.T) {
	// Create a test configuration
	cfg := &config.Config{
		Server: config.ServerConfig{
			Port:         "8080",
			Host:         "localhost",
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		Log: config.LogConfig{
			Level:  "info",
			Format: "json",
		},
	}

	// Create server without database/Redis initialization for testing
	router := setupTestRouter()

	// Test health check endpoint
	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Health check returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Check response contains expected fields
	body := rr.Body.String()
	if body == "" {
		t.Error("Health check returned empty body")
	}

	// Should contain status and service name
	if !contains(body, "healthy") {
		t.Error("Health check response should contain 'healthy' status")
	}
	if !contains(body, "inventory-management-system") {
		t.Error("Health check response should contain service name")
	}
}

func TestCORSMiddleware(t *testing.T) {
	router := setupTestRouter()

	// Test OPTIONS request
	req, err := http.NewRequest("OPTIONS", "/health", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	// Should return 204 for OPTIONS
	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("OPTIONS request returned wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	// Check CORS headers
	if header := rr.Header().Get("Access-Control-Allow-Origin"); header != "*" {
		t.Errorf("Expected Access-Control-Allow-Origin: *, got %s", header)
	}
}

// setupTestRouter creates a router for testing without external dependencies
func setupTestRouter() http.Handler {
	// Use gin test mode
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())
	
	// Add only the health check endpoint for testing
	router.GET("/health", healthCheckHandler)
	
	return router
}

// contains checks if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || 
		s[len(s)-len(substr):] == substr || 
		containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}