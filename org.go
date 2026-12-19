package main

import (
	"regexp"
	"strings"
)

type orgRenderer struct{}

func (orgRenderer) RenderBadge(b badge) string {
	badgeURL := b.url + ".svg"
	if b.link != "" {
		return "[[" + b.link + "][" + badgeURL + "]]"
	}
	return "[[" + badgeURL + "]]"
}

func (orgRenderer) UpdateBadge(content string, label string, renderedBadge string) (string, bool) {
	prefix := badgeURLPrefixRegexp(label)
	badgeRegexes := []*regexp.Regexp{
		regexp.MustCompile(`\[\[[^\]\s]+\]\[` + prefix + `[^-][^\]]*\.svg\]\]`),
		regexp.MustCompile(`\[\[` + prefix + `[^-][^\]]*\.svg\]\]`),
	}
	for _, re := range badgeRegexes {
		if re.MatchString(content) {
			return re.ReplaceAllLiteralString(content, renderedBadge), true
		}
	}
	return content, false
}

var orgHeaderKeyword = regexp.MustCompile(`(?i)^\s*#\+[a-z0-9_-]+:`)

func (orgRenderer) InsertBadge(content string, renderedBadge string) string {
	lines := strings.Split(content, "\n")
	i := 0
	for i < len(lines) && (strings.TrimSpace(lines[i]) == "" || isOrgComment(lines[i])) {
		i++
	}
	if i < len(lines) && orgHeaderKeyword.MatchString(lines[i]) {
		j := i + 1
		for j < len(lines) && orgHeaderKeyword.MatchString(lines[j]) {
			j++
		}
		return insertBlockAfterLines(lines, j, renderedBadge)
	}
	return prependBlock(content, renderedBadge)
}

func isOrgComment(line string) bool {
	trimmed := strings.TrimSpace(line)
	return trimmed == "#" || strings.HasPrefix(trimmed, "# ")
}
