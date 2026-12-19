package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAsciiDocRenderBadge(t *testing.T) {
	renderer := asciidocRenderer{}
	b := newBadge("Coverage", "42.5%", "yellow", "")
	assert.Equal(t,
		`image::https://img.shields.io/badge/Coverage-42.5%25-yellow["Coverage"]`,
		renderer.RenderBadge(b))

	b = newBadge("Coverage", "42.5%", "yellow", "https://example.com")
	assert.Equal(t,
		`image::https://img.shields.io/badge/Coverage-42.5%25-yellow["Coverage",link="https://example.com"]`,
		renderer.RenderBadge(b))

	// Commas and quotes must not split the attribute list.
	b = newBadge("Go, Coverage", "42.5%", "yellow", `https://example.com/?q="a,b"`)
	assert.Equal(t,
		`image::https://img.shields.io/badge/Go%2C+Coverage-42.5%25-yellow["Go, Coverage",link="https://example.com/?q=\"a,b\""]`,
		renderer.RenderBadge(b))
}

func TestAsciiDocInsertBadge(t *testing.T) {
	renderer := asciidocRenderer{}

	got := renderer.InsertBadge("= My Project\n\nDescription\n", "BADGE")
	assert.Equal(t, "= My Project\n\nBADGE\n\nDescription\n", got)

	got = renderer.InsertBadge("= My Project\nJohn Doe\n:toc:\n\nDescription\n", "BADGE")
	assert.Equal(t, "= My Project\nJohn Doe\n:toc:\n\nBADGE\n\nDescription\n", got)

	// Line comments may appear inside the document header.
	got = renderer.InsertBadge("= My Project\n// comment\nJohn Doe\n\nDescription\n", "BADGE")
	assert.Equal(t, "= My Project\n// comment\nJohn Doe\n\nBADGE\n\nDescription\n", got)

	// Leading comments and attributes before the title are part of the header.
	got = renderer.InsertBadge("// leading comment\n= My Project\n\nDescription\n", "BADGE")
	assert.Equal(t, "// leading comment\n= My Project\n\nBADGE\n\nDescription\n", got)

	got = renderer.InsertBadge(":toc:\n= My Project\n\nDescription\n", "BADGE")
	assert.Equal(t, ":toc:\n= My Project\n\nBADGE\n\nDescription\n", got)

	// A header may consist of attribute entries without a title.
	got = renderer.InsertBadge(":toc:\n\nDescription\n", "BADGE")
	assert.Equal(t, ":toc:\n\nBADGE\n\nDescription\n", got)

	// Block comments before the title are skipped when locating the header.
	got = renderer.InsertBadge("////\n= Not a title\n////\n= My Project\n\nDescription\n", "BADGE")
	assert.Equal(t, "////\n= Not a title\n////\n= My Project\n\nBADGE\n\nDescription\n", got)

	got = renderer.InsertBadge("Just text\n", "BADGE")
	assert.Equal(t, "BADGE\n\nJust text\n", got)
}

func TestAsciiDocUpdateBadge(t *testing.T) {
	renderer := asciidocRenderer{}
	content := "= My Project\n\n" +
		"image::https://img.shields.io/badge/Coverage-42.5%25-yellow[\"Coverage\",link=\"https://example.com\"]\n\n" +
		"Description\n"
	rendered := renderer.RenderBadge(newBadge("Coverage", "80%", "brightgreen", ""))

	got, found := renderer.UpdateBadge(content, "Coverage", rendered)
	assert.True(t, found)
	assert.Equal(t, "= My Project\n\n"+
		"image::https://img.shields.io/badge/Coverage-80%25-brightgreen[\"Coverage\"]\n\n"+
		"Description\n", got)

	// A badge with a longer label must not match.
	content = "= My Project\n\n" +
		"image::https://img.shields.io/badge/Coverage-Integration-42.5%25-yellow[\"Coverage-Integration\"]\n\n" +
		"Description\n"
	got, found = renderer.UpdateBadge(content, "Coverage", rendered)
	assert.False(t, found)
	assert.Equal(t, content, got)
}

func TestAsciiDocUpdateBadgeUnquotedAndNamed(t *testing.T) {
	renderer := asciidocRenderer{}
	rendered := renderer.RenderBadge(newBadge("Coverage", "80%", "brightgreen", ""))

	// Unquoted positional attribute.
	content := "= My Project\n\n" +
		"image::https://img.shields.io/badge/Coverage-42.5%25-yellow[Coverage]\n"
	got, found := renderer.UpdateBadge(content, "Coverage", rendered)
	assert.True(t, found)
	assert.Equal(t, "= My Project\n\n"+rendered+"\n", got)

	// Named alt attribute after another attribute.
	content = "= My Project\n\n" +
		"image::https://img.shields.io/badge/Coverage-42.5%25-yellow[link=\"https://example.com\",alt=Coverage]\n"
	got, found = renderer.UpdateBadge(content, "Coverage", rendered)
	assert.True(t, found)
	assert.Equal(t, "= My Project\n\n"+rendered+"\n", got)

	// Unquoted longer label must not match a shorter label.
	content = "= My Project\n\n" +
		"image::https://img.shields.io/badge/Coverage--Integration-42.5%25-yellow[Coverage-Integration]\n"
	got, found = renderer.UpdateBadge(content, "Coverage", rendered)
	assert.False(t, found)
	assert.Equal(t, content, got)
}

func TestAsciiDocGenerateBadge(t *testing.T) {
	target := "test.adoc"
	createFile(target, "= My Project\n\nDescription\n")
	err := generateBadge("unknown.out", target, &Params{"Coverage", Threshold{50, 70}, "", "75%", "", "auto"})
	assert.NoError(t, err)
	validateFileContent(t, target,
		"= My Project\n\n"+
			"image::https://img.shields.io/badge/Coverage-75%25-brightgreen[\"Coverage\"]\n\n"+
			"Description\n")
	deleteFile(target)
}
