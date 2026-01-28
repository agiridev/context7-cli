package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchLibraries_Success(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/api/v2/libs/search" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		if r.Method != "GET" {
			t.Errorf("Unexpected method: %s", r.Method)
		}

		// Verify query params
		if r.URL.Query().Get("libraryName") != "react" {
			t.Errorf("libraryName = %s, want react", r.URL.Query().Get("libraryName"))
		}
		if r.URL.Query().Get("query") != "hooks" {
			t.Errorf("query = %s, want hooks", r.URL.Query().Get("query"))
		}

		// Verify auth header
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test_key" {
			t.Errorf("Authorization = %s, want Bearer test_key", auth)
		}

		// Return mock response
		response := []Library{
			{
				ID:             "/facebook/react",
				Name:           "React",
				Description:    "A JavaScript library for building user interfaces",
				TotalSnippets:  1250,
				TrustScore:     95,
				BenchmarkScore: 88,
				Versions:       []string{"v18.2.0", "v17.0.2"},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create client with mock server
	client := NewClient("test_key")
	client.BaseURL = server.URL

	// Test search
	libraries, err := client.SearchLibraries("react", "hooks")
	if err != nil {
		t.Fatalf("SearchLibraries() error = %v", err)
	}

	if len(libraries) != 1 {
		t.Fatalf("SearchLibraries() returned %d libraries, want 1", len(libraries))
	}

	lib := libraries[0]
	if lib.ID != "/facebook/react" {
		t.Errorf("Library.ID = %s, want /facebook/react", lib.ID)
	}
	if lib.Name != "React" {
		t.Errorf("Library.Name = %s, want React", lib.Name)
	}
	if lib.TotalSnippets != 1250 {
		t.Errorf("Library.TotalSnippets = %d, want 1250", lib.TotalSnippets)
	}
	if len(lib.Versions) != 2 {
		t.Errorf("Library.Versions has %d items, want 2", len(lib.Versions))
	}
}

func TestSearchLibraries_Unauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized","message":"Invalid API key"}`))
	}))
	defer server.Close()

	client := NewClient("bad_key")
	client.BaseURL = server.URL

	_, err := client.SearchLibraries("react", "hooks")
	if err == nil {
		t.Fatal("SearchLibraries() should return error for 401")
	}

	if !containsString(err.Error(), "Invalid API key") {
		t.Errorf("Error should mention invalid API key, got: %v", err)
	}
}

func TestSearchLibraries_RateLimited(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":"rate_limited","message":"Too many requests"}`))
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	_, err := client.SearchLibraries("react", "hooks")
	if err == nil {
		t.Fatal("SearchLibraries() should return error for 429")
	}

	if !containsString(err.Error(), "Rate limit") {
		t.Errorf("Error should mention rate limit, got: %v", err)
	}
}

func TestSearchLibraries_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"server_error","message":"Internal error"}`))
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	_, err := client.SearchLibraries("react", "hooks")
	if err == nil {
		t.Fatal("SearchLibraries() should return error for 500")
	}

	if !containsString(err.Error(), "Server error") {
		t.Errorf("Error should mention server error, got: %v", err)
	}
}

func TestSearchLibraries_EmptyResults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[]`))
	}))
	defer server.Close()

	client := NewClient("test_key")
	client.BaseURL = server.URL

	libraries, err := client.SearchLibraries("nonexistent", "query")
	if err != nil {
		t.Fatalf("SearchLibraries() error = %v", err)
	}

	if len(libraries) != 0 {
		t.Errorf("SearchLibraries() returned %d libraries, want 0", len(libraries))
	}
}
