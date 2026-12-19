package main

import (
	"fmt"
	"regexp"
	"strings"
)

type markdownRenderer struct{}

func (markdownRenderer) RenderBadge(b badge) string {
	if b.link != "" {
		return "[![" + b.label + "](" + b.url + ")](" + b.link + ")"
	}
	return "![" + b.label + "](" + b.url + ")"
}

func (markdownRenderer) UpdateBadge(content string, label string, renderedBadge string) (string, bool) {
	escapedLabel := regexp.QuoteMeta(label)
	badgeURL := badgeURLRegexp(label) + `(?:[?#][^)\s]*)?`
	badgeRegexes := []*regexp.Regexp{
		regexp.MustCompile(fmt.Sprintf(`\[!\[%s\]\(%s\)\]\([^)]*\)`, escapedLabel, badgeURL)),
		regexp.MustCompile(fmt.Sprintf(`!\[%s\]\(%s\)`, escapedLabel, badgeURL)),
	}

	for _, re := range badgeRegexes {
		if re.MatchString(content) {
			return re.ReplaceAllLiteralString(content, renderedBadge), true
		}
	}
	return content, false
}

var markdownATXHeading = regexp.MustCompile(`^ {0,3}#{1,6}(?:[ \t]|$)`)

func (markdownRenderer) InsertBadge(content string, renderedBadge string) string {
	lines := strings.Split(content, "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i < len(lines) && markdownATXHeading.MatchString(lines[i]) {
		return strings.Join(insertLineAt(lines, i+1, renderedBadge), "\n")
	}
	if i+1 < len(lines) && strings.TrimSpace(lines[i]) != "" &&
		!isSetextUnderline(lines[i]) && isSetextUnderline(lines[i+1]) {
		return strings.Join(insertLineAt(lines, i+2, renderedBadge), "\n")
	}
	return prependBlock(content, renderedBadge)
}

func isSetextUnderline(line string) bool {
	s := strings.TrimSpace(line)
	if s == "" || (s[0] != '=' && s[0] != '-') {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}

func insertLineAt(lines []string, idx int, line string) []string {
	lines = append(lines, "")
	copy(lines[idx+1:], lines[idx:])
	lines[idx] = line
	return lines
}
