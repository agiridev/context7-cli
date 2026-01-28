package output

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/user/context7/internal/api"
)

var testLibraries = []api.Library{
	{
		ID:             "/facebook/react",
		Name:           "React",
		Description:    "A JavaScript library for building user interfaces",
		TotalSnippets:  1250,
		TrustScore:     95,
		BenchmarkScore: 88,
		Versions:       []string{"v18.2.0", "v17.0.2"},
	},
	{
		ID:             "/vercel/next.js",
		Name:           "Next.js",
		Description:    "The React Framework for the Web",
		TotalSnippets:  890,
		TrustScore:     92,
		BenchmarkScore: 85,
		Versions:       []string{"v15.1.8", "v14.2.0"},
	},
}

var testSnippets = []api.ContextSnippet{
	{
		Title:   "Using the Effect Hook",
		Content: "The Effect Hook lets you perform side effects in function components.",
		Source:  "react.dev/reference/react/useEffect",
	},
	{
		Title:   "Rules of Hooks",
		Content: "Only call Hooks at the top level. Don't call Hooks inside loops, conditions, or nested functions.",
		Source:  "react.dev/reference/rules/rules-of-hooks",
	},
}

func TestNewFormatter_JSON(t *testing.T) {
	f, err := NewFormatter("json")
	if err != nil {
		t.Fatalf("NewFormatter('json') error = %v", err)
	}
	if f == nil {
		t.Fatal("NewFormatter('json') returned nil")
	}
	output := f.FormatLibraries(testLibraries)
	if !strings.HasPrefix(strings.TrimSpace(output), "[") {
		t.Error("JSON formatter should output JSON array")
	}
}

func TestNewFormatter_Markdown(t *testing.T) {
	f, err := NewFormatter("markdown")
	if err != nil {
		t.Fatalf("NewFormatter('markdown') error = %v", err)
	}
	if f == nil {
		t.Fatal("NewFormatter('markdown') returned nil")
	}
	output := f.FormatLibraries(testLibraries)
	if !strings.Contains(output, "##") {
		t.Error("Markdown formatter should output markdown headings")
	}
}

func TestNewFormatter_Toon(t *testing.T) {
	f, err := NewFormatter("toon")
	if err != nil {
		t.Fatalf("NewFormatter('toon') error = %v", err)
	}
	if f == nil {
		t.Fatal("NewFormatter('toon') returned nil")
	}
	output := f.FormatLibraries(testLibraries)
	if !strings.Contains(output, "+--") {
		t.Error("Toon formatter should output ASCII boxes")
	}
}

func TestNewFormatter_Invalid(t *testing.T) {
	_, err := NewFormatter("invalid")
	if err == nil {
		t.Fatal("NewFormatter('invalid') should return error")
	}
	if !strings.Contains(err.Error(), "unsupported format") {
		t.Errorf("Error should mention unsupported format, got: %v", err)
	}
}

func TestNewFormatter_CaseInsensitive(t *testing.T) {
	formats := []string{"JSON", "Json", "MARKDOWN", "Markdown", "TOON", "Toon"}
	for _, format := range formats {
		f, err := NewFormatter(format)
		if err != nil {
			t.Errorf("NewFormatter('%s') should work (case insensitive), got error: %v", format, err)
		}
		if f == nil {
			t.Errorf("NewFormatter('%s') returned nil", format)
		}
	}
}

func TestJSONFormatter_FormatLibraries(t *testing.T) {
	f, _ := NewFormatter("json")
	output := f.FormatLibraries(testLibraries)

	var parsed []api.Library
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		t.Fatalf("Output is not valid JSON: %v", err)
	}

	if len(parsed) != len(testLibraries) {
		t.Errorf("Parsed %d libraries, want %d", len(parsed), len(testLibraries))
	}

	if !strings.Contains(output, "\n") {
		t.Error("JSON output should be pretty-printed")
	}
}

func TestJSONFormatter_FormatContext(t *testing.T) {
	f, _ := NewFormatter("json")
	output := f.FormatContext(testSnippets)

	var parsed []api.ContextSnippet
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		t.Fatalf("Output is not valid JSON: %v", err)
	}

	if len(parsed) != len(testSnippets) {
		t.Errorf("Parsed %d snippets, want %d", len(parsed), len(testSnippets))
	}
}

func TestMarkdownFormatter_FormatLibraries(t *testing.T) {
	f, _ := NewFormatter("markdown")
	output := f.FormatLibraries(testLibraries)

	if !strings.Contains(output, "## Library Search Results") {
		t.Error("Should contain main heading")
	}

	if !strings.Contains(output, "### React") {
		t.Error("Should contain React as subheading")
	}
	if !strings.Contains(output, "### Next.js") {
		t.Error("Should contain Next.js as subheading")
	}

	if !strings.Contains(output, "/facebook/react") {
		t.Error("Should contain library ID")
	}
	if !strings.Contains(output, "1250") {
		t.Error("Should contain snippet count")
	}

	if !strings.Contains(output, "Tip:") || !strings.Contains(output, "version") {
		t.Error("Should contain version pinning tip")
	}
}

func TestMarkdownFormatter_FormatLibraries_VersionTip(t *testing.T) {
	f, _ := NewFormatter("markdown")
	output := f.FormatLibraries(testLibraries)

	if !strings.Contains(output, "context7 context") {
		t.Error("Tip should show example command")
	}
	if !strings.Contains(output, "v18.2.0") {
		t.Error("Tip should include a version example")
	}
}

func TestMarkdownFormatter_FormatContext(t *testing.T) {
	f, _ := NewFormatter("markdown")
	output := f.FormatContext(testSnippets)

	if !strings.Contains(output, "## Documentation Context") {
		t.Error("Should contain main heading")
	}

	if !strings.Contains(output, "### Using the Effect Hook") {
		t.Error("Should contain snippet title as subheading")
	}

	if !strings.Contains(output, "side effects") {
		t.Error("Should contain snippet content")
	}

	if !strings.Contains(output, "**Source:**") {
		t.Error("Should contain source label")
	}
	if !strings.Contains(output, "react.dev") {
		t.Error("Should contain source URL")
	}
}

func TestToonFormatter_FormatLibraries(t *testing.T) {
	f, _ := NewFormatter("toon")
	output := f.FormatLibraries(testLibraries)

	if !strings.Contains(output, "+--") {
		t.Error("Should contain box top/bottom")
	}
	if !strings.Contains(output, "|") {
		t.Error("Should contain box sides")
	}

	if !strings.Contains(output, "React") {
		t.Error("Should contain library name")
	}

	if !strings.Contains(output, "Tip:") || !strings.Contains(output, "version") {
		t.Error("Should contain version pinning tip")
	}
}

func TestToonFormatter_FormatContext(t *testing.T) {
	f, _ := NewFormatter("toon")
	output := f.FormatContext(testSnippets)

	if !strings.Contains(output, "+=") || !strings.Contains(output, "+--") {
		t.Error("Should contain box borders")
	}

	if !strings.Contains(output, "Using the Effect Hook") {
		t.Error("Should contain snippet title")
	}

	if !strings.Contains(output, "Source:") {
		t.Error("Should contain source")
	}
}

func TestJSONFormatter_EmptyLibraries(t *testing.T) {
	f, _ := NewFormatter("json")
	output := f.FormatLibraries([]api.Library{})

	if output != "[]" && output != "[]\n" {
		t.Errorf("Empty libraries should return empty JSON array, got: %s", output)
	}
}

func TestJSONFormatter_EmptyContext(t *testing.T) {
	f, _ := NewFormatter("json")
	output := f.FormatContext([]api.ContextSnippet{})

	if output != "[]" && output != "[]\n" {
		t.Errorf("Empty context should return empty JSON array, got: %s", output)
	}
}

func TestMarkdownFormatter_EmptyLibraries(t *testing.T) {
	f, _ := NewFormatter("markdown")
	output := f.FormatLibraries([]api.Library{})

	if !strings.Contains(output, "No libraries found") {
		t.Error("Empty libraries should show 'No libraries found' message")
	}
}

func TestMarkdownFormatter_EmptyContext(t *testing.T) {
	f, _ := NewFormatter("markdown")
	output := f.FormatContext([]api.ContextSnippet{})

	if !strings.Contains(output, "No documentation") {
		t.Error("Empty context should show 'No documentation' message")
	}
}

func TestToonFormatter_EmptyLibraries(t *testing.T) {
	f, _ := NewFormatter("toon")
	output := f.FormatLibraries([]api.Library{})

	if !strings.Contains(output, "No libraries found") {
		t.Error("Empty libraries should show message")
	}
}

func TestToonFormatter_EmptyContext(t *testing.T) {
	f, _ := NewFormatter("toon")
	output := f.FormatContext([]api.ContextSnippet{})

	if !strings.Contains(output, "No documentation") {
		t.Error("Empty context should show message")
	}
}

func TestFormatters_NilLibraries(t *testing.T) {
	formats := []string{"json", "markdown", "toon"}
	for _, format := range formats {
		f, _ := NewFormatter(format)
		output := f.FormatLibraries(nil)
		if output == "" {
			t.Errorf("%s formatter returned empty string for nil input", format)
		}
	}
}

func TestFormatters_NilContext(t *testing.T) {
	formats := []string{"json", "markdown", "toon"}
	for _, format := range formats {
		f, _ := NewFormatter(format)
		output := f.FormatContext(nil)
		if output == "" {
			t.Errorf("%s formatter returned empty string for nil input", format)
		}
	}
}
