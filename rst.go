package main

import (
	"regexp"
	"strings"
)

type rstRenderer struct{}

func (rstRenderer) RenderBadge(b badge) string {
	rendered := ".. image:: " + b.url + "\n   :alt: " + b.label
	if b.link != "" {
		rendered += "\n   :target: " + b.link
	}
	return rendered
}

func (rstRenderer) UpdateBadge(content string, label string, renderedBadge string) (string, bool) {
	re := regexp.MustCompile(`(?m)^\.\. image:: https://img\.shields\.io/badge/[^\s]+` +
		`(?:[ \t]*\r?\n[ \t]+:[^\r\n]+)*`)
	matches := re.FindAllStringIndex(content, -1)
	if len(matches) == 0 {
		return content, false
	}

	var out strings.Builder
	last := 0
	found := false
	for _, loc := range matches {
		block := content[loc[0]:loc[1]]
		if !rstBlockHasAltLabel(block, label) {
			continue
		}
		out.WriteString(content[last:loc[0]])
		out.WriteString(renderedBadge)
		last = loc[1]
		found = true
	}
	if !found {
		return content, false
	}
	out.WriteString(content[last:])
	return out.String(), true
}

func rstBlockHasAltLabel(block string, label string) bool {
	want := ":alt: " + label
	for _, line := range strings.Split(block, "\n")[1:] {
		if strings.TrimLeft(line, " \t") == want {
			return true
		}
	}
	return false
}

func (rstRenderer) InsertBadge(content string, renderedBadge string) string {
	lines := strings.Split(content, "\n")
	if end, ok := rstTitleEnd(lines); ok {
		return insertBlockAfterLines(lines, end, renderedBadge)
	}
	return prependBlock(content, renderedBadge)
}

// rstTitleEnd returns the index of the line after a document title, if the
// document starts with one. Both overline-and-underline and underline-only
// titles are recognized.
func rstTitleEnd(lines []string) (int, bool) {
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i >= len(lines) {
		return 0, false
	}

	// Overline, title, underline.
	if i+2 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
		overline := strings.TrimSpace(lines[i])
		underline := strings.TrimSpace(lines[i+2])
		if isRSTAdornment(overline) && isRSTAdornment(underline) &&
			overline[0] == underline[0] {
			return i + 3, true
		}
	}

	// Title, underline.
	if i+1 >= len(lines) || strings.TrimSpace(lines[i]) == "" {
		return 0, false
	}
	if !isRSTAdornment(lines[i+1]) {
		return 0, false
	}
	return i + 2, true
}

func isRSTAdornment(line string) bool {
	s := strings.TrimSpace(line)
	if s == "" {
		return false
	}
	const rstAdornmentChars = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
	if !strings.ContainsRune(rstAdornmentChars, rune(s[0])) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}
