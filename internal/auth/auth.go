package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// AuthConfig represents the configuration file for storing the API key.
type AuthConfig struct {
	APIKey string `json:"API_KEY"`
}

var configPathFunc = getDefaultConfigPath

// ErrNotAuthenticated is returned when no API key is configured.
var ErrNotAuthenticated = errors.New("not authenticated: no API key configured")

// ErrInvalidConfig is returned when the configuration file is invalid or cannot be parsed.
var ErrInvalidConfig = errors.New("invalid configuration file")

// GetConfigPath returns the platform-specific directory path for storing configuration files.
// The path varies by operating system:
//   - Linux: ~/.local/share/context7
//   - macOS: ~/Library/Application Support/context7
//   - Windows: %APPDATA%\context7
func GetConfigPath() string {
	return configPathFunc()
}

func getDefaultConfigPath() string {
	switch runtime.GOOS {
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData != "" {
			return filepath.Join(appData, "context7")
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return filepath.Join(".", "context7")
		}
		return filepath.Join(home, "AppData", "Roaming", "context7")

	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return filepath.Join(".", "context7")
		}
		return filepath.Join(home, "Library", "Application Support", "context7")

	default:
		xdgDataHome := os.Getenv("XDG_DATA_HOME")
		if xdgDataHome != "" {
			return filepath.Join(xdgDataHome, "context7")
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return filepath.Join(".", "context7")
		}
		return filepath.Join(home, ".local", "share", "context7")
	}
}

func getAuthFilePath() string {
	return filepath.Join(GetConfigPath(), "auth.json")
}

// LoadAPIKey loads the API key from the configuration file.
// Returns the API key and nil error on success.
// Returns ErrNotAuthenticated if no configuration file exists or if the API key is empty.
// Returns ErrInvalidConfig if the configuration file exists but cannot be parsed.
func LoadAPIKey() (string, error) {
	authFile := getAuthFilePath()

	data, err := os.ReadFile(authFile)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrNotAuthenticated
		}
		return "", fmt.Errorf("failed to read auth file: %w", err)
	}

	var config AuthConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}

	if config.APIKey == "" {
		return "", ErrNotAuthenticated
	}

	return config.APIKey, nil
}

// SaveAPIKey saves the given API key to the configuration file.
// The configuration directory is created with restricted permissions (0700 on Unix).
// The configuration file is created with restricted permissions (0600 on Unix).
// Returns an error if the directory cannot be created or the file cannot be written.
func SaveAPIKey(key string) error {
	configDir := GetConfigPath()

	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if runtime.GOOS != "windows" {
		if err := os.Chmod(configDir, 0700); err != nil {
			return fmt.Errorf("failed to set directory permissions: %w", err)
		}
	}

	config := AuthConfig{APIKey: key}
	data, err := json.MarshalIndent(config, "", "    ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	authFile := getAuthFilePath()

	if err := os.WriteFile(authFile, data, 0600); err != nil {
		return fmt.Errorf("failed to save API key: %w", err)
	}

	return nil
}

// DeleteAPIKey removes the API key configuration file.
// Returns nil if the file does not exist (no-op).
// Returns an error if the file cannot be deleted.
func DeleteAPIKey() error {
	authFile := getAuthFilePath()

	err := os.Remove(authFile)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete API key: %w", err)
	}

	return nil
}

// IsAuthenticated checks whether an API key is configured and valid.
// Returns true if a valid API key exists, false otherwise.
func IsAuthenticated() bool {
	key, err := LoadAPIKey()
	return err == nil && key != ""
}

// GetMaskedKey returns a masked version of the API key for display purposes.
// Only the last 4 characters are shown (e.g., "****xyz").
// Returns an error if no API key is configured.
func GetMaskedKey() (string, error) {
	key, err := LoadAPIKey()
	if err != nil {
		return "", err
	}

	if len(key) <= 4 {
		if len(key) == 0 {
			return "", ErrNotAuthenticated
		}
		masked := ""
		for i := 0; i < len(key)-1; i++ {
			masked += "*"
		}
		return masked + string(key[len(key)-1]), nil
	}

	return "****" + key[len(key)-4:], nil
}

func SetConfigPathForTesting(path string) {
	if path == "" {
		configPathFunc = getDefaultConfigPath
	} else {
		configPathFunc = func() string { return path }
	}
}
