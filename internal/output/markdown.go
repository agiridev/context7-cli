package output

import (
	"fmt"
	"strings"

	"github.com/user/context7/internal/api"
)

// MarkdownFormatter formats API responses as human-readable Markdown.
type MarkdownFormatter struct{}

// FormatLibraries formats a slice of Library structs as Markdown.
func (f *MarkdownFormatter) FormatLibraries(libraries []api.Library) string {
	if libraries == nil || len(libraries) == 0 {
		return "No libraries found matching your search.\n"
	}

	var sb strings.Builder
	sb.WriteString("## Library Search Results\n\n")

	for _, lib := range libraries {
		sb.WriteString(fmt.Sprintf("### %s\n", lib.Name))
		sb.WriteString(fmt.Sprintf("- **ID:** %s\n", lib.ID))
		sb.WriteString(fmt.Sprintf("- **Description:** %s\n", lib.Description))
		sb.WriteString(fmt.Sprintf("- **Snippets:** %d\n", lib.TotalSnippets))
		sb.WriteString(fmt.Sprintf("- **Trust Score:** %.1f\n", lib.TrustScore))
		sb.WriteString(fmt.Sprintf("- **Benchmark Score:** %.1f\n", lib.BenchmarkScore))

		if len(lib.Versions) > 0 {
			sb.WriteString(fmt.Sprintf("- **Versions:** %s\n", strings.Join(lib.Versions, ", ")))
		}

		sb.WriteString("\n")

		if len(lib.Versions) > 0 {
			sb.WriteString("> Tip: Use a versioned library ID for more accurate results:\n")
			sb.WriteString(fmt.Sprintf("> context7 context -l \"%s/%s\" -q \"your query\"\n", lib.ID, lib.Versions[0]))
		}

		sb.WriteString("\n---\n\n")
	}

	return sb.String()
}

// FormatContext formats a slice of ContextSnippet structs as Markdown.
func (f *MarkdownFormatter) FormatContext(snippets []api.ContextSnippet) string {
	if snippets == nil || len(snippets) == 0 {
		return "No documentation found for your query.\n"
	}

	var sb strings.Builder
	sb.WriteString("## Documentation Context\n\n")

	for _, snippet := range snippets {
		sb.WriteString(fmt.Sprintf("### %s\n\n", snippet.Title))
		sb.WriteString(snippet.Content)
		sb.WriteString("\n\n")
		if snippet.Language != "" {
			sb.WriteString(fmt.Sprintf("**Language:** %s\n", snippet.Language))
		}
		sb.WriteString(fmt.Sprintf("**Source:** %s\n", snippet.Source))
		for _, codeBlock := range snippet.CodeList {
			sb.WriteString(fmt.Sprintf("\n```%s\n%s\n```\n", codeBlock.Language, codeBlock.Code))
		}
		sb.WriteString("\n---\n\n")
	}

	return sb.String()
}
