package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOrgRenderBadge(t *testing.T) {
	renderer := orgRenderer{}
	b := newBadge("Coverage", "42.5%", "yellow", "")
	assert.Equal(t,
		"[[https://img.shields.io/badge/Coverage-42.5%25-yellow.svg]]",
		renderer.RenderBadge(b))

	b = newBadge("Coverage", "42.5%", "yellow", "https://example.com")
	assert.Equal(t,
		"[[https://example.com][https://img.shields.io/badge/Coverage-42.5%25-yellow.svg]]",
		renderer.RenderBadge(b))

	// Literal dashes in the label are doubled so the separator stays unambiguous.
	b = newBadge("Coverage-Integration", "42.5%", "yellow", "")
	assert.Equal(t,
		"[[https://img.shields.io/badge/Coverage--Integration-42.5%25-yellow.svg]]",
		renderer.RenderBadge(b))
}

func TestOrgInsertBadge(t *testing.T) {
	renderer := orgRenderer{}

	got := renderer.InsertBadge("#+TITLE: My Project\n\nDescription\n", "BADGE")
	assert.Equal(t, "#+TITLE: My Project\n\nBADGE\n\nDescription\n", got)

	got = renderer.InsertBadge("#+title: My Project\nDescription\n", "BADGE")
	assert.Equal(t, "#+title: My Project\n\nBADGE\n\nDescription\n", got)

	got = renderer.InsertBadge("#+TITLE: My Project\n#+AUTHOR: Jane\n#+EMAIL: jane@example.com\n#+DATE: 2026-12-19\n\nDescription\n", "BADGE")
	assert.Equal(t, "#+TITLE: My Project\n#+AUTHOR: Jane\n#+EMAIL: jane@example.com\n#+DATE: 2026-12-19\n\nBADGE\n\nDescription\n", got)

	got = renderer.InsertBadge("# comment\n#+TITLE: My Project\n#+AUTHOR: Jane\n\nDescription\n", "BADGE")
	assert.Equal(t, "# comment\n#+TITLE: My Project\n#+AUTHOR: Jane\n\nBADGE\n\nDescription\n", got)

	// Comments and blank lines between keywords stay inside the header block.
	got = renderer.InsertBadge("#+TITLE: My Project\n# comment\n#+AUTHOR: Jane\n\nDescription\n", "BADGE")
	assert.Equal(t, "#+TITLE: My Project\n# comment\n#+AUTHOR: Jane\n\nBADGE\n\nDescription\n", got)

	got = renderer.InsertBadge("#+TITLE: My Project\n\n#+AUTHOR: Jane\n\nDescription\n", "BADGE")
	assert.Equal(t, "#+TITLE: My Project\n\n#+AUTHOR: Jane\n\nBADGE\n\nDescription\n", got)

	got = renderer.InsertBadge("Just text\n", "BADGE")
	assert.Equal(t, "BADGE\n\nJust text\n", got)
}

func TestOrgUpdateBadge(t *testing.T) {
	renderer := orgRenderer{}
	content := "#+TITLE: My Project\n\n" +
		"[[https://example.com][https://img.shields.io/badge/Coverage-42.5%25-yellow.svg]]\n\n" +
		"Description\n"
	rendered := renderer.RenderBadge(newBadge("Coverage", "80%", "brightgreen", ""))

	got, found := renderer.UpdateBadge(content, "Coverage", rendered)
	assert.True(t, found)
	assert.Equal(t, "#+TITLE: My Project\n\n"+
		"[[https://img.shields.io/badge/Coverage-80%25-brightgreen.svg]]\n\n"+
		"Description\n", got)

	// update a plain image link back to a linked badge
	rendered = renderer.RenderBadge(newBadge("Coverage", "42.5%", "yellow", "https://example.com"))
	got, found = renderer.UpdateBadge(got, "Coverage", rendered)
	assert.True(t, found)
	assert.Equal(t, "#+TITLE: My Project\n\n"+
		"[[https://example.com][https://img.shields.io/badge/Coverage-42.5%25-yellow.svg]]\n\n"+
		"Description\n", got)

	// A badge with a longer label must not match.
	content = "#+TITLE: My Project\n\n" +
		"[[https://img.shields.io/badge/Coverage--Integration-42.5%25-yellow.svg]]\n\n" +
		"Description\n"
	got, found = renderer.UpdateBadge(content, "Coverage", rendered)
	assert.False(t, found)
	assert.Equal(t, content, got)

	// A hyphenated label matches its own badge.
	rendered = renderer.RenderBadge(newBadge("Coverage-Integration", "80%", "brightgreen", ""))
	got, found = renderer.UpdateBadge(content, "Coverage-Integration", rendered)
	assert.True(t, found)
	assert.Equal(t, "#+TITLE: My Project\n\n"+
		"[[https://img.shields.io/badge/Coverage--Integration-80%25-brightgreen.svg]]\n\n"+
		"Description\n", got)

	// A value beginning with a literal dash matches its own badge.
	content = "#+TITLE: My Project\n\n" +
		"[[https://img.shields.io/badge/Coverage---1-yellow.svg]]\n\n" +
		"Description\n"
	rendered = renderer.RenderBadge(newBadge("Coverage", "-1", "red", ""))
	got, found = renderer.UpdateBadge(content, "Coverage", rendered)
	assert.True(t, found)
	assert.Equal(t, "#+TITLE: My Project\n\n"+
		"[[https://img.shields.io/badge/Coverage---1-red.svg]]\n\n"+
		"Description\n", got)
}

func TestOrgGenerateBadge(t *testing.T) {
	target := "test.org"
	createFile(target, "#+TITLE: My Project\n\nDescription\n")
	err := generateBadge("unknown.out", target, &Params{"Coverage", Threshold{50, 70}, "", "75%", "", "auto"})
	assert.NoError(t, err)
	validateFileContent(t, target,
		"#+TITLE: My Project\n\n"+
			"[[https://img.shields.io/badge/Coverage-75%25-brightgreen.svg]]\n\n"+
			"Description\n")
	deleteFile(target)
}
