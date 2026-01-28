// Package api provides HTTP client functionality for the Context7 API.
// It handles authentication, request building, and response parsing for
// library search and context retrieval operations.
package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	// DefaultBaseURL is the base URL for the Context7 API.
	DefaultBaseURL = "https://context7.com"

	// DefaultTimeout is the default HTTP client timeout.
	DefaultTimeout = 30 * time.Second
)

// Client is an HTTP client for the Context7 API.
type Client struct {
	// BaseURL is the base URL for API requests.
	BaseURL string

	// HTTPClient is the underlying HTTP client.
	HTTPClient *http.Client

	// APIKey is the authentication key for API requests.
	APIKey string
}

// APIError represents an error response from the Context7 API.
type APIError struct {
	// Error is the error code from the API.
	Error string `json:"error"`

	// Message is the human-readable error message.
	Message string `json:"message"`

	// Status is the HTTP status code (may not be in response body).
	Status int `json:"status,omitempty"`
}

// NewClient creates a new Context7 API client with the given API key.
// The client is configured with a 30-second timeout and the default base URL.
func NewClient(apiKey string) *Client {
	return &Client{
		BaseURL: DefaultBaseURL,
		HTTPClient: &http.Client{
			Timeout: DefaultTimeout,
		},
		APIKey: apiKey,
	}
}

// SetAPIKey updates the API key used for authentication.
func (c *Client) SetAPIKey(key string) {
	c.APIKey = key
}

// buildRequest creates an HTTP request with proper authentication headers.
// params is an optional map of query parameters to include in the URL.
func (c *Client) buildRequest(method, path string, params map[string]string) (*http.Request, error) {
	// Build URL with query parameters
	reqURL, err := url.Parse(c.BaseURL + path)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	if params != nil {
		q := reqURL.Query()
		for key, value := range params {
			q.Set(key, value)
		}
		reqURL.RawQuery = q.Encode()
	}

	req, err := http.NewRequest(method, reqURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set authorization header
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")

	return req, nil
}

// doRequest executes an HTTP request and returns the response body.
// It handles error responses and returns appropriate errors for different status codes.
func (c *Client) doRequest(req *http.Request) ([]byte, error) {
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Handle non-success status codes (only 200 is considered success)
	if resp.StatusCode != http.StatusOK {
		return nil, parseAPIError(resp.StatusCode, body)
	}

	return body, nil
}

// parseAPIError converts an HTTP error response into a Go error.
// It provides user-friendly error messages for common status codes.
func parseAPIError(statusCode int, body []byte) error {
	var apiErr APIError

	// Try to parse error response
	if err := json.Unmarshal(body, &apiErr); err != nil {
		// If parsing fails, use generic message
		apiErr.Message = string(body)
	}

	switch statusCode {
	case http.StatusAccepted: // 202
		return fmt.Errorf("library is being processed. Please try again later")

	case http.StatusMovedPermanently: // 301
		return fmt.Errorf("library has moved. New location: %s", apiErr.Message)

	case http.StatusBadRequest: // 400
		return fmt.Errorf("invalid request parameters: %s", apiErr.Message)

	case http.StatusUnauthorized: // 401
		return fmt.Errorf("Invalid API key. Check your key with 'context7 auth status'")

	case http.StatusForbidden: // 403
		return fmt.Errorf("access denied to this library")

	case http.StatusNotFound: // 404
		return fmt.Errorf("Library not found: %s", apiErr.Message)

	case http.StatusUnprocessableEntity: // 422
		return fmt.Errorf("library cannot be processed (too large or contains no code)")

	case http.StatusTooManyRequests: // 429
		return fmt.Errorf("Rate limit exceeded. Please wait and try again")

	case http.StatusInternalServerError: // 500
		return fmt.Errorf("Server error. Please try again later")

	case http.StatusServiceUnavailable: // 503
		return fmt.Errorf("service temporarily unavailable. Please try again later")

	default:
		if apiErr.Message != "" {
			return fmt.Errorf("API error (%d): %s", statusCode, apiErr.Message)
		}
		return fmt.Errorf("API error: HTTP %d", statusCode)
	}
}
