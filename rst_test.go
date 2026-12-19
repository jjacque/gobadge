package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRSTRenderBadge(t *testing.T) {
	renderer := rstRenderer{}
	b := newBadge("Coverage", "42.5%", "yellow", "")
	assert.Equal(t,
		".. image:: https://img.shields.io/badge/Coverage-42.5%25-yellow\n   :alt: Coverage",
		renderer.RenderBadge(b))

	b = newBadge("Coverage", "42.5%", "yellow", "https://example.com")
	assert.Equal(t,
		".. image:: https://img.shields.io/badge/Coverage-42.5%25-yellow\n   :alt: Coverage\n   :target: https://example.com",
		renderer.RenderBadge(b))
}

func TestRSTInsertBadge(t *testing.T) {
	renderer := rstRenderer{}

	got := renderer.InsertBadge("My Project\n==========\n\nDescription\n", "BADGE")
	assert.Equal(t, "My Project\n==========\n\nBADGE\n\nDescription\n", got)

	got = renderer.InsertBadge("==========\nMy Project\n==========\n\nDescription\n", "BADGE")
	assert.Equal(t, "==========\nMy Project\n==========\n\nBADGE\n\nDescription\n", got)

	got = renderer.InsertBadge("Just text\n", "BADGE")
	assert.Equal(t, "BADGE\n\nJust text\n", got)
}

func TestRSTUpdateBadge(t *testing.T) {
	renderer := rstRenderer{}
	content := "My Project\n==========\n\n" +
		".. image:: https://img.shields.io/badge/Coverage-42.5%25-yellow\n" +
		"   :alt: Coverage\n" +
		"   :target: https://example.com\n\n" +
		"Description\n"
	rendered := renderer.RenderBadge(newBadge("Coverage", "80%", "brightgreen", ""))

	got, found := renderer.UpdateBadge(content, "Coverage", rendered)
	assert.True(t, found)
	assert.Equal(t, "My Project\n==========\n\n"+
		".. image:: https://img.shields.io/badge/Coverage-80%25-brightgreen\n"+
		"   :alt: Coverage\n\n"+
		"Description\n", got)

	// A badge with a longer label must not match.
	content = "My Project\n==========\n\n" +
		".. image:: https://img.shields.io/badge/Coverage-Integration-42.5%25-yellow\n" +
		"   :alt: Coverage-Integration\n\n" +
		"Description\n"
	got, found = renderer.UpdateBadge(content, "Coverage", rendered)
	assert.False(t, found)
	assert.Equal(t, content, got)
}

func TestRSTGenerateBadge(t *testing.T) {
	target := "test.rst"
	createFile(target, "My Project\n==========\n\nDescription\n")
	err := generateBadge("unknown.out", target, &Params{"Coverage", Threshold{50, 70}, "", "75%", "", "auto"})
	assert.NoError(t, err)
	validateFileContent(t, target,
		"My Project\n==========\n\n"+
			".. image:: https://img.shields.io/badge/Coverage-75%25-brightgreen\n"+
			"   :alt: Coverage\n\n"+
			"Description\n")

	// explicit -format works regardless of extension
	err = generateBadge("unknown.out", target, &Params{"Coverage", Threshold{50, 70}, "", "20%", "", "rst"})
	assert.NoError(t, err)
	validateFileContent(t, target,
		"My Project\n==========\n\n"+
			".. image:: https://img.shields.io/badge/Coverage-20%25-red\n"+
			"   :alt: Coverage\n\n"+
			"Description\n")
	deleteFile(target)

	_, err = resolveRenderer(target, "unknown")
	assert.Error(t, err)
}
