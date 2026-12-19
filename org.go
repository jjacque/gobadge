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

func (orgRenderer) InsertBadge(content string, renderedBadge string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "#+title:") {
			return insertBlockAfterLines(lines, i+1, renderedBadge)
		}
	}
	return prependBlock(content, renderedBadge)
}
