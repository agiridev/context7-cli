package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/user/context7/internal/api"
	"github.com/user/context7/internal/auth"
)

var mockContextResponse = []api.ContextSnippet{
	{
		Title:   "Using the Effect Hook",
		Content: "The Effect Hook lets you perform side effects in function components.",
		Source:  "react.dev/reference/react/useEffect",
	},
	{
		Title:   "Rules of Hooks",
		Content: "Only call Hooks at the top level.",
		Source:  "react.dev/reference/rules/rules-of-hooks",
	},
}

func setupContextTest(t *testing.T, handler http.HandlerFunc) (*httptest.Server, func()) {
	tempDir := t.TempDir()
	auth.SetConfigPathForTesting(tempDir)
	auth.SaveAPIKey("ctx7sk_testkey")

	server := httptest.NewServer(handler)

	return server, func() {
		server.Close()
		auth.SetConfigPathForTesting("")
	}
}

func TestContextCommand_Success(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/context" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("libraryId") != "/facebook/react" {
			t.Errorf("libraryId = %s, want /facebook/react", r.URL.Query().Get("libraryId"))
		}
		if r.URL.Query().Get("query") != "useEffect" {
			t.Errorf("query = %s, want useEffect", r.URL.Query().Get("query"))
		}
		if r.URL.Query().Get("type") != "json" {
			t.Errorf("type = %s, want json", r.URL.Query().Get("type"))
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockContextResponse)
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"context", "-l", "/facebook/react", "-q", "useEffect"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("context command failed: %v", err)
	}

	output := buf.String()

	if !strings.Contains(output, "Using the Effect Hook") {
		t.Errorf("Output should contain snippet title, got: %s", output)
	}

	if !strings.Contains(output, "side effects") {
		t.Errorf("Output should contain content, got: %s", output)
	}

	if !strings.Contains(output, "react.dev") {
		t.Errorf("Output should contain source, got: %s", output)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_WithVersion(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("libraryId") != "/facebook/react/v18.2.0" {
			t.Errorf("libraryId = %s, want /facebook/react/v18.2.0", r.URL.Query().Get("libraryId"))
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockContextResponse)
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"context", "-l", "/facebook/react/v18.2.0", "-q", "useEffect"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("context command with version failed: %v", err)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_JSONFormat(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockContextResponse)
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"context", "-l", "/facebook/react", "-q", "useEffect", "-f", "json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("context command failed: %v", err)
	}

	output := buf.String()

	var parsed []api.ContextSnippet
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		t.Errorf("Output should be valid JSON: %v\nGot: %s", err, output)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_MarkdownFormat(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockContextResponse)
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"context", "-l", "/facebook/react", "-q", "useEffect", "-f", "markdown"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("context command failed: %v", err)
	}

	output := buf.String()

	if !strings.Contains(output, "##") {
		t.Errorf("Markdown output should contain headings, got: %s", output)
	}

	if !strings.Contains(output, "**Source:**") {
		t.Errorf("Markdown output should contain Source label, got: %s", output)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_ToonFormat(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockContextResponse)
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"context", "-l", "/facebook/react", "-q", "useEffect", "-f", "toon"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("context command failed: %v", err)
	}

	output := buf.String()

	if !strings.Contains(output, "+") && !strings.Contains(output, "=") {
		t.Errorf("Toon output should contain box characters, got: %s", output)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_MissingLibraryIdFlag(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called when required flags are missing")
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"context", "-q", "useEffect"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("context command without --libraryId should fail")
	}

	if !strings.Contains(err.Error(), "libraryId") {
		t.Errorf("Error should mention missing libraryId flag, got: %v", err)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_MissingQueryFlag(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called when required flags are missing")
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"context", "-l", "/facebook/react"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("context command without --query should fail")
	}

	if !strings.Contains(err.Error(), "query") {
		t.Errorf("Error should mention missing query flag, got: %v", err)
	}

	contextLibraryId = ""
}

func TestContextCommand_NotAuthenticated(t *testing.T) {
	tempDir := t.TempDir()
	auth.SetConfigPathForTesting(tempDir)
	defer auth.SetConfigPathForTesting("")

	cmd := GetRootCmd()
	cmd.SetArgs([]string{"context", "-l", "/facebook/react", "-q", "useEffect"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("context command without auth should fail")
	}

	if !strings.Contains(err.Error(), "Not authenticated") {
		t.Errorf("Error should mention not authenticated, got: %v", err)
	}
}

func TestContextCommand_202Accepted(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"message":"Library is being processed"}`))
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	cmd.SetArgs([]string{"context", "-l", "/new/library", "-q", "test"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("context command with 202 should fail")
	}

	if !strings.Contains(err.Error(), "being processed") {
		t.Errorf("Error should mention processing, got: %v", err)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_301Redirect(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusMovedPermanently)
		w.Write([]byte(`{"message":"/new/location"}`))
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	cmd.SetArgs([]string{"context", "-l", "/old/library", "-q", "test"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("context command with 301 should fail")
	}

	if !strings.Contains(err.Error(), "moved") {
		t.Errorf("Error should mention moved, got: %v", err)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_401Unauthorized(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized","message":"Invalid API key"}`))
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	cmd.SetArgs([]string{"context", "-l", "/facebook/react", "-q", "test"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("context command with 401 should fail")
	}

	if !strings.Contains(err.Error(), "Invalid API key") {
		t.Errorf("Error should mention invalid API key, got: %v", err)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_404NotFound(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not_found","message":"Library not found"}`))
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	cmd.SetArgs([]string{"context", "-l", "/nonexistent/lib", "-q", "test"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("context command with 404 should fail")
	}

	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("Error should mention not found, got: %v", err)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_422Unprocessable(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"unprocessable","message":"Library too large"}`))
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	cmd.SetArgs([]string{"context", "-l", "/huge/library", "-q", "test"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("context command with 422 should fail")
	}

	if !strings.Contains(err.Error(), "cannot be processed") {
		t.Errorf("Error should mention cannot be processed, got: %v", err)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_429RateLimited(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":"rate_limited","message":"Too many requests"}`))
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	cmd.SetArgs([]string{"context", "-l", "/facebook/react", "-q", "test"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("context command with 429 should fail")
	}

	if !strings.Contains(err.Error(), "Rate limit") {
		t.Errorf("Error should mention rate limit, got: %v", err)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_503Unavailable(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"error":"unavailable","message":"Service unavailable"}`))
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	cmd.SetArgs([]string{"context", "-l", "/facebook/react", "-q", "test"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("context command with 503 should fail")
	}

	if !strings.Contains(err.Error(), "unavailable") {
		t.Errorf("Error should mention unavailable, got: %v", err)
	}

	contextLibraryId = ""
	contextQuery = ""
}

func TestContextCommand_EmptyResults(t *testing.T) {
	server, cleanup := setupContextTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[]`))
	})
	defer cleanup()

	oldNewClient := newAPIClient
	newAPIClient = func(apiKey string) *api.Client {
		client := api.NewClient(apiKey)
		client.BaseURL = server.URL
		return client
	}
	defer func() { newAPIClient = oldNewClient }()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"context", "-l", "/facebook/react", "-q", "nonexistent"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("context command with no results should not error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(strings.ToLower(output), "no documentation") {
		t.Errorf("Output should indicate no results, got: %s", output)
	}

	contextLibraryId = ""
	contextQuery = ""
}
