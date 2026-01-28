package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetContext_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/api/v2/context" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		if r.Method != "GET" {
			t.Errorf("Unexpected method: %s", r.Method)
		}

		// Verify query params
		if r.URL.Query().Get("libraryId") != "/facebook/react" {
			t.Errorf("libraryId = %s, want /facebook/react", r.URL.Query().Get("libraryId"))
		}
		if r.URL.Query().Get("query") != "useEffect" {
			t.Errorf("query = %s, want useEffect", r.URL.Query().Get("query"))
		}
		// Must always include type=json
		if r.URL.Query().Get("type") != "json" {
			t.Errorf("type = %s, want json", r.URL.Query().Get("type"))
		}

		// Verify auth header
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test_key" {
			t.Errorf("Authorization = %s, want Bearer test_key", auth)
		}

		// Return mock response
		response := []ContextSnippet{
			{
				Title:   "Using the Effect Hook",
				Content: "The Effect Hook lets you perform side effects in function components.",
				Source:  "react.dev/reference/react/useEffect",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	snippets, err := client.GetContext("/facebook/react", "useEffect")
	if err != nil {
		t.Fatalf("GetContext() error = %v", err)
	}

	if len(snippets) != 1 {
		t.Fatalf("GetContext() returned %d snippets, want 1", len(snippets))
	}

	snippet := snippets[0]
	if snippet.Title != "Using the Effect Hook" {
		t.Errorf("Snippet.Title = %s, want 'Using the Effect Hook'", snippet.Title)
	}
	if snippet.Source != "react.dev/reference/react/useEffect" {
		t.Errorf("Snippet.Source = %s, want 'react.dev/reference/react/useEffect'", snippet.Source)
	}
}

func TestGetContext_WithVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify versioned library ID is passed correctly
		libraryId := r.URL.Query().Get("libraryId")
		if libraryId != "/facebook/react/v18.2.0" {
			t.Errorf("libraryId = %s, want /facebook/react/v18.2.0", libraryId)
		}

		response := []ContextSnippet{{Title: "Test", Content: "Test content", Source: "test"}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	_, err := client.GetContext("/facebook/react/v18.2.0", "useEffect")
	if err != nil {
		t.Fatalf("GetContext() with version error = %v", err)
	}
}

func TestGetContext_Accepted202(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"message":"Library is being processed"}`))
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	_, err := client.GetContext("/new/library", "query")
	if err == nil {
		t.Fatal("GetContext() should return error for 202")
	}

	if !containsString(err.Error(), "being processed") {
		t.Errorf("Error should mention processing, got: %v", err)
	}
}

func TestGetContext_Redirect301(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusMovedPermanently)
		w.Write([]byte(`{"message":"/new/location"}`))
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	_, err := client.GetContext("/old/library", "query")
	if err == nil {
		t.Fatal("GetContext() should return error for 301")
	}

	if !containsString(err.Error(), "moved") {
		t.Errorf("Error should mention moved, got: %v", err)
	}
}

func TestGetContext_NotFound404(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not_found","message":"Library not found"}`))
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	_, err := client.GetContext("/nonexistent/lib", "query")
	if err == nil {
		t.Fatal("GetContext() should return error for 404")
	}

	if !containsString(err.Error(), "not found") {
		t.Errorf("Error should mention not found, got: %v", err)
	}
}

func TestGetContext_Unprocessable422(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"unprocessable","message":"Library too large"}`))
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	_, err := client.GetContext("/huge/library", "query")
	if err == nil {
		t.Fatal("GetContext() should return error for 422")
	}

	if !containsString(err.Error(), "cannot be processed") {
		t.Errorf("Error should mention cannot be processed, got: %v", err)
	}
}

func TestGetContext_RateLimited429(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":"rate_limited","message":"Too many requests"}`))
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	_, err := client.GetContext("/facebook/react", "query")
	if err == nil {
		t.Fatal("GetContext() should return error for 429")
	}

	if !containsString(err.Error(), "Rate limit") {
		t.Errorf("Error should mention rate limit, got: %v", err)
	}
}

func TestGetContext_ServiceUnavailable503(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"error":"unavailable","message":"Service unavailable"}`))
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	_, err := client.GetContext("/facebook/react", "query")
	if err == nil {
		t.Fatal("GetContext() should return error for 503")
	}

	if !containsString(err.Error(), "unavailable") {
		t.Errorf("Error should mention unavailable, got: %v", err)
	}
}

func TestGetContext_Unauthorized401(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized","message":"Invalid API key"}`))
	}))
	defer server.Close()

	client := NewClient("bad_key")
	client.BaseURL = server.URL

	_, err := client.GetContext("/facebook/react", "query")
	if err == nil {
		t.Fatal("GetContext() should return error for 401")
	}

	if !containsString(err.Error(), "Invalid API key") {
		t.Errorf("Error should mention invalid API key, got: %v", err)
	}
}
