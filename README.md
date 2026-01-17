# mdextract

A Go module for extracting content under specific headings from markdown documents.

## Features

- Extract content under any markdown heading (# through ######)
- Support for both string and stream input
- Case-insensitive heading matching
- Preserves formatting, code blocks, lists, and other markdown elements
- Stops extraction at next heading of same or higher level
- List all headings in a document

## Installation

```bash
go get github.com/subhash/mdextract
```

## Usage

### Basic Example

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/subhash/mdextract"
)

func main() {
    markdown := `# My Document

## Introduction

This is the introduction section.
It has multiple paragraphs.

## Features

- Feature 1
- Feature 2
- Feature 3

## Conclusion

Final thoughts here.`

    extractor := mdextract.New(markdown)
    
    // Extract content under "## Features"
    content, err := extractor.GetContent("## Features")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println(content)
    // Output:
    // - Feature 1
    // - Feature 2
    // - Feature 3
}
```

### Extract from Stream

```go
package main

import (
    "bufio"
    "fmt"
    "log"
    "os"
    
    "github.com/subhash/mdextract"
)

func main() {
    file, err := os.Open("document.md")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()
    
    scanner := bufio.NewScanner(file)
    extractor := mdextract.NewFromStream(scanner)
    
    content, err := extractor.GetContent("## Installation")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println(content)
}
```

### Get All Headings

```go
extractor := mdextract.New(markdown)
headings := extractor.GetAllHeadings()

for _, heading := range headings {
    fmt.Println(heading)
}
```

### Nested Headings

When extracting content under a heading, all lower-level headings are included until a heading of the same or higher level is encountered:

```go
markdown := `## Section 1

Content before subsection.

### Subsection 1.1

Subsection content.

### Subsection 1.2

More subsection content.

## Section 2

Different section.`

extractor := mdextract.New(markdown)
content, _ := extractor.GetContent("## Section 1")

fmt.Println(content)
// Output:
// Content before subsection.
// 
// ### Subsection 1.1
// 
// Subsection content.
// 
// ### Subsection 1.2
// 
// More subsection content.
```

## API

### `New(markdown string) *Extractor`

Creates a new Extractor from a markdown string.

### `NewFromStream(scanner *bufio.Scanner) *Extractor`

Creates a new Extractor from a buffered scanner (useful for reading from files or streams).

### `GetContent(heading string) (string, error)`

Extracts content under a specific heading until the next heading of the same or higher level.

- `heading`: The heading to search for (e.g., "## Section Name")
- Returns: The content without the heading itself, or an error if the heading is not found
- Heading matching is case-insensitive
- Content extraction stops at the next heading of equal or higher level

### `GetAllHeadings() []string`

Returns all headings found in the document.

## Testing

Run the test suite:

```bash
go test
```

Run with verbose output:

```bash
go test -v
```

Run benchmarks:

```bash
go test -bench=.
```

## License

MIT
