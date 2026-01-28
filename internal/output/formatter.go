package output

import (
	"fmt"
	"strings"

	"github.com/user/context7/internal/api"
)

// Formatter defines the interface for formatting API responses into different output formats.
type Formatter interface {
	FormatLibraries(libraries []api.Library) string
	FormatContext(snippets []api.ContextSnippet) string
}

// NewFormatter creates a new Formatter based on the specified output format.
// Supported formats: "json", "markdown", "toon" (case-insensitive).
// Returns an error if the format is not supported.
func NewFormatter(format string) (Formatter, error) {
	switch strings.ToLower(format) {
	case "json":
		return &JSONFormatter{}, nil
	case "markdown":
		return &MarkdownFormatter{}, nil
	case "toon":
		return &ToonFormatter{}, nil
	default:
		return nil, fmt.Errorf("unsupported format: %s (valid: json, markdown, toon)", format)
	}
}
