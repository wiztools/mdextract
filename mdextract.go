package mdextract

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

// Extractor provides methods to extract content from markdown documents
type Extractor struct {
	content string
}

// New creates a new Extractor from a markdown string
func New(markdown string) *Extractor {
	return &Extractor{content: markdown}
}

// NewFromStream creates a new Extractor from a stream (io.Reader)
func NewFromStream(scanner *bufio.Scanner) *Extractor {
	var sb strings.Builder
	for scanner.Scan() {
		sb.WriteString(scanner.Text())
		sb.WriteString("\n")
	}
	return &Extractor{content: sb.String()}
}

// GetContent extracts content under a specific heading until the next heading of the same or higher level
// heading should be in the format "# Heading", "## Heading", etc.
// Returns the content without the heading itself, or an error if the heading is not found
func (e *Extractor) GetContent(heading string) (string, error) {
	level, title, err := parseHeading(heading)
	if err != nil {
		return "", err
	}

	lines := strings.Split(e.content, "\n")
	startIdx := -1
	
	// Find the heading
	for i, line := range lines {
		lineLevel, lineTitle, err := parseHeading(strings.TrimSpace(line))
		if err == nil && lineLevel == level && strings.EqualFold(strings.TrimSpace(lineTitle), strings.TrimSpace(title)) {
			startIdx = i + 1
			break
		}
	}

	if startIdx == -1 {
		return "", fmt.Errorf("heading not found: %s", heading)
	}

	// Extract content until next heading of same or higher level
	var contentLines []string
	for i := startIdx; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		lineLevel, _, err := parseHeading(line)
		if err == nil && lineLevel <= level {
			// Found next heading of same or higher level
			break
		}
		contentLines = append(contentLines, lines[i])
	}

	// Remove leading empty lines
	for len(contentLines) > 0 && strings.TrimSpace(contentLines[0]) == "" {
		contentLines = contentLines[1:]
	}

	// Remove trailing empty lines
	for len(contentLines) > 0 && strings.TrimSpace(contentLines[len(contentLines)-1]) == "" {
		contentLines = contentLines[:len(contentLines)-1]
	}

	return strings.Join(contentLines, "\n"), nil
}

// GetAllHeadings returns all headings in the document
func (e *Extractor) GetAllHeadings() []string {
	lines := strings.Split(e.content, "\n")
	var headings []string
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if _, _, err := parseHeading(line); err == nil {
			headings = append(headings, line)
		}
	}
	
	return headings
}

// parseHeading extracts the level and title from a heading string
// Returns (level, title, error) where level is 1 for #, 2 for ##, etc.
func parseHeading(line string) (int, string, error) {
	line = strings.TrimSpace(line)
	
	// Match ATX-style headings (# Heading)
	atxRegex := regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
	if matches := atxRegex.FindStringSubmatch(line); matches != nil {
		level := len(matches[1])
		title := strings.TrimSpace(matches[2])
		return level, title, nil
	}
	
	return 0, "", fmt.Errorf("not a valid heading")
}
