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
			url.QueryEscape(label) + "-" +
			url.QueryEscape(coverage) + "-" + color,
	}
}

// badgeURLPrefixRegexp matches the start of a shields.io static badge URL for
// the given label, up to the separator before its value.
func badgeURLPrefixRegexp(label string) string {
	return regexp.QuoteMeta("https://img.shields.io/badge/" + url.QueryEscape(label) + "-")
}

// markupRenderer knows how to embed and update a badge in one markup format.
type markupRenderer interface {
	RenderBadge(b badge) string
	UpdateBadge(content string, label string, renderedBadge string) (string, bool)
	InsertBadge(content string, renderedBadge string) string
}

var renderers = map[string]markupRenderer{
	"markdown": markdownRenderer{},
}

var formatByExtension = map[string]string{
	".md":       "markdown",
	".markdown": "markdown",
	".mdown":    "markdown",
	".mkdn":     "markdown",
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
