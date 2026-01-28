package api

import (
	"encoding/json"
	"fmt"
)

// Library represents a library returned from the search API.
type Library struct {
	// ID is the unique identifier for the library (e.g., "/facebook/react").
	ID string `json:"id"`

	// Name is the display name of the library.
	Name string `json:"title"`

	// Description is a brief description of the library.
	Description string `json:"description"`

	// TotalSnippets is the number of documentation snippets available.
	TotalSnippets int `json:"totalSnippets"`

	// TrustScore indicates the reliability of the documentation (0-100).
	TrustScore float64 `json:"trustScore"`

	// BenchmarkScore indicates the quality benchmark (0-100).
	BenchmarkScore float64 `json:"benchmarkScore"`

	// Versions is a list of available versions for this library.
	// Use with libraryId (e.g., "/facebook/react/v18.2.0") for version-specific context.
	Versions []string `json:"versions"`
}

// SearchResponse represents the full API response for library search.
type SearchResponse struct {
	// Results is the list of libraries returned from the search.
	Results []Library `json:"results"`
}

// SearchLibraries searches for libraries matching the given name.
// The query parameter is used for relevance ranking of results.
// Returns a slice of Library structs containing library metadata including available versions.
//
// Example:
//
//	libraries, err := client.SearchLibraries("react", "state management hooks")
//	for _, lib := range libraries {
//	    fmt.Printf("%s: %s\n", lib.Name, lib.ID)
//	    fmt.Printf("Versions: %v\n", lib.Versions)
//	}
func (c *Client) SearchLibraries(libraryName, query string) ([]Library, error) {
	params := map[string]string{
		"libraryName": libraryName,
		"query":       query,
	}

	req, err := c.buildRequest("GET", "/api/v2/libs/search", params)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	var response SearchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Results, nil
}
