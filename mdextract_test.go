package mdextract

import (
	"bufio"
	"strings"
	"testing"
)

func TestGetContent_BasicH2(t *testing.T) {
	markdown := `# Title

## Heading 2

This is content under heading 2.
It has multiple lines.

## Another Heading 2

Different content here.`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Heading 2")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `This is content under heading 2.
It has multiple lines.`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_H1(t *testing.T) {
	markdown := `# First Heading

Content under first heading.
More content here.

# Second Heading

Content under second heading.`

	extractor := New(markdown)
	content, err := extractor.GetContent("# First Heading")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `Content under first heading.
More content here.`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_NestedHeadings(t *testing.T) {
	markdown := `# Main Title

## Section 1

Content of section 1.

### Subsection 1.1

Subsection content.

### Subsection 1.2

More subsection content.

## Section 2

Content of section 2.`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Section 1")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `Content of section 1.

### Subsection 1.1

Subsection content.

### Subsection 1.2

More subsection content.`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_SubsectionExtraction(t *testing.T) {
	markdown := `## Section

### Subsection A

Content A.

### Subsection B

Content B.`

	extractor := New(markdown)
	content, err := extractor.GetContent("### Subsection A")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := "Content A."
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_LastHeading(t *testing.T) {
	markdown := `# First

Content 1.

## Last Heading

This is the last section.
It goes to the end of the document.
No more headings after this.`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Last Heading")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `This is the last section.
It goes to the end of the document.
No more headings after this.`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_EmptyContent(t *testing.T) {
	markdown := `## Heading 1

## Heading 2

Content here.`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Heading 1")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if content != "" {
		t.Errorf("expected empty string, got: %s", content)
	}
}

func TestGetContent_HeadingNotFound(t *testing.T) {
	markdown := `# Title

## Section

Content.`

	extractor := New(markdown)
	_, err := extractor.GetContent("## Nonexistent")
	
	if err == nil {
		t.Fatal("expected error for nonexistent heading, got nil")
	}
	
	if !strings.Contains(err.Error(), "heading not found") {
		t.Errorf("expected 'heading not found' error, got: %v", err)
	}
}

func TestGetContent_CaseInsensitive(t *testing.T) {
	markdown := `## Heading Two

Content here.

## Next`

	extractor := New(markdown)
	content, err := extractor.GetContent("## HEADING TWO")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := "Content here."
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_WithCodeBlocks(t *testing.T) {
	markdown := `## Code Section

Here is some code:

` + "```go" + `
func main() {
    fmt.Println("Hello")
}
` + "```" + `

End of section.

## Next Section`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Code Section")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `Here is some code:

` + "```go" + `
func main() {
    fmt.Println("Hello")
}
` + "```" + `

End of section.`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_WithLists(t *testing.T) {
	markdown := `## Features

- Feature 1
- Feature 2
  - Nested item
- Feature 3

## Installation`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Features")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `- Feature 1
- Feature 2
  - Nested item
- Feature 3`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_WithBlockquotes(t *testing.T) {
	markdown := `## Quote Section

> This is a quote.
> It spans multiple lines.
>
> And has paragraphs.

## Next`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Quote Section")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `> This is a quote.
> It spans multiple lines.
>
> And has paragraphs.`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_MultipleOccurrences(t *testing.T) {
	markdown := `## Section

First occurrence.

# Another

## Section

Second occurrence.`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Section")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	// Should return the first occurrence
	expected := "First occurrence."
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_TrailingWhitespace(t *testing.T) {
	markdown := `## Heading

Content with trailing whitespace.


`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Heading")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := "Content with trailing whitespace."
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_AllHeadingLevels(t *testing.T) {
	tests := []struct {
		level   int
		heading string
	}{
		{1, "# Level 1"},
		{2, "## Level 2"},
		{3, "### Level 3"},
		{4, "#### Level 4"},
		{5, "##### Level 5"},
		{6, "###### Level 6"},
	}
	
	for _, tt := range tests {
		markdown := tt.heading + `

Content at this level.

# Next`
		
		extractor := New(markdown)
		content, err := extractor.GetContent(tt.heading)
		
		if err != nil {
			t.Errorf("level %d: unexpected error: %v", tt.level, err)
			continue
		}
		
		expected := "Content at this level."
		
		if content != expected {
			t.Errorf("level %d: expected:\n%s\n\ngot:\n%s", tt.level, expected, content)
		}
	}
}

func TestGetContent_InvalidHeadingFormat(t *testing.T) {
	markdown := `## Valid Heading

Content.`

	extractor := New(markdown)
	_, err := extractor.GetContent("Invalid Heading")
	
	if err == nil {
		t.Fatal("expected error for invalid heading format, got nil")
	}
}

func TestGetContent_HeadingWithSpecialCharacters(t *testing.T) {
	markdown := `## Heading with "quotes" and symbols: !@#$

Content here.

## Next`

	extractor := New(markdown)
	content, err := extractor.GetContent(`## Heading with "quotes" and symbols: !@#$`)
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := "Content here."
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_WithHorizontalRules(t *testing.T) {
	markdown := `## Section

Content before rule.

---

Content after rule.

## Next`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Section")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `Content before rule.

---

Content after rule.`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_WithTables(t *testing.T) {
	markdown := `## Table Section

| Column 1 | Column 2 |
|----------|----------|
| Value 1  | Value 2  |
| Value 3  | Value 4  |

## Next`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Table Section")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `| Column 1 | Column 2 |
|----------|----------|
| Value 1  | Value 2  |
| Value 3  | Value 4  |`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestNewFromStream(t *testing.T) {
	markdown := `## Heading

Content from stream.

## Next`

	reader := strings.NewReader(markdown)
	scanner := bufio.NewScanner(reader)
	
	extractor := NewFromStream(scanner)
	content, err := extractor.GetContent("## Heading")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := "Content from stream."
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetAllHeadings(t *testing.T) {
	markdown := `# Title

Some intro text.

## Section 1

Content 1.

### Subsection 1.1

Content 1.1.

## Section 2

Content 2.

#### Deep subsection

Deep content.`

	extractor := New(markdown)
	headings := extractor.GetAllHeadings()
	
	expected := []string{
		"# Title",
		"## Section 1",
		"### Subsection 1.1",
		"## Section 2",
		"#### Deep subsection",
	}
	
	if len(headings) != len(expected) {
		t.Fatalf("expected %d headings, got %d", len(expected), len(headings))
	}
	
	for i, heading := range headings {
		if heading != expected[i] {
			t.Errorf("heading %d: expected %q, got %q", i, expected[i], heading)
		}
	}
}

func TestGetAllHeadings_Empty(t *testing.T) {
	markdown := `This is just text.
No headings here.
Just regular content.`

	extractor := New(markdown)
	headings := extractor.GetAllHeadings()
	
	if len(headings) != 0 {
		t.Errorf("expected no headings, got %d", len(headings))
	}
}

func TestGetContent_PreservesIndentation(t *testing.T) {
	markdown := `## Code Example

Normal text.

    Indented code block.
    Second line of code.

Back to normal.

## Next`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Code Example")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `Normal text.

    Indented code block.
    Second line of code.

Back to normal.`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_StopsAtHigherLevelHeading(t *testing.T) {
	markdown := `### Subsection

Content in subsection.

## Section

This should not be included.`

	extractor := New(markdown)
	content, err := extractor.GetContent("### Subsection")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := "Content in subsection."
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_ContinuesPastLowerLevelHeading(t *testing.T) {
	markdown := `## Section

Content before subsection.

### Subsection

Subsection content.

#### Deep subsection

Deep content.

More content still in Section.

## Next Section`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Section")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := `Content before subsection.

### Subsection

Subsection content.

#### Deep subsection

Deep content.

More content still in Section.`
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestGetContent_HeadingWithExtraSpaces(t *testing.T) {
	markdown := `##   Heading With Spaces   

Content.

## Next`

	extractor := New(markdown)
	content, err := extractor.GetContent("## Heading With Spaces")
	
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expected := "Content."
	
	if content != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, content)
	}
}

func TestParseHeading_Valid(t *testing.T) {
	tests := []struct {
		input string
		level int
		title string
	}{
		{"# Title", 1, "Title"},
		{"## Section", 2, "Section"},
		{"### Subsection", 3, "Subsection"},
		{"#### Level 4", 4, "Level 4"},
		{"##### Level 5", 5, "Level 5"},
		{"###### Level 6", 6, "Level 6"},
		{"##   Extra Spaces   ", 2, "Extra Spaces"},
	}
	
	for _, tt := range tests {
		level, title, err := parseHeading(tt.input)
		
		if err != nil {
			t.Errorf("input %q: unexpected error: %v", tt.input, err)
			continue
		}
		
		if level != tt.level {
			t.Errorf("input %q: expected level %d, got %d", tt.input, tt.level, level)
		}
		
		if title != tt.title {
			t.Errorf("input %q: expected title %q, got %q", tt.input, tt.title, title)
		}
	}
}

func TestParseHeading_Invalid(t *testing.T) {
	tests := []string{
		"Not a heading",
		"####### Too many hashes",
		"#NoSpace",
		"",
		"   ",
		"Regular text with # symbol",
	}
	
	for _, input := range tests {
		_, _, err := parseHeading(input)
		
		if err == nil {
			t.Errorf("input %q: expected error, got nil", input)
		}
	}
}

func BenchmarkGetContent(b *testing.B) {
	markdown := `# Main Title

## Section 1

Content of section 1 with some text.
Multiple lines here.
And even more lines.

### Subsection 1.1

Subsection content.

## Section 2

Content of section 2.

## Section 3

Content of section 3.`

	extractor := New(markdown)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = extractor.GetContent("## Section 2")
	}
}

func BenchmarkGetAllHeadings(b *testing.B) {
	markdown := strings.Repeat(`# Title

## Section

Content.

### Subsection

More content.

`, 10)

	extractor := New(markdown)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = extractor.GetAllHeadings()
	}
}
