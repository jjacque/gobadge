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
	return `"` + escapeAsciiDocAttrValue(value) + `"`
}

func escapeAsciiDocAttrValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	return strings.ReplaceAll(value, `"`, `\"`)
}

const asciidocBadgePrefix = "image::https://img.shields.io/badge/"

func (asciidocRenderer) UpdateBadge(content string, label string, renderedBadge string) (string, bool) {
	lines := strings.Split(content, "\n")
	found := false
	for i, line := range lines {
		attributes, ok := asciidocImageAttributes(line)
		if !ok {
			continue
		}
		attrLabel, ok := asciidocAttributeLabel(attributes)
		if !ok || attrLabel != label {
			continue
		}
		lines[i] = renderedBadge
		found = true
	}
	if !found {
		return content, false
	}
	return strings.Join(lines, "\n"), true
}

// asciidocImageAttributes extracts the attribute list from a shields.io image
// block macro line, if the line is one.
func asciidocImageAttributes(line string) (string, bool) {
	line = strings.TrimRight(strings.TrimSuffix(line, "\r"), " \t")
	if !strings.HasPrefix(line, asciidocBadgePrefix) {
		return "", false
	}
	open := strings.IndexByte(line[len(asciidocBadgePrefix):], '[')
	if open <= 0 {
		return "", false
	}
	open += len(asciidocBadgePrefix)
	target := line[len(asciidocBadgePrefix):open]
	if strings.ContainsAny(target, " \t") {
		return "", false
	}
	if !strings.HasSuffix(line, "]") {
		return "", false
	}
	return line[open+1 : len(line)-1], true
}

// asciidocAttributeLabel returns the alt text from an AsciiDoc attribute list,
// accepting positional and named attributes, quoted or unquoted.
func asciidocAttributeLabel(attributes string) (string, bool) {
	for _, part := range splitAsciiDocAttributes(attributes) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if name, value, ok := splitAsciiDocNamedAttribute(part); ok {
			if strings.EqualFold(name, "alt") {
				return parseAsciiDocAttributeValue(value), true
			}
			continue
		}
		return parseAsciiDocAttributeValue(part), true
	}
	return "", false
}

func splitAsciiDocAttributes(attributes string) []string {
	var parts []string
	start := 0
	inQuote := false
	escaped := false
	for i := 0; i < len(attributes); i++ {
		c := attributes[i]
		if escaped {
			escaped = false
			continue
		}
		if inQuote {
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inQuote = false
			}
			continue
		}
		if c == '"' {
			inQuote = true
			continue
		}
		if c == ',' {
			parts = append(parts, attributes[start:i])
			start = i + 1
		}
	}
	return append(parts, attributes[start:])
}

func splitAsciiDocNamedAttribute(part string) (name string, value string, ok bool) {
	if strings.HasPrefix(part, `"`) || strings.HasPrefix(part, `'`) {
		return "", "", false
	}
	eq := strings.IndexByte(part, '=')
	if eq <= 0 {
		return "", "", false
	}
	name = strings.TrimSpace(part[:eq])
	if name == "" {
		return "", "", false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return "", "", false
		}
	}
	return name, strings.TrimSpace(part[eq+1:]), true
}

func parseAsciiDocAttributeValue(value string) string {
	value = strings.TrimSpace(value)
	if len(value) < 2 || (value[0] != '"' && value[0] != '\'') {
		return value
	}
	quote := value[0]
	var out strings.Builder
	escaped := false
	for i := 1; i < len(value); i++ {
		c := value[i]
		if escaped {
			out.WriteByte(c)
			escaped = false
			continue
		}
		if c == '\\' {
			escaped = true
			continue
		}
		if c == quote {
			return out.String()
		}
		out.WriteByte(c)
	}
	if escaped {
		out.WriteByte('\\')
	}
	return out.String()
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
