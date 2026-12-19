package main

import (
	"regexp"
	"strings"
)

type asciidocRenderer struct{}

func (asciidocRenderer) RenderBadge(b badge) string {
	attributes := quoteAsciiDocAttrValue(b.label)
	if b.link != "" {
		attributes += ",link=" + quoteAsciiDocAttrValue(b.link)
	}
	return "image::" + b.url + "[" + attributes + "]"
}

func quoteAsciiDocAttrValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}

func escapeAsciiDocAttrValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	return strings.ReplaceAll(value, `"`, `\"`)
}

func (asciidocRenderer) UpdateBadge(content string, label string, renderedBadge string) (string, bool) {
	re := regexp.MustCompile(`(?m)^image::https://img\.shields\.io/badge/[^\s\[]+\["` +
		regexp.QuoteMeta(escapeAsciiDocAttrValue(label)) + `"(?:,[^\]]*)?\]`)
	if re.MatchString(content) {
		return re.ReplaceAllLiteralString(content, renderedBadge), true
	}
	return content, false
}

func (asciidocRenderer) InsertBadge(content string, renderedBadge string) string {
	lines := strings.Split(content, "\n")
	if end, ok := asciidocHeaderEnd(lines); ok {
		return insertBlockAfterLines(lines, end, renderedBadge)
	}
	return prependBlock(content, renderedBadge)
}

// asciidocHeaderEnd returns the index of the line after the document header
// (title, optional author/revision and attribute lines), if the document
// starts with a level-0 title.
func asciidocHeaderEnd(lines []string) (int, bool) {
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i >= len(lines) || !strings.HasPrefix(lines[i], "= ") {
		return 0, false
	}
	j := i + 1
	for j < len(lines) && strings.TrimSpace(lines[j]) != "" {
		trimmed := strings.TrimSpace(lines[j])
		if strings.HasPrefix(trimmed, "=") {
			break
		}
		j++
	}
	return j, true
}
