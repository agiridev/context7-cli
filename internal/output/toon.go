package output

import (
	"fmt"
	"strings"

	"github.com/user/context7/internal/api"
)

const (
	boxWidth = 50
)

// ToonFormatter formats API responses with ASCII art styled boxes.
type ToonFormatter struct{}

// FormatLibraries formats a slice of Library structs with ASCII art styled boxes.
func (f *ToonFormatter) FormatLibraries(libraries []api.Library) string {
	if libraries == nil || len(libraries) == 0 {
		return boxMessage("No libraries found matching your search.")
	}

	var sb strings.Builder

	for _, lib := range libraries {
		sb.WriteString(topBorder())
		sb.WriteString(boxTitle(lib.Name))
		sb.WriteString(topBorder())

		sb.WriteString(fmt.Sprintf("  ID:          %s\n", lib.ID))
		sb.WriteString(fmt.Sprintf("  Description: %s\n", truncate(lib.Description, 35)))
		sb.WriteString(fmt.Sprintf("  Snippets:    %d\n", lib.TotalSnippets))
		sb.WriteString(fmt.Sprintf("  Trust:       %.1f    Benchmark: %.1f\n", lib.TrustScore, lib.BenchmarkScore))

		if len(lib.Versions) > 0 {
			sb.WriteString(fmt.Sprintf("  Versions:    %s\n", strings.Join(lib.Versions, ", ")))
		}

		sb.WriteString("\n")

		if len(lib.Versions) > 0 {
			sb.WriteString("  Tip: For best results, use with version:\n")
			sb.WriteString(fmt.Sprintf("       context7 context -l \"%s/%s\" ...\n", lib.ID, lib.Versions[0]))
		}

		sb.WriteString(bottomBorder())
		sb.WriteString("\n")
	}

	return sb.String()
}

// FormatContext formats a slice of ContextSnippet structs with ASCII art styled boxes.
func (f *ToonFormatter) FormatContext(snippets []api.ContextSnippet) string {
	if snippets == nil || len(snippets) == 0 {
		return boxMessage("No documentation found for your query.")
	}

	var sb strings.Builder

	for _, snippet := range snippets {
		sb.WriteString(doubleBorder())
		sb.WriteString(boxTitle(snippet.Title))
		sb.WriteString(doubleBorder())
		sb.WriteString("\n")

		content := wrapText(snippet.Content, boxWidth-4)
		sb.WriteString(content)
		sb.WriteString("\n\n")

		if snippet.Language != "" {
			sb.WriteString(fmt.Sprintf("Language: %s\n", snippet.Language))
		}
		sb.WriteString(fmt.Sprintf("Source: %s\n", snippet.Source))
		for _, codeBlock := range snippet.CodeList {
			sb.WriteString("\n")
			sb.WriteString("```")
			if codeBlock.Language != "" {
				sb.WriteString(codeBlock.Language)
			}
			sb.WriteString("\n")
			sb.WriteString(codeBlock.Code)
			sb.WriteString("```\n")
		}
		sb.WriteString("\n")
		sb.WriteString(bottomBorder())
		sb.WriteString("\n")
	}

	return sb.String()
}

func topBorder() string {
	return "+" + strings.Repeat("-", boxWidth) + "+\n"
}

func bottomBorder() string {
	return "+" + strings.Repeat("-", boxWidth) + "+\n"
}

func doubleBorder() string {
	return "+" + strings.Repeat("=", boxWidth) + "+\n"
}

func boxTitle(title string) string {
	if len(title) > boxWidth-4 {
		title = title[:boxWidth-7] + "..."
	}
	padding := boxWidth - len(title) - 1
	return fmt.Sprintf("| %s%s|\n", title, strings.Repeat(" ", padding))
}

func boxMessage(msg string) string {
	var sb strings.Builder
	sb.WriteString(topBorder())
	sb.WriteString(boxTitle(msg))
	sb.WriteString(bottomBorder())
	return sb.String()
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func wrapText(text string, width int) string {
	if len(text) <= width {
		return text
	}

	var lines []string
	words := strings.Fields(text)
	var currentLine strings.Builder

	for _, word := range words {
		if currentLine.Len()+len(word)+1 > width {
			if currentLine.Len() > 0 {
				lines = append(lines, currentLine.String())
				currentLine.Reset()
			}
		}
		if currentLine.Len() > 0 {
			currentLine.WriteString(" ")
		}
		currentLine.WriteString(word)
	}

	if currentLine.Len() > 0 {
		lines = append(lines, currentLine.String())
	}

	return strings.Join(lines, "\n")
}
