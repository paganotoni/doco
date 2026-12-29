package internal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLLMsAndMarkdownMirrors(t *testing.T) {
	meta := `---
name: Acme Docs
description: Documentation for Acme.
url: https://acme.test/
root_title: Overview
index: -1
---
`
	dst := generate(t, map[string]string{
		"_meta.md":        meta,
		"index.md":        "---\ntitle: Home\ndescription: Welcome to Acme.\nindex: 1\n---\n\nHello **world**.\n",
		"guides/_meta.md": "---\ntitle: Guides\nindex: 1\n---\n",
		"guides/setup.md": "---\ntitle: Setup\n---\n\nRun `acme init`.\n",
	})

	t.Run("markdown mirrors", func(t *testing.T) {
		indexMD := readFile(t, dst, "index.md")
		if want := "# Home\n\nHello **world**.\n"; indexMD != want {
			t.Errorf("expected index.md to be %q, got %q", want, indexMD)
		}

		setupMD := readFile(t, dst, "guides/setup.md")
		if want := "# Setup\n\nRun `acme init`.\n"; setupMD != want {
			t.Errorf("expected guides/setup.md to be %q, got %q", want, setupMD)
		}
	})

	t.Run("alternate link in HTML head", func(t *testing.T) {
		contains(t, readFile(t, dst, "index.html"), `<link rel="alternate" type="text/markdown" href="/index.md">`)
		contains(t, readFile(t, dst, "guides/setup.html"), `<link rel="alternate" type="text/markdown" href="/guides/setup.md">`)
		lacks(t, readFile(t, dst, "404.html"), `type="text/markdown"`)
	})

	t.Run("llms.txt", func(t *testing.T) {
		got := readFile(t, dst, "llms.txt")
		want := strings.Join([]string{
			"# Acme Docs",
			"",
			"> Documentation for Acme.",
			"",
			"## Overview",
			"",
			"- [Home](https://acme.test/index.md): Welcome to Acme.",
			"",
			"## Guides",
			"",
			"- [Setup](https://acme.test/guides/setup.md)",
			"",
		}, "\n")
		if got != want {
			t.Errorf("unexpected llms.txt:\ngot:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("llms-full.txt", func(t *testing.T) {
		got := readFile(t, dst, "llms-full.txt")
		contains(t, got,
			"# Acme Docs",
			"> Documentation for Acme.",
			"Source: https://acme.test/index.md",
			"# Home\n\nHello **world**.",
			"Source: https://acme.test/guides/setup.md",
			"# Setup\n\nRun `acme init`.",
		)
		if strings.Index(got, "# Home") > strings.Index(got, "# Setup") {
			t.Error("expected llms-full.txt to follow navigation order")
		}
	})

	t.Run("sitemap.xml", func(t *testing.T) {
		got := readFile(t, dst, "sitemap.xml")
		contains(t, got,
			`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`,
			`<loc>https://acme.test/</loc>`,
			`<loc>https://acme.test/guides/setup.html</loc>`,
		)
	})

	t.Run("search index includes markdown link and description", func(t *testing.T) {
		var index []map[string]string
		if err := json.Unmarshal([]byte(readFile(t, dst, "index.json")), &index); err != nil {
			t.Fatal(err)
		}
		if len(index) != 2 {
			t.Fatalf("expected 2 entries, got %d", len(index))
		}
		if index[0]["markdown"] != "index.md" || index[0]["description"] != "Welcome to Acme." {
			t.Errorf("unexpected first index entry: %#v", index[0])
		}
		if index[1]["markdown"] != "guides/setup.md" {
			t.Errorf("unexpected second index entry: %#v", index[1])
		}
	})
}

func TestLLMsWithoutBaseURL(t *testing.T) {
	dst := generate(t, map[string]string{
		"_meta.md": "---\nname: Local\ndescription: Local docs\n---\n",
		"index.md": "Hi",
	})

	contains(t, readFile(t, dst, "llms.txt"),
		"## Documentation",
		"- [Index](/index.md)",
	)

	if _, err := os.Stat(filepath.Join(dst, "sitemap.xml")); !os.IsNotExist(err) {
		t.Error("expected sitemap.xml to be omitted when url is not configured")
	}
}

func TestLLMsDisabled(t *testing.T) {
	dst := generate(t, map[string]string{
		"_meta.md": "---\nname: Quiet\nllms: false\n---\n",
		"index.md": "Hi",
	})

	for _, file := range []string{"index.md", "llms.txt", "llms-full.txt"} {
		if _, err := os.Stat(filepath.Join(dst, file)); !os.IsNotExist(err) {
			t.Errorf("expected %s not to be generated when llms is false", file)
		}
	}
	lacks(t, readFile(t, dst, "index.html"), `type="text/markdown"`)
}
