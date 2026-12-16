package internal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMarkdownRendering(t *testing.T) {
	cases := []struct {
		name, markdown string
		want, unwanted []string
	}{
		{"front matter is removed", "---\ntitle: Secret\n---\nBody", []string{"<p>Body</p>"}, []string{"Secret"}},
		{"headings get ids and anchors", "## Some Title", []string{`<h2 id="some-title">Some Title <a href="#some-title" title="Link to this section" class="heading-anchor">#</a></h2>`}, nil},
		{"code keeps its language", "```sh\nls\n```", []string{`<code class="language-sh">`}, nil},
		{"strikethrough", "~~old~~", []string{"<del>old</del>"}, nil},
		{"task lists", "- [x] done", []string{`type="checkbox"`}, nil},
		{"automatic links", "see https://example.com", []string{`<a href="https://example.com">`}, nil},
		{"raw HTML is not rendered", "<video src=a></video>\n\n<script>alert(1)</script>", nil, []string{"<video", "<script"}},
		{"unsafe links are dropped", "[x](javascript:alert(1))", nil, []string{"javascript:"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := string(htmlFromMarkdown([]byte(c.markdown)))
			contains(t, got, c.want...)
			lacks(t, got, c.unwanted...)
		})
	}
}

func TestGeneratedFiles(t *testing.T) {
	dst := generate(t, map[string]string{
		"index.md": "Home", "guides/a.md": "A", "assets/img/pic.png": "png",
	})

	for _, file := range []string{"index.html", "guides/a.html", "index.json", "assets/keep.txt", "assets/img/pic.png", "assets/doco/fonts.css"} {
		if _, err := os.Stat(filepath.Join(dst, file)); err != nil {
			t.Errorf("expected %s: %v", file, err)
		}
	}

	var index []map[string]string
	if err := json.Unmarshal([]byte(readFile(t, dst, "index.json")), &index); err != nil {
		t.Fatal(err)
	}
	if len(index) != 2 {
		t.Errorf("expected 2 pages in the search index, got %d", len(index))
	}
}

func TestGenerateCleansDestination(t *testing.T) {
	src, dst := project(t, map[string]string{"a.md": "A"}), t.TempDir()
	writeFiles(t, dst, map[string]string{"old.html": "old"})

	s, conf := load(t, src)
	if err := Generate(src, dst, s, conf); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dst, "old.html")); !os.IsNotExist(err) {
		t.Error("expected files from a previous build to be removed")
	}
}

func TestGenerateNeedsAssetsFolder(t *testing.T) {
	src := t.TempDir()
	writeFiles(t, src, map[string]string{"_meta.md": "---\nname: x\n---\n", "a.md": "A"})

	s, conf := load(t, src)
	if err := Generate(src, t.TempDir(), s, conf); err == nil {
		t.Error("expected an error")
	}
}

func TestPageContents(t *testing.T) {
	meta := `---
name: Acme
description: Site words
favicon: /assets/icon.png
ogimage: /assets/og.png
copy: "© $YEAR Acme"
github: https://github.com/acme/acme
index: -1
logo:
  src: /assets/logo.png
  dark_src: /assets/dark.png
  link: https://acme.test
announcement:
  text: Big news
  link: /news.html
external_links:
  - text: Home
    link: /
  - text: Blog
    link: https://acme.test/blog
quick_links:
  - text: Repo
    link: https://example.test/repo
    icon: code
---
`
	dst := generate(t, map[string]string{
		"_meta.md":        meta,
		"first.md":        "---\ntitle: First <b>\nindex: 1\n---\nHello\n",
		"second.md":       "---\nindex: 2\n---\nWorld\n",
		"guides/_meta.md": "---\ncollapsed: true\n---\n",
		"guides/deep.md":  "Deep",
	})
	first := readFile(t, dst, "first.html")

	t.Run("head", func(t *testing.T) {
		contains(t, first,
			"<title>Acme - First &lt;b&gt;</title>",
			`name="description" content="Site words"`,
			`rel="icon" type="image/png" href="/assets/icon.png"`,
			`property="og:image" content="/assets/og.png"`,
		)
	})

	t.Run("top bar", func(t *testing.T) {
		contains(t, first,
			`href="https://acme.test/blog"`, `<a href="/" aria-current="true">Home</a>`,
			`href="/news.html">Big news</a>`, `href="https://github.com/acme/acme">GitHub</a>`,
		)
	})

	t.Run("logo", func(t *testing.T) {
		contains(t, first, `href="https://acme.test"`, `src="/assets/logo.png"`, `src="/assets/dark.png"`)
		lacks(t, first, "/assets/doco/logo.png")
	})

	t.Run("sidebar", func(t *testing.T) {
		contains(t, first,
			`href="https://example.test/repo"`, ">code</span>Repo",
			`href="/first.html" aria-current="page"`, `href="/guides/deep.html"`,
		)
		// The collapsed group opens when reading one of its pages
		lacks(t, first, `<details class="side-group" open>`)
		contains(t, readFile(t, dst, "guides/deep.html"), `<details class="side-group" open>`)
	})

	t.Run("content", func(t *testing.T) {
		contains(t, first,
			"<h1>First &lt;b&gt;</h1>", "<p>Hello</p>", "© $YEAR Acme",
			`<template id="page-source"># First &lt;b&gt;`,
		)
	})

	t.Run("previous and next", func(t *testing.T) {
		contains(t, first, `<a class="next" href="/second.html">`)
		lacks(t, first, "<small>Previous</small>")
		contains(t, readFile(t, dst, "second.html"), `<a href="/first.html"><small>Previous</small>`)
	})
}

func TestPageWithoutOptionalSettings(t *testing.T) {
	page := readFile(t, generate(t, map[string]string{"a.md": "A"}), "a.html")

	lacks(t, page, "og:image", `class="announcement"`, `class="cta"`, "icons.css", "--accent: #f", "<summary>")
	contains(t, page, "/assets/doco/logo.png", "https://github.com/paganotoni/doco")
}

func TestNotFoundPage(t *testing.T) {
	t.Run("default 404 page is generated and excluded from search", func(t *testing.T) {
		dst := generate(t, map[string]string{"index.md": "Home"})
		notFound := readFile(t, dst, "404.html")
		contains(t, notFound, "<h1>Page not found</h1>", `href="/"`)
		lacks(t, notFound, `id="copy-page"`, `class="toc"`)

		index := readFile(t, dst, "index.json")
		lacks(t, index, "404.html", "Page not found")
	})

	t.Run("custom _404.md overrides the default", func(t *testing.T) {
		dst := generate(t, map[string]string{
			"index.md": "Home",
			"_404.md":  "---\ntitle: Lost in space\n---\nNothing here.\n",
		})
		notFound := readFile(t, dst, "404.html")
		contains(t, notFound, "<h1>Lost in space</h1>", "<p>Nothing here.</p>")
		lacks(t, readFile(t, dst, "index.json"), "Lost in space")
	})
}

func TestAccessibilityLandmarks(t *testing.T) {
	page := readFile(t, generate(t, map[string]string{"index.md": "Home"}), "index.html")
	contains(t, page,
		`<a class="skip-link" href="#main-content">Skip to content</a>`,
		`<nav aria-label="Primary">`,
		`<aside class="side" id="sidebar" aria-label="Sidebar">`,
		`<main id="main-content" tabindex="-1">`,
		`aria-pressed="false"`,
		`aria-live="polite"`,
		`rel="noopener noreferrer"`,
	)
}

func TestCustomStyles(t *testing.T) {
	dst := generate(t, map[string]string{
		"index.md":   "Home",
		"styles.css": ":root { --bg: #fffef8; }\n#sidebar { border-right: 2px solid var(--line); }\n",
	})
	contains(t, readFile(t, dst, "index.html"), `--bg: #fffef8;`, `#sidebar { border-right: 2px solid var(--line); }`)
	contains(t, readFile(t, dst, "404.html"), `--bg: #fffef8;`)
}
