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
	badgeURL := badgeURLPrefixRegexp(label) + `[^-][^)]*`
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

func (markdownRenderer) InsertBadge(content string, renderedBadge string) string {
	lines := strings.Split(content, "\n")
	lines = append(lines, "")
	copy(lines[2:], lines[1:])
	lines[1] = renderedBadge
	return strings.Join(lines, "\n")
}
