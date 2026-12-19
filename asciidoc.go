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

var asciidocAttributeEntry = regexp.MustCompile(`^:!?[A-Za-z0-9_][A-Za-z0-9_-]*!?:`)

// asciidocHeaderEnd returns the index of the line after the document header
// (title, optional author/revision, attribute entries and comments), if the
// document starts with a header. AsciiDoc allows empty lines, comment lines
// and attribute entries before the level-0 title.
func asciidocHeaderEnd(lines []string) (int, bool) {
	i := 0
	inBlockComment := false
	for i < len(lines) {
		trimmed := strings.TrimSpace(lines[i])
		if inBlockComment {
			if isAsciiDocBlockCommentDelimiter(trimmed) {
				inBlockComment = false
			}
			i++
			continue
		}
		if trimmed == "" || isAsciiDocLineComment(trimmed) {
			i++
			continue
		}
		if isAsciiDocBlockCommentDelimiter(trimmed) {
			inBlockComment = true
			i++
			continue
		}
		break
	}
	if i >= len(lines) {
		return 0, false
	}
	isTitle := strings.HasPrefix(lines[i], "= ")
	isAttribute := asciidocAttributeEntry.MatchString(strings.TrimSpace(lines[i]))
	if !isTitle && !isAttribute {
		return 0, false
	}

	j := i + 1
	inBlockComment = false
	for j < len(lines) {
		trimmed := strings.TrimSpace(lines[j])
		if inBlockComment {
			if isAsciiDocBlockCommentDelimiter(trimmed) {
				inBlockComment = false
			}
			j++
			continue
		}
		if trimmed == "" {
			break
		}
		if isAsciiDocBlockCommentDelimiter(trimmed) {
			inBlockComment = true
			j++
			continue
		}
		if strings.HasPrefix(trimmed, "=") && !strings.HasPrefix(trimmed, "= ") {
			break
		}
		j++
	}
	return j, true
}

func isAsciiDocLineComment(trimmed string) bool {
	return strings.HasPrefix(trimmed, "//") && !isAsciiDocBlockCommentDelimiter(trimmed)
}

func isAsciiDocBlockCommentDelimiter(trimmed string) bool {
	return len(trimmed) >= 4 && strings.Trim(trimmed, "/") == ""
}
