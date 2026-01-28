package auth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestGetConfigPath(t *testing.T) {
	path := GetConfigPath()

	if filepath.Base(path) != "context7" {
		t.Errorf("GetConfigPath() should end with 'context7', got %s", path)
	}

	if path == "" {
		t.Error("GetConfigPath() should not return empty string")
	}

	switch runtime.GOOS {
	case "windows":
		if !contains(path, "AppData") && !contains(path, "context7") {
			t.Logf("Note: Windows path %s - verify it's in appropriate location", path)
		}
	case "darwin":
		if !contains(path, "Application Support") {
			t.Logf("Note: macOS path %s - expected 'Application Support'", path)
		}
	default:
		if !contains(path, ".local/share") && os.Getenv("XDG_DATA_HOME") == "" {
			t.Logf("Note: Linux path %s - expected '.local/share' or XDG_DATA_HOME", path)
		}
	}
}

func TestSaveAPIKey(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	testKey := "ctx7sk_test123456"

	err := SaveAPIKey(testKey)
	if err != nil {
		t.Fatalf("SaveAPIKey() error = %v", err)
	}

	authFile := filepath.Join(tempDir, "auth.json")
	info, err := os.Stat(authFile)
	if err != nil {
		t.Fatalf("auth.json not created: %v", err)
	}

	if runtime.GOOS != "windows" {
		if info.Mode().Perm() != 0600 {
			t.Errorf("File permissions = %o, want 0600", info.Mode().Perm())
		}

		dirInfo, err := os.Stat(tempDir)
		if err != nil {
			t.Fatalf("Config directory error: %v", err)
		}
		if dirInfo.Mode().Perm() != 0700 {
			t.Errorf("Directory permissions = %o, want 0700", dirInfo.Mode().Perm())
		}
	}

	data, err := os.ReadFile(authFile)
	if err != nil {
		t.Fatalf("Failed to read auth.json: %v", err)
	}

	var config AuthConfig
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatalf("Failed to parse auth.json: %v", err)
	}

	if config.APIKey != testKey {
		t.Errorf("Saved API key = %s, want %s", config.APIKey, testKey)
	}
}

func TestLoadAPIKey(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	testKey := "ctx7sk_loadtest789"

	authFile := filepath.Join(tempDir, "auth.json")
	config := AuthConfig{APIKey: testKey}
	data, _ := json.Marshal(config)
	os.WriteFile(authFile, data, 0600)

	key, err := LoadAPIKey()
	if err != nil {
		t.Fatalf("LoadAPIKey() error = %v", err)
	}

	if key != testKey {
		t.Errorf("LoadAPIKey() = %s, want %s", key, testKey)
	}
}

func TestLoadAPIKeyMissingFile(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	key, err := LoadAPIKey()

	if err == nil {
		t.Error("LoadAPIKey() should return error for missing file")
	}

	if key != "" {
		t.Errorf("LoadAPIKey() should return empty string for missing file, got %s", key)
	}
}

func TestLoadAPIKeyInvalidJSON(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	authFile := filepath.Join(tempDir, "auth.json")
	os.WriteFile(authFile, []byte("not valid json"), 0600)

	key, err := LoadAPIKey()

	if err == nil {
		t.Error("LoadAPIKey() should return error for invalid JSON")
	}

	if key != "" {
		t.Errorf("LoadAPIKey() should return empty string for invalid JSON, got %s", key)
	}
}

func TestDeleteAPIKey(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	authFile := filepath.Join(tempDir, "auth.json")
	os.WriteFile(authFile, []byte(`{"API_KEY":"test"}`), 0600)

	err := DeleteAPIKey()
	if err != nil {
		t.Fatalf("DeleteAPIKey() error = %v", err)
	}

	if _, err := os.Stat(authFile); !os.IsNotExist(err) {
		t.Error("DeleteAPIKey() should remove auth.json")
	}
}

func TestDeleteAPIKeyMissingFile(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	err := DeleteAPIKey()
	if err != nil {
		t.Errorf("DeleteAPIKey() should not error for missing file, got %v", err)
	}
}

func TestIsAuthenticated(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	if IsAuthenticated() {
		t.Error("IsAuthenticated() should return false when no key exists")
	}

	authFile := filepath.Join(tempDir, "auth.json")
	os.WriteFile(authFile, []byte(`{"API_KEY":"ctx7sk_test"}`), 0600)

	if !IsAuthenticated() {
		t.Error("IsAuthenticated() should return true when key exists")
	}
}

func TestGetMaskedKey(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	testKey := "ctx7sk_abcd1234"

	authFile := filepath.Join(tempDir, "auth.json")
	config := AuthConfig{APIKey: testKey}
	data, _ := json.Marshal(config)
	os.WriteFile(authFile, data, 0600)

	masked, err := GetMaskedKey()
	if err != nil {
		t.Fatalf("GetMaskedKey() error = %v", err)
	}

	expected := "****1234"
	if masked != expected {
		t.Errorf("GetMaskedKey() = %s, want %s", masked, expected)
	}
}

func TestGetMaskedKeyNotAuthenticated(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	masked, err := GetMaskedKey()

	if err == nil {
		t.Error("GetMaskedKey() should return error when not authenticated")
	}

	if masked != "" {
		t.Errorf("GetMaskedKey() should return empty string when not authenticated, got %s", masked)
	}
}

func TestGetMaskedKeyShortKey(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	testKey := "abc"

	authFile := filepath.Join(tempDir, "auth.json")
	config := AuthConfig{APIKey: testKey}
	data, _ := json.Marshal(config)
	os.WriteFile(authFile, data, 0600)

	masked, err := GetMaskedKey()
	if err != nil {
		t.Fatalf("GetMaskedKey() error = %v", err)
	}

	if masked == "" {
		t.Error("GetMaskedKey() should return something for short keys")
	}
}

func TestLoadAPIKeyEmpty(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	authFile := filepath.Join(tempDir, "auth.json")
	config := AuthConfig{APIKey: ""}
	data, _ := json.Marshal(config)
	os.WriteFile(authFile, data, 0600)

	key, err := LoadAPIKey()

	if err != ErrNotAuthenticated {
		t.Errorf("LoadAPIKey() should return ErrNotAuthenticated for empty key, got %v", err)
	}

	if key != "" {
		t.Errorf("LoadAPIKey() should return empty string for empty key, got %s", key)
	}
}

func TestLoadAPIKeyErrorPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Skipping on Windows - file permissions work differently")
	}

	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	subDir := filepath.Join(tempDir, "subdir")
	os.Mkdir(subDir, 0700)
	authFile := filepath.Join(subDir, "auth.json")
	os.WriteFile(authFile, []byte(`{"API_KEY":"test"}`), 0400)
	os.Chmod(subDir, 0000)

	originalPath := configPathFunc
	configPathFunc = func() string { return subDir }
	defer func() { configPathFunc = originalPath }()

	key, err := LoadAPIKey()

	if err == nil {
		t.Error("LoadAPIKey() should return error for unreadable file")
	}

	if key != "" {
		t.Errorf("LoadAPIKey() should return empty string for error, got %s", key)
	}

	os.Chmod(subDir, 0700)
}

func TestSaveAPIKeyErrorPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Skipping on Windows - file permissions work differently")
	}

	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	subDir := filepath.Join(tempDir, "subdir", "nested")
	os.MkdirAll(subDir, 0000)

	originalPath := configPathFunc
	configPathFunc = func() string { return subDir }
	defer func() { configPathFunc = originalPath }()

	testKey := "ctx7sk_test123456"
	err := SaveAPIKey(testKey)

	if err == nil {
		t.Error("SaveAPIKey() should return error for non-writable directory")
	}

	os.Chmod(subDir, 0700)
}

func TestGetMaskedKeyFourChars(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	testKey := "abcd"

	authFile := filepath.Join(tempDir, "auth.json")
	config := AuthConfig{APIKey: testKey}
	data, _ := json.Marshal(config)
	os.WriteFile(authFile, data, 0600)

	masked, err := GetMaskedKey()
	if err != nil {
		t.Fatalf("GetMaskedKey() error = %v", err)
	}

	expected := "***d"
	if masked != expected {
		t.Errorf("GetMaskedKey() = %s, want %s", masked, expected)
	}
}

func TestGetMaskedKeyFiveChars(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	testKey := "abcde"

	authFile := filepath.Join(tempDir, "auth.json")
	config := AuthConfig{APIKey: testKey}
	data, _ := json.Marshal(config)
	os.WriteFile(authFile, data, 0600)

	masked, err := GetMaskedKey()
	if err != nil {
		t.Fatalf("GetMaskedKey() error = %v", err)
	}

	expected := "****bcde"
	if masked != expected {
		t.Errorf("GetMaskedKey() = %s, want %s", masked, expected)
	}
}

func TestGetMaskedKeyOneChar(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	testKey := "a"

	authFile := filepath.Join(tempDir, "auth.json")
	config := AuthConfig{APIKey: testKey}
	data, _ := json.Marshal(config)
	os.WriteFile(authFile, data, 0600)

	masked, err := GetMaskedKey()
	if err != nil {
		t.Fatalf("GetMaskedKey() error = %v", err)
	}

	expected := "a"
	if masked != expected {
		t.Errorf("GetMaskedKey() = %s, want %s", masked, expected)
	}
}

func TestGetMaskedKeyTwoChars(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	testKey := "ab"

	authFile := filepath.Join(tempDir, "auth.json")
	config := AuthConfig{APIKey: testKey}
	data, _ := json.Marshal(config)
	os.WriteFile(authFile, data, 0600)

	masked, err := GetMaskedKey()
	if err != nil {
		t.Fatalf("GetMaskedKey() error = %v", err)
	}

	expected := "*b"
	if masked != expected {
		t.Errorf("GetMaskedKey() = %s, want %s", masked, expected)
	}
}

func TestDeleteAPIKeyFileNotDeletable(t *testing.T) {
	tempDir := t.TempDir()
	originalGetConfigPath := configPathFunc
	configPathFunc = func() string { return tempDir }
	defer func() { configPathFunc = originalGetConfigPath }()

	authFile := filepath.Join(tempDir, "auth.json")
	os.WriteFile(authFile, []byte(`{"API_KEY":"test"}`), 0600)

	if runtime.GOOS == "windows" {
		t.Skip("Skipping on Windows - file permissions work differently")
	}

	subDir := filepath.Join(tempDir, "subdir")
	os.Mkdir(subDir, 0700)
	readOnlyFile := filepath.Join(subDir, "auth.json")
	os.WriteFile(readOnlyFile, []byte(`{"API_KEY":"test"}`), 0400)

	os.Chmod(subDir, 0500)

	originalPath := configPathFunc
	configPathFunc = func() string { return subDir }
	defer func() { configPathFunc = originalPath }()

	err := DeleteAPIKey()

	if err == nil {
		t.Error("DeleteAPIKey() should return error for non-deletable file")
	}

	os.Chmod(subDir, 0700)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
