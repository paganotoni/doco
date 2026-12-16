package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLayoutOptions(t *testing.T) {
	write := func(t *testing.T, path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	build := func(t *testing.T, meta string) string {
		t.Helper()
		src, dst := t.TempDir(), t.TempDir()
		write(t, filepath.Join(src, "_meta.md"), meta)
		write(t, filepath.Join(src, "index.md"), "---\ntitle: Home\n---\n\nSee [the guide](/a.html).\n")
		write(t, filepath.Join(src, "the_cli", "_meta.md"), "---\ntitle: The CLI\ncollapsed: true\n---\n")
		write(t, filepath.Join(src, "the_cli", "init.md"), "## Usage\n")
		write(t, filepath.Join(src, "assets", "a.txt"), "a")

		conf, err := ReadConfig(src)
		if err != nil {
			t.Fatal(err)
		}
		site, err := NewSite(src, conf)
		if err != nil {
			t.Fatal(err)
		}
		if err := Generate(src, dst, site, conf); err != nil {
			t.Fatal(err)
		}

		html, err := os.ReadFile(filepath.Join(dst, "index.html"))
		if err != nil {
			t.Fatal(err)
		}

		return string(html)
	}

	t.Run("defaults", func(t *testing.T) {
		got := build(t, "---\nname: Test\n---\n")
		for _, want := range []string{`id="copy-page"`, `id="toc-button"`, "<summary>The CLI</summary>"} {
			if !strings.Contains(got, want) {
				t.Errorf("expected page to contain %q", want)
			}
		}
		for _, unwanted := range []string{"tailwind", `class="cta"`, "ZgotmplZ"} {
			if strings.Contains(got, unwanted) {
				t.Errorf("expected page not to contain %q", unwanted)
			}
		}
	})

	t.Run("configured", func(t *testing.T) {
		got := build(t, "---\ncopy_page: false\ntoc: false\nroot_title: Start\ntheme:\n  color: \"#ff0000\"\ncta:\n  text: Install\n  link: /i.html\n---\n")
		for _, want := range []string{"--accent: #ff0000", `<a class="cta" href="/i.html">Install</a>`, "<summary>Start</summary>"} {
			if !strings.Contains(got, want) {
				t.Errorf("expected page to contain %q", want)
			}
		}
		for _, unwanted := range []string{`id="copy-page"`, `id="toc-button"`} {
			if strings.Contains(got, unwanted) {
				t.Errorf("expected page not to contain %q", unwanted)
			}
		}
	})
}

func TestPageMeta(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	files := map[string]string{
		"own.md":       "---\ndescription: Own words\nkeywords: own\n---\n",
		"inherited.md": "Hello\n",
		"assets/a.txt": "a",
	}
	for name, content := range files {
		path := filepath.Join(src, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	conf := siteConfig{Description: "Site words", Keywords: "site"}
	site, err := NewSite(src, conf)
	if err != nil {
		t.Fatal(err)
	}
	if err := Generate(src, dst, site, conf); err != nil {
		t.Fatal(err)
	}

	for page, want := range map[string][]string{
		"own.html":       {`name="description" content="Own words"`, `name="keywords" content="own"`},
		"inherited.html": {`name="description" content="Site words"`, `name="keywords" content="site"`},
	} {
		got, err := os.ReadFile(filepath.Join(dst, page))
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !strings.Contains(string(got), w) {
				t.Errorf("expected %s to contain %q", page, w)
			}
		}
	}
}

func TestDocumentText(t *testing.T) {
	doc := document{markdown: []byte("---\ntitle: A\n---\n\n## Run `doco`\n\n- [the guide](/a.html)\n")}
	if got, want := doc.Text(), "Run doco - the guide"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
