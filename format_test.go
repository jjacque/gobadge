package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUpdateMarkupPreservesCRLF(t *testing.T) {
	tests := []struct {
		name     string
		renderer markupRenderer
		initial  string
		link     string
		expected string
	}{
		{
			name:     "markdown insert",
			renderer: markdownRenderer{},
			initial:  "# Title\r\n\r\nBody\r\n",
			expected: "# Title\r\n" +
				"![Coverage](https://img.shields.io/badge/Coverage-80%25-brightgreen)\r\n\r\n" +
				"Body\r\n",
		},
		{
			name:     "markdown update",
			renderer: markdownRenderer{},
			initial:  "# Title\r\n\r\n![Coverage](https://img.shields.io/badge/Coverage-42.5%25-yellow)\r\n\r\nBody\r\n",
			expected: "# Title\r\n\r\n" +
				"![Coverage](https://img.shields.io/badge/Coverage-80%25-brightgreen)\r\n\r\n" +
				"Body\r\n",
		},
		{
			name:     "rst update",
			renderer: rstRenderer{},
			link:     "https://example.com",
			initial: "My Project\r\n==========\r\n\r\n" +
				".. image:: https://img.shields.io/badge/Coverage-42.5%25-yellow\r\n" +
				"   :alt: Coverage\r\n" +
				"   :target: https://example.com\r\n\r\n" +
				"Description\r\n",
			expected: "My Project\r\n==========\r\n\r\n" +
				".. image:: https://img.shields.io/badge/Coverage-80%25-brightgreen\r\n" +
				"   :alt: Coverage\r\n" +
				"   :target: https://example.com\r\n\r\n" +
				"Description\r\n",
		},
		{
			name:     "asciidoc insert",
			renderer: asciidocRenderer{},
			initial:  "= My Project\r\n\r\nDescription\r\n",
			expected: "= My Project\r\n\r\n" +
				"image::https://img.shields.io/badge/Coverage-80%25-brightgreen[\"Coverage\"]\r\n\r\n" +
				"Description\r\n",
		},
		{
			name:     "org update",
			renderer: orgRenderer{},
			initial:  "#+TITLE: My Project\r\n\r\n[[https://img.shields.io/badge/Coverage-42.5%25-yellow.svg]]\r\n\r\nDescription\r\n",
			expected: "#+TITLE: My Project\r\n\r\n[[https://img.shields.io/badge/Coverage-80%25-brightgreen.svg]]\r\n\r\nDescription\r\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "README")
			err := os.WriteFile(target, []byte(tc.initial), 0644)
			assert.NoError(t, err)

			err = updateMarkup(target, "80%", "Coverage", "brightgreen", tc.link, tc.renderer)
			assert.NoError(t, err)

			output, err := os.ReadFile(target)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, string(output))
		})
	}
}
