package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type badge struct {
	label    string
	coverage string
	color    string
	link     string
	url      string
}

func newBadge(label string, coverage string, color string, link string) badge {
	return badge{
		label:    label,
		coverage: coverage,
		color:    color,
		link:     link,
		url: "https://img.shields.io/badge/" +
			encodeBadgePart(label) + "-" +
			encodeBadgePart(coverage) + "-" + color,
	}
}

// encodeBadgePart escapes a shields.io static badge path component so the
// dash separator between label, value and color stays unambiguous. Shields
// uses doubled dashes for a literal dash.
func encodeBadgePart(value string) string {
	return url.QueryEscape(strings.ReplaceAll(value, "-", "--"))
}

// badgeURLPrefixRegexp matches the start of a shields.io static badge URL for
// the given label, up to the separator before its value.
func badgeURLPrefixRegexp(label string) string {
	return regexp.QuoteMeta("https://img.shields.io/badge/" + encodeBadgePart(label) + "-")
}

// badgeURLRegexp matches a complete shields.io static badge URL for the given
// label, honoring doubled dashes in the value and the separator before color.
func badgeURLRegexp(label string) string {
	return badgeURLPrefixRegexp(label) + `(?:--|[^-\s)\]])+-\w+`
}

// markupRenderer knows how to embed and update a badge in one markup format.
type markupRenderer interface {
	RenderBadge(b badge) string
	UpdateBadge(content string, label string, renderedBadge string) (string, bool)
	InsertBadge(content string, renderedBadge string) string
}

var renderers = map[string]markupRenderer{
	"markdown": markdownRenderer{},
	"rst":      rstRenderer{},
	"asciidoc": asciidocRenderer{},
	"adoc":     asciidocRenderer{},
	"asc":      asciidocRenderer{},
	"org":      orgRenderer{},
}

var formatByExtension = map[string]string{
	".md":       "markdown",
	".markdown": "markdown",
	".mdown":    "markdown",
	".mkdn":     "markdown",
	".rst":      "rst",
	".asciidoc": "asciidoc",
	".adoc":     "asciidoc",
	".asc":      "asciidoc",
	".org":      "org",
}

func resolveRenderer(target string, requestedFormat string) (markupRenderer, error) {
	format := strings.ToLower(strings.TrimSpace(requestedFormat))
	if format == "" || format == "auto" {
		format = formatByExtension[strings.ToLower(filepath.Ext(target))]
		if format == "" {
			format = "markdown"
		}
	}

	renderer, ok := renderers[format]
	if !ok {
		return nil, fmt.Errorf("unsupported markup format %q", requestedFormat)
	}
	return renderer, nil
}

func updateMarkup(target string, coverage string, label string, color string, link string, renderer markupRenderer) error {
	input, err := os.ReadFile(target)
	if err != nil {
		fmt.Println("\033[1;31mGoBadge: Error while reading the target file\033[0m")
		return err
	}

	renderedBadge := renderer.RenderBadge(newBadge(label, coverage, color, link))
	output, found := renderer.UpdateBadge(string(input), label, renderedBadge)
	if !found {
		output = renderer.InsertBadge(string(input), renderedBadge)
	}

	err = os.WriteFile(target, []byte(output), 0644)
	if err != nil {
		fmt.Println("\033[1;31mGoBadge: Error while updating the target file\033[0m")
		return err
	}

	return nil
}

// insertBlockAfterLines inserts block after lines[:after], separated by blank
// lines and collapsing blank lines that directly followed the insertion point.
func insertBlockAfterLines(lines []string, after int, block string) string {
	before := strings.Join(lines[:after], "\n")
	rest := lines[after:]
	for len(rest) > 0 && strings.TrimSpace(rest[0]) == "" {
		rest = rest[1:]
	}

	var out strings.Builder
	out.WriteString(before)
	if before != "" {
		out.WriteString("\n\n")
	}
	out.WriteString(block)
	if len(rest) > 0 {
		out.WriteString("\n\n")
		out.WriteString(strings.Join(rest, "\n"))
	} else {
		out.WriteString("\n")
	}
	return out.String()
}

// prependBlock inserts block at the top of content, separated by a blank line.
func prependBlock(content string, block string) string {
	if strings.TrimSpace(content) == "" {
		return block + "\n"
	}
	return block + "\n\n" + content
}
