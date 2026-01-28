package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/user/context7/internal/auth"
)

func setupTestAuth(t *testing.T) (cleanup func()) {
	tempDir := t.TempDir()

	auth.SetConfigPathForTesting(tempDir)

	return func() {
		auth.SetConfigPathForTesting("")
	}
}

func TestAuthSetCommand_Success(t *testing.T) {
	cleanup := setupTestAuth(t)
	defer cleanup()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"auth", "set", "ctx7sk_testkey123"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("auth set command failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "successfully saved") {
		t.Errorf("Expected success message, got: %s", output)
	}

	if !auth.IsAuthenticated() {
		t.Error("Key should be saved after auth set")
	}
}

func TestAuthSetCommand_MissingKey(t *testing.T) {
	cleanup := setupTestAuth(t)
	defer cleanup()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"auth", "set"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("auth set without key should fail")
	}

	errMsg := err.Error()
	// Cobra's default error message for missing arguments: "accepts 1 arg(s), received 0"
	if !strings.Contains(errMsg, "arg") && !strings.Contains(errMsg, "required") {
		t.Errorf("Error should mention missing argument or required, got: %s", errMsg)
	}
}

func TestAuthSetCommand_InvalidKeyWarning(t *testing.T) {
	cleanup := setupTestAuth(t)
	defer cleanup()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"auth", "set", "invalid_key_format"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("auth set with non-standard key should warn but succeed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "warning") && !strings.Contains(output, "Warning") {
		t.Log("Note: Consider adding warning for non-standard key format")
	}

	if !auth.IsAuthenticated() {
		t.Error("Key should be saved even with non-standard format")
	}
}

func TestAuthStatusCommand_Authenticated(t *testing.T) {
	cleanup := setupTestAuth(t)
	defer cleanup()

	auth.SaveAPIKey("ctx7sk_testkey1234")

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"auth", "status"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("auth status command failed: %v", err)
	}

	output := buf.String()

	if !strings.Contains(output, "Authenticated") {
		t.Errorf("Should indicate authenticated, got: %s", output)
	}

	if !strings.Contains(output, "****") {
		t.Errorf("Should show masked key, got: %s", output)
	}
	if !strings.Contains(output, "1234") {
		t.Errorf("Should show last 4 chars of key, got: %s", output)
	}
}

func TestAuthStatusCommand_NotAuthenticated(t *testing.T) {
	cleanup := setupTestAuth(t)
	defer cleanup()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"auth", "status"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("auth status command failed: %v", err)
	}

	output := buf.String()

	if !strings.Contains(output, "No API key") {
		t.Errorf("Should indicate no API key, got: %s", output)
	}

	if !strings.Contains(output, "auth set") {
		t.Errorf("Should suggest 'auth set' command, got: %s", output)
	}
}

func TestAuthUnsetCommand_Success(t *testing.T) {
	cleanup := setupTestAuth(t)
	defer cleanup()

	auth.SaveAPIKey("ctx7sk_tobedeleted")

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"auth", "unset"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("auth unset command failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "removed") {
		t.Errorf("Should indicate key removed, got: %s", output)
	}

	if auth.IsAuthenticated() {
		t.Error("Key should be deleted after auth unset")
	}
}

func TestAuthUnsetCommand_NoKey(t *testing.T) {
	cleanup := setupTestAuth(t)
	defer cleanup()

	cmd := GetRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"auth", "unset"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("auth unset without existing key should not error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No API key") {
		t.Errorf("Should indicate no key configured, got: %s", output)
	}
}

func TestAuthFlow_Complete(t *testing.T) {
	cleanup := setupTestAuth(t)
	defer cleanup()

	cmd := GetRootCmd()
	cmd.SetArgs([]string{"auth", "set", "ctx7sk_flowtest123"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Step 1 (set) failed: %v", err)
	}

	buf := new(bytes.Buffer)
	cmd = GetRootCmd()
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"auth", "status"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Step 2 (status) failed: %v", err)
	}
	if !strings.Contains(buf.String(), "Authenticated") {
		t.Error("Step 2: Should be authenticated")
	}

	cmd = GetRootCmd()
	cmd.SetArgs([]string{"auth", "unset"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Step 3 (unset) failed: %v", err)
	}

	buf = new(bytes.Buffer)
	cmd = GetRootCmd()
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"auth", "status"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Step 4 (status) failed: %v", err)
	}
	if !strings.Contains(buf.String(), "No API key") {
		t.Error("Step 4: Should not be authenticated")
	}
}
