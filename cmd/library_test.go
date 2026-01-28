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

var mockLibraryResponse = []api.Library{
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

func setupLibraryTest(t *testing.T, handler http.HandlerFunc) (*httptest.Server, func()) {
	tempDir := t.TempDir()
	auth.SetConfigPathForTesting(tempDir)
	auth.SaveAPIKey("ctx7sk_testkey")

	server := httptest.NewServer(handler)

	return server, func() {
		server.Close()
		auth.SetConfigPathForTesting("")
	}
}

func TestLibraryCommand_Success(t *testing.T) {
	server, cleanup := setupLibraryTest(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/libs/search" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("libraryName") != "react" {
			t.Errorf("libraryName = %s, want react", r.URL.Query().Get("libraryName"))
		}
		if r.URL.Query().Get("query") != "hooks" {
			t.Errorf("query = %s, want hooks", r.URL.Query().Get("query"))
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockLibraryResponse)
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
	cmd.SetArgs([]string{"library", "-n", "react", "-q", "hooks"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("library command failed: %v", err)
	}

	output := buf.String()

	if !strings.Contains(output, "React") {
		t.Errorf("Output should contain library name 'React', got: %s", output)
	}

	if !strings.Contains(output, "/facebook/react") {
		t.Errorf("Output should contain library ID, got: %s", output)
	}

	if !strings.Contains(output, "v18.2.0") {
		t.Errorf("Output should contain version, got: %s", output)
	}

	libraryName = ""
	libraryQuery = ""
}

func TestLibraryCommand_JSONFormat(t *testing.T) {
	server, cleanup := setupLibraryTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockLibraryResponse)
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
	cmd.SetArgs([]string{"library", "-n", "react", "-q", "hooks", "-f", "json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("library command failed: %v", err)
	}

	output := buf.String()

	var parsed []api.Library
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		t.Errorf("Output should be valid JSON: %v\nGot: %s", err, output)
	}

	libraryName = ""
	libraryQuery = ""
}

func TestLibraryCommand_MarkdownFormat(t *testing.T) {
	server, cleanup := setupLibraryTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockLibraryResponse)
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
	cmd.SetArgs([]string{"library", "-n", "react", "-q", "hooks", "-f", "markdown"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("library command failed: %v", err)
	}

	output := buf.String()

	if !strings.Contains(output, "##") {
		t.Errorf("Markdown output should contain headings, got: %s", output)
	}

	if !strings.Contains(output, "Tip:") {
		t.Errorf("Markdown output should contain version tip, got: %s", output)
	}

	libraryName = ""
	libraryQuery = ""
}

func TestLibraryCommand_ToonFormat(t *testing.T) {
	server, cleanup := setupLibraryTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockLibraryResponse)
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
	cmd.SetArgs([]string{"library", "-n", "react", "-q", "hooks", "-f", "toon"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("library command failed: %v", err)
	}

	output := buf.String()

	if !strings.Contains(output, "+--") {
		t.Errorf("Toon output should contain box characters, got: %s", output)
	}

	libraryName = ""
	libraryQuery = ""
}

func TestLibraryCommand_MissingNameFlag(t *testing.T) {
	server, cleanup := setupLibraryTest(t, func(w http.ResponseWriter, r *http.Request) {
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
	cmd.SetArgs([]string{"library", "-q", "hooks"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("library command without --name should fail")
	}

	if !strings.Contains(err.Error(), "name") {
		t.Fatalf("Error should mention missing name flag, got: %v\nlibraryName=%q, libraryQuery=%q", err, libraryName, libraryQuery)
	}

	libraryQuery = ""
}

func TestLibraryCommand_MissingQueryFlag(t *testing.T) {
	server, cleanup := setupLibraryTest(t, func(w http.ResponseWriter, r *http.Request) {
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
	cmd.SetArgs([]string{"library", "-n", "react"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("library command without --query should fail")
	}

	if !strings.Contains(err.Error(), "query") {
		t.Fatalf("Error should mention missing query flag, got: %v\nlibraryName=%q, libraryQuery=%q", err, libraryName, libraryQuery)
	}

	libraryName = ""
}

func TestLibraryCommand_NotAuthenticated(t *testing.T) {
	tempDir := t.TempDir()
	auth.SetConfigPathForTesting(tempDir)
	defer auth.SetConfigPathForTesting("")

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"library", "-n", "react", "-q", "hooks"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("library command without auth should fail")
	}

	if !strings.Contains(err.Error(), "Not authenticated") {
		t.Errorf("Error should mention not authenticated, got: %v", err)
	}
}

func TestLibraryCommand_Unauthorized401(t *testing.T) {
	server, cleanup := setupLibraryTest(t, func(w http.ResponseWriter, r *http.Request) {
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
	cmd.SetArgs([]string{"library", "-n", "react", "-q", "hooks"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("library command with invalid API key should fail")
	}

	if !strings.Contains(err.Error(), "Invalid API key") {
		t.Errorf("Error should mention invalid API key, got: %v", err)
	}

	libraryName = ""
	libraryQuery = ""
}

func TestLibraryCommand_RateLimited429(t *testing.T) {
	server, cleanup := setupLibraryTest(t, func(w http.ResponseWriter, r *http.Request) {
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
	cmd.SetArgs([]string{"library", "-n", "react", "-q", "hooks"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("library command when rate limited should fail")
	}

	if !strings.Contains(err.Error(), "Rate limit") {
		t.Errorf("Error should mention rate limit, got: %v", err)
	}

	libraryName = ""
	libraryQuery = ""
}

func TestLibraryCommand_NoResults(t *testing.T) {
	server, cleanup := setupLibraryTest(t, func(w http.ResponseWriter, r *http.Request) {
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
	cmd.SetArgs([]string{"library", "-n", "nonexistent", "-q", "query"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("library command with no results should not error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(strings.ToLower(output), "no libraries") {
		t.Errorf("Output should indicate no results, got: %s", output)
	}

	libraryName = ""
	libraryQuery = ""
}

func TestLibraryCommand_InvalidFormat(t *testing.T) {
	cleanup := func() { auth.SetConfigPathForTesting("") }
	defer cleanup()

	tempDir := t.TempDir()
	auth.SetConfigPathForTesting(tempDir)
	auth.SaveAPIKey("ctx7sk_test")

	cmd := GetRootCmd()
	cmd.SetArgs([]string{"library", "-n", "react", "-q", "hooks", "-f", "invalid"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("library command with invalid format should fail")
	}

	if !strings.Contains(err.Error(), "unsupported format") {
		t.Errorf("Error should mention unsupported format, got: %v", err)
	}
}
