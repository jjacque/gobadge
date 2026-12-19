package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMarkdownUpdateBadgeRequiresMatchingLabel(t *testing.T) {
	renderer := markdownRenderer{}

	// Same alt text but a different badge URL label.
	content := "## A Title\n![Coverage](https://img.shields.io/badge/Build-80%25-green)\n"
	got, found := renderer.UpdateBadge(content, "Coverage", "NEW")
	assert.False(t, found)
	assert.Equal(t, content, got)

	// A longer label in the URL must not match either.
	content = "## A Title\n![Coverage](https://img.shields.io/badge/Coverage--Integration-80%25-green)\n"
	got, found = renderer.UpdateBadge(content, "Coverage", "NEW")
	assert.False(t, found)
	assert.Equal(t, content, got)

	// Matching alt text and URL label is replaced.
	content = "## A Title\n![Coverage](https://img.shields.io/badge/Coverage-42.5%25-yellow)\n"
	got, found = renderer.UpdateBadge(content, "Coverage", "NEW")
	assert.True(t, found)
	assert.Equal(t, "## A Title\nNEW\n", got)
}
