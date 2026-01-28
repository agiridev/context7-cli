package output

import (
	"encoding/json"

	"github.com/user/context7/internal/api"
)

// JSONFormatter formats API responses as JSON.
type JSONFormatter struct{}

// FormatLibraries formats a slice of Library structs as JSON.
func (f *JSONFormatter) FormatLibraries(libraries []api.Library) string {
	if libraries == nil {
		libraries = []api.Library{}
	}
	return formatJSON(libraries)
}

// FormatContext formats a slice of ContextSnippet structs as JSON.
func (f *JSONFormatter) FormatContext(snippets []api.ContextSnippet) string {
	if snippets == nil {
		snippets = []api.ContextSnippet{}
	}
	return formatJSON(snippets)
}

func formatJSON(v interface{}) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "[]"
	}
	return string(data)
}
