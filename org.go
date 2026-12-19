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
	badgeURL := badgeURLRegexp(label) + `\.svg`
	badgeRegexes := []*regexp.Regexp{
		regexp.MustCompile(`\[\[[^\]\s]+\]\[` + badgeURL + `\]\]`),
		regexp.MustCompile(`\[\[` + badgeURL + `\]\]`),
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
		last := i + 1
	scan:
		for j := i + 1; j < len(lines); j++ {
			switch {
			case orgHeaderKeyword.MatchString(lines[j]):
				last = j + 1
			case isOrgComment(lines[j]):
				last = j + 1
			case strings.TrimSpace(lines[j]) == "":
				// Blank lines may separate keywords in the header block.
			default:
				break scan
			}
		}
		return insertBlockAfterLines(lines, last, renderedBadge)
	}
	return prependBlock(content, renderedBadge)
}

func isOrgComment(line string) bool {
	trimmed := strings.TrimSpace(line)
	return trimmed == "#" || strings.HasPrefix(trimmed, "# ") || strings.HasPrefix(trimmed, "#\t")
}
