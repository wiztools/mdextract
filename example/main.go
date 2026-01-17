package main

import (
	"fmt"
	"log"

	"github.com/wiztools/mdextract"
)

func main() {
	markdown := `# My Technical Document

## Overview

This document provides a comprehensive guide to using our API.
It includes examples and best practices.

## Getting Started

### Prerequisites

Before you begin, ensure you have:
- Go 1.20 or later
- An API key from our dashboard

### Installation

Install the package using go get:

` + "```bash" + `
go get github.com/example/api
` + "```" + `

## API Reference

### Authentication

All API requests require authentication using your API key.

` + "```go" + `
client := api.NewClient(apiKey)
` + "```" + `

### Making Requests

Use the client to make requests:

` + "```go" + `
response, err := client.Get("/users")
` + "```" + `

## Advanced Usage

For advanced scenarios, refer to the full documentation.

## Troubleshooting

### Common Issues

If you encounter errors, check:
1. Your API key is valid
2. Network connectivity is stable
3. Rate limits have not been exceeded

## License

MIT License - see LICENSE file for details.`

	extractor := mdextract.New(markdown)

	fmt.Println("=== All Headings in Document ===")
	headings := extractor.GetAllHeadings()
	for _, heading := range headings {
		fmt.Println(heading)
	}
	fmt.Println()

	fmt.Println("=== Content under '## Getting Started' ===")
	content, err := extractor.GetContent("## Getting Started")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(content)
	fmt.Println()

	fmt.Println("=== Content under '### Prerequisites' ===")
	content, err = extractor.GetContent("### Prerequisites")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(content)
	fmt.Println()

	fmt.Println("=== Content under '## API Reference' ===")
	content, err = extractor.GetContent("## API Reference")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(content)
	fmt.Println()

	fmt.Println("=== Content under '### Common Issues' ===")
	content, err = extractor.GetContent("### Common Issues")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(content)
}
