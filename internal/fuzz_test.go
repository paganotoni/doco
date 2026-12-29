package internal

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func FuzzParseMeta(f *testing.F) {
	f.Add([]byte(""))
	f.Add([]byte("---\ntitle: Hello\nindex: 1\n---\nBody\n"))
	f.Add([]byte("---\r\ntitle: Windows\r\n---\r\nBody\r\n"))
	f.Add([]byte("---\nname: OnlyFrontmatter\n---"))
	f.Add([]byte("Before\n\n---\n\nMiddle\n\n---\n\nAfter\n"))
	f.Add([]byte("---\ntitle: [broken\n---\n"))
	f.Add([]byte(completeConfig))
	f.Add([]byte(emptyConfig))
	f.Add([]byte(wrongMeta))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = parseMeta(data)
	})
}

func FuzzParseConfig(f *testing.F) {
	f.Add([]byte(""))
	f.Add([]byte(completeConfig))
	f.Add([]byte(emptyConfig))
	f.Add([]byte(wrongMeta))
	f.Add([]byte("---\nname: Acme\nurl: https://acme.test///\nllms: false\nignore:\n  - a.md\n  - 123\n---\n"))
	f.Add([]byte("---\nlogo: not-a-map\nquick_links: not-a-list\n---\n"))

	f.Fuzz(func(t *testing.T, data []byte) {
		conf, err := parseConfig(data)
		if err != nil {
			return
		}

		if conf.Name == "" {
			t.Error("expected non-empty default Name")
		}
		if conf.Description == "" {
			t.Error("expected non-empty default Description")
		}
		if conf.Keywords == "" {
			t.Error("expected non-empty default Keywords")
		}
		if conf.Copy == "" {
			t.Error("expected non-empty default Copy")
		}
		if len(conf.Ignore) == 0 {
			t.Error("expected non-empty default Ignore")
		}
		if strings.HasSuffix(conf.URL, "/") {
			t.Errorf("expected URL without trailing slash, got %q", conf.URL)
		}
	})
}

func FuzzDocumentAndRender(f *testing.F) {
	f.Add("index.md", []byte("# Home\n\nHello world.\n"))
	f.Add("getting_started.md", []byte("---\ntitle: Getting Started\ndescription: Quick guide\nindex: 1\n---\n\n## Install\n\n```sh\n$ go install\n```\n"))
	f.Add("windows.md", []byte("---\r\ntitle: Win\r\n---\r\nBody\r\n"))
	f.Add("hr.md", []byte("Before\n\n---\n\nMiddle\n\n---\n\nAfter\n"))
	f.Add("unsafe.md", []byte("<script>alert(1)</script>\n\n[x](javascript:alert(1))\n"))
	f.Add("table.md", []byte("| A | B |\n| :--- | ---: |\n| 1 | 2 |\n"))
	f.Add("foo-bar_123.md", []byte(""))

	f.Fuzz(func(t *testing.T, name string, content []byte) {
		doc, err := NewDocument(name, content)
		if err != nil {
			return
		}

		_ = doc.Source()
		_ = doc.Text()

		full := doc.FullMarkdown()
		if !strings.HasPrefix(full, "# "+doc.Title) {
			t.Errorf("FullMarkdown missing title heading: %q", full)
		}
		if !strings.HasSuffix(full, "\n") {
			t.Errorf("FullMarkdown missing trailing newline: %q", full)
		}

		rendered := strings.ToLower(string(htmlFromMarkdown(content)))
		if strings.Contains(rendered, "<script") {
			t.Errorf("rendered HTML contains script tag: %q", rendered)
		}
		if strings.Contains(rendered, `href="javascript:`) {
			t.Errorf("rendered HTML contains javascript link: %q", rendered)
		}
	})
}

func FuzzRenderPage(f *testing.F) {
	f.Add([]byte(completeConfig), []byte("# Home\n\nHello.\n"))
	f.Add([]byte("---\nname: Acme\ntheme:\n  color: \"#2d31a6\"\n---\n"), []byte("---\ntitle: A\n---\nBody\n"))
	f.Add([]byte("---\nname: Acme\ntheme:\n  color: \"red; } body { display:none\"\n---\n"), []byte("Body\n"))
	f.Add([]byte("---\nlogo:\n  src: \"javascript:alert(1)\"\n  link: \"javascript:alert(1)\"\n---\n"), []byte("Body\n"))

	f.Fuzz(func(t *testing.T, metaBytes, mdBytes []byte) {
		conf, err := parseConfig(metaBytes)
		if err != nil {
			return
		}
		doc, err := NewDocument("page.md", mdBytes)
		if err != nil {
			return
		}

		s := &site{}
		if err := s.Add("page.md", doc); err != nil {
			return
		}
		d := docData{
			Config:       conf,
			Site:         s,
			Title:        doc.Title,
			Description:  conf.Description,
			Keywords:     conf.Keywords,
			Link:         s.Documents()[0].Link(),
			MarkdownLink: s.Documents()[0].MarkdownLink(),
			Markdown:     doc.markdown,
			Source:       strings.TrimSuffix(doc.FullMarkdown(), "\n"),
		}

		var buf bytes.Buffer
		if err := pageTmpl.Execute(&buf, d); err != nil {
			t.Fatalf("pageTmpl.Execute failed: %v", err)
		}
		if !bytes.Contains(metaBytes, []byte("ZgotmplZ")) && !bytes.Contains(mdBytes, []byte("ZgotmplZ")) {
			if strings.Contains(buf.String(), "ZgotmplZ") {
				t.Errorf("rendered page contains ZgotmplZ for config:\n%s", metaBytes)
			}
		}
	})
}

func FuzzGenerateSite(f *testing.F) {
	f.Add(
		[]byte("---\nname: Acme\nurl: https://acme.test\ntheme:\n  color: \"#2d31a6\"\n---\n"),
		[]byte("---\ntitle: Guides\nindex: 1\n---\n"),
		[]byte("---\ntitle: Home\ndescription: Welcome\n---\n\n# Hello\n\nSome text.\n"),
		[]byte("---\ntitle: Setup\n---\n\n## Step 1\n\nRun `doco`.\n"),
	)
	f.Add(
		[]byte("---\nname: <script>alert(1)</script>\nurl: https://example.com/docs/\n---\n"),
		[]byte("---\ncollapsed: true\n---\n"),
		[]byte("Plain page without frontmatter.\n\n---\n\nSecond section.\n"),
		[]byte("---\ndescription: A & B < C\n---\n\n| A | B |\n|---|---|\n| 1 | 2 |\n"),
	)

	f.Fuzz(func(t *testing.T, rootMeta, secMeta, indexMD, pageMD []byte) {
		src := t.TempDir()
		dst := t.TempDir()

		for rel, data := range map[string][]byte{
			"_meta.md":        rootMeta,
			"index.md":        indexMD,
			"guides/_meta.md": secMeta,
			"guides/page.md":  pageMD,
			"assets/keep.txt": []byte("ok"),
		} {
			full := filepath.Join(src, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, data, 0o644); err != nil {
				t.Fatal(err)
			}
		}

		conf, err := ReadConfig(src)
		if err != nil {
			return
		}
		site, err := NewSite(src, conf)
		if err != nil {
			return
		}
		if err := Generate(src, dst, site, conf); err != nil {
			t.Fatalf("Generate failed on valid site: %v", err)
		}

		// index.json must always be valid JSON
		idxBytes, err := os.ReadFile(filepath.Join(dst, "index.json"))
		if err != nil {
			t.Fatalf("missing index.json: %v", err)
		}
		var idx []map[string]any
		if err := json.Unmarshal(idxBytes, &idx); err != nil {
			t.Fatalf("invalid index.json: %v", err)
		}

		// sitemap.xml must be valid XML when url is configured
		if conf.URL != "" {
			smBytes, err := os.ReadFile(filepath.Join(dst, "sitemap.xml"))
			if err != nil {
				t.Fatalf("missing sitemap.xml: %v", err)
			}
			var sm sitemapURLSet
			if err := xml.Unmarshal(smBytes, &sm); err != nil {
				t.Fatalf("invalid sitemap.xml: %v\n%s", err, smBytes)
			}
		}

		// Generated HTML must not contain ZgotmplZ
		hasLiteralSentinel := bytes.Contains(rootMeta, []byte("ZgotmplZ")) ||
			bytes.Contains(secMeta, []byte("ZgotmplZ")) ||
			bytes.Contains(indexMD, []byte("ZgotmplZ")) ||
			bytes.Contains(pageMD, []byte("ZgotmplZ"))
		for _, htmlFile := range []string{"index.html", "guides/page.html"} {
			body, err := os.ReadFile(filepath.Join(dst, filepath.FromSlash(htmlFile)))
			if err != nil {
				t.Fatalf("missing %s: %v", htmlFile, err)
			}
			if !hasLiteralSentinel && strings.Contains(string(body), "ZgotmplZ") {
				t.Errorf("%s contains ZgotmplZ (unsafe template value)", htmlFile)
			}
		}
	})
}
