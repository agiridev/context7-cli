package api

import (
	"encoding/json"
	"fmt"
)

// ContextSnippet represents a documentation snippet returned from the context API.
type ContextSnippet struct {
	// Title is the title of the documentation section.
	Title string `json:"codeTitle"`

	// Content is the documentation content/text.
	Content string `json:"codeDescription"`

	// Source is the original source URL or reference.
	Source string `json:"codeId"`

	// Language is the programming language of the snippet.
	Language string `json:"codeLanguage"`

	// Tokens is the number of code tokens in the snippet.
	Tokens int `json:"codeTokens"`

	// CodeList is the list of code blocks.
	CodeList []CodeBlock `json:"codeList"`
}

// CodeBlock represents a code block within a context snippet.
type CodeBlock struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

// ContextResponse represents the full API response for context retrieval.
type ContextResponse struct {
	// CodeSnippets is the list of code snippets.
	CodeSnippets []ContextSnippet `json:"codeSnippets"`

	// InfoSnippets is the list of informational snippets.
	InfoSnippets []InfoSnippet `json:"infoSnippets"`
}

// InfoSnippet represents an informational snippet from the context API.
type InfoSnippet struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Source  string `json:"source"`
}

// GetContext retrieves documentation context for a specific library.
// The libraryId can include a version suffix for version-specific documentation.
// The query is used to find the most relevant documentation snippets.
//
// For best results, use a versioned library ID:
//
//	// Without version (gets latest/default)
//	snippets, err := client.GetContext("/facebook/react", "useEffect")
//
//	// With version pinning (recommended)
//	snippets, err := client.GetContext("/facebook/react/v18.2.0", "useEffect")
//
// The type parameter is always set to "json" - formatting is handled locally.
func (c *Client) GetContext(libraryId, query string) ([]ContextSnippet, error) {
	params := map[string]string{
		"libraryId": libraryId,
		"query":     query,
		"type":      "json", // Always request JSON, format locally
	}

	req, err := c.buildRequest("GET", "/api/v2/context", params)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	var response ContextResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.CodeSnippets, nil
}
