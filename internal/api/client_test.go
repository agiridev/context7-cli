package api

import (
	"net/http"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	apiKey := "ctx7sk_test123"
	client := NewClient(apiKey)

	if client == nil {
		t.Fatal("NewClient() returned nil")
	}

	if client.APIKey != apiKey {
		t.Errorf("NewClient() APIKey = %s, want %s", client.APIKey, apiKey)
	}

	if client.BaseURL != "https://context7.com" {
		t.Errorf("NewClient() BaseURL = %s, want https://context7.com", client.BaseURL)
	}

	if client.HTTPClient == nil {
		t.Error("NewClient() HTTPClient is nil")
	}
}

func TestNewClientTimeout(t *testing.T) {
	client := NewClient("test")

	if client.HTTPClient.Timeout != 30*time.Second {
		t.Errorf("HTTPClient.Timeout = %v, want 30s", client.HTTPClient.Timeout)
	}
}

func TestSetAPIKey(t *testing.T) {
	client := NewClient("original")
	client.SetAPIKey("updated")

	if client.APIKey != "updated" {
		t.Errorf("SetAPIKey() APIKey = %s, want updated", client.APIKey)
	}
}

func TestBuildRequest(t *testing.T) {
	client := NewClient("ctx7sk_test123")

	req, err := client.buildRequest("GET", "/api/v2/test", nil)
	if err != nil {
		t.Fatalf("buildRequest() error = %v", err)
	}

	// Check URL
	expectedURL := "https://context7.com/api/v2/test"
	if req.URL.String() != expectedURL {
		t.Errorf("buildRequest() URL = %s, want %s", req.URL.String(), expectedURL)
	}

	// Check Authorization header
	authHeader := req.Header.Get("Authorization")
	expectedAuth := "Bearer ctx7sk_test123"
	if authHeader != expectedAuth {
		t.Errorf("buildRequest() Authorization = %s, want %s", authHeader, expectedAuth)
	}

	// Check method
	if req.Method != "GET" {
		t.Errorf("buildRequest() Method = %s, want GET", req.Method)
	}
}

func TestBuildRequestWithParams(t *testing.T) {
	client := NewClient("test")

	params := map[string]string{
		"libraryName": "react",
		"query":       "hooks",
	}

	req, err := client.buildRequest("GET", "/api/v2/libs/search", params)
	if err != nil {
		t.Fatalf("buildRequest() error = %v", err)
	}

	// Check query params are included
	query := req.URL.Query()
	if query.Get("libraryName") != "react" {
		t.Errorf("Query param libraryName = %s, want react", query.Get("libraryName"))
	}
	if query.Get("query") != "hooks" {
		t.Errorf("Query param query = %s, want hooks", query.Get("query"))
	}
}

func TestParseAPIError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantErr    string
	}{
		{
			name:       "401 Unauthorized",
			statusCode: http.StatusUnauthorized,
			body:       `{"error":"unauthorized","message":"Invalid API key"}`,
			wantErr:    "Invalid API key",
		},
		{
			name:       "404 Not Found",
			statusCode: http.StatusNotFound,
			body:       `{"error":"not_found","message":"Library not found"}`,
			wantErr:    "Library not found",
		},
		{
			name:       "429 Rate Limited",
			statusCode: http.StatusTooManyRequests,
			body:       `{"error":"rate_limited","message":"Too many requests"}`,
			wantErr:    "Rate limit exceeded",
		},
		{
			name:       "500 Server Error",
			statusCode: http.StatusInternalServerError,
			body:       `{"error":"server_error","message":"Internal error"}`,
			wantErr:    "Server error",
		},
		{
			name:       "400 Bad Request",
			statusCode: http.StatusBadRequest,
			body:       `{"error":"bad_request","message":"Invalid parameters"}`,
			wantErr:    "invalid request parameters",
		},
		{
			name:       "403 Forbidden",
			statusCode: http.StatusForbidden,
			body:       `{"error":"forbidden","message":"Access denied"}`,
			wantErr:    "access denied to this library",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := parseAPIError(tt.statusCode, []byte(tt.body))
			if err == nil {
				t.Fatal("parseAPIError() should return error")
			}
			// Error message should contain expected text
			if !containsString(err.Error(), tt.wantErr) {
				t.Errorf("parseAPIError() error = %v, want to contain %s", err, tt.wantErr)
			}
		})
	}
}

// Helper function
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
