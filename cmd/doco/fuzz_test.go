package main

import (
	"path"
	"strings"
	"testing"
)

func FuzzAcceptsMarkdown(f *testing.F) {
	f.Add("")
	f.Add("text/markdown")
	f.Add("text/html")
	f.Add("text/markdown, text/html;q=0.8")
	f.Add("text/html, text/markdown;q=0.5")
	f.Add("text/html,application/xhtml+xml,*/*;q=0.8")
	f.Add("text/markdown;q=0")
	f.Add("text/markdown;q=abc")
	f.Add("text/markdown;q=-1, text/html;q=NaN")
	f.Add(";;;,,,")

	f.Fuzz(func(t *testing.T, accept string) {
		_ = acceptsMarkdown(accept)
	})
}

func FuzzPathHelpers(f *testing.F) {
	f.Add("/", "public", ".git")
	f.Add("/getting_started.html", "public", ".git")
	f.Add("/../secret.txt", "public", ".git")
	f.Add("public/a.html", "public", "node_modules")
	f.Add("public2/a.html", "public", ".git")
	f.Add("docs/.git/config", "docs/public", ".git")

	f.Fuzz(func(t *testing.T, rawPath, dir, folder string) {
		cleaned := path.Clean("/" + rawPath)
		if md, ok := markdownCandidate(cleaned); ok && !strings.HasSuffix(md, ".md") {
			t.Errorf("markdownCandidate(%q) = %q, expected .md suffix", cleaned, md)
		}

		_ = isFileInDirectory(rawPath, dir)
		_ = isInFolder(folder, rawPath)
	})
}
