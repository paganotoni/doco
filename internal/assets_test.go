package internal

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// externalLoad matches what makes a browser load something from another host.
// Links that the reader clicks are fine.
var externalLoad = regexp.MustCompile(`(?i)(<(link|script|img|source|video|audio|iframe)\b[^>]*\s(href|src)=["']?(https?:)?//|url\(["']?(https?:)?//|@import\s+["'](https?:)?//|fetch\(["'](https?:)?//)`)

func TestGeneratedSiteIsSelfContained(t *testing.T) {
	for name, meta := range map[string]string{
		"defaults":    "---\nname: Test\n---\n",
		"quick links": "---\nquick_links:\n  - text: Repo\n    link: /\n    icon: code\n---\n",
	} {
		t.Run(name, func(t *testing.T) {
			src, dst := t.TempDir(), t.TempDir()
			for file, content := range map[string]string{"_meta.md": meta, "index.md": "Hello\n", "assets/a.txt": "a"} {
				target := filepath.Join(src, file)
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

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

			err = filepath.WalkDir(dst, func(path string, d fs.DirEntry, err error) error {
				ext := filepath.Ext(path)
				if err != nil || d.IsDir() || (ext != ".html" && ext != ".css" && ext != ".js") {
					return err
				}

				content, err := os.ReadFile(path)
				if found := externalLoad.Find(content); found != nil {
					t.Errorf("%s loads from another host: %s", path, found)
				}

				return err
			})
			if err != nil {
				t.Fatal(err)
			}

			// Every local file the page and stylesheets refer to must exist
			page, err := os.ReadFile(filepath.Join(dst, "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			for _, ref := range regexp.MustCompile(`(?:href|src)="/(assets/doco/[^"]+)"`).FindAllStringSubmatch(string(page), -1) {
				if _, err := os.Stat(filepath.Join(dst, ref[1])); err != nil {
					t.Errorf("missing %s", ref[1])
				}
			}

			sheets, err := filepath.Glob(filepath.Join(dst, bundledPath, "*.css"))
			if err != nil {
				t.Fatal(err)
			}
			for _, sheet := range sheets {
				css, err := os.ReadFile(sheet)
				if err != nil {
					t.Fatal(err)
				}
				for _, ref := range regexp.MustCompile(`url\(([^)]+)\)`).FindAllStringSubmatch(string(css), -1) {
					if _, err := os.Stat(filepath.Join(dst, bundledPath, ref[1])); err != nil {
						t.Errorf("missing %s", ref[1])
					}
				}
			}
		})
	}
}

func TestThirdPartyNotices(t *testing.T) {
	notices, err := os.ReadFile("../THIRD_PARTY_NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}

	licenses, err := filepath.Glob("assets/thirdparty/licenses/*.txt")
	if err != nil || len(licenses) == 0 {
		t.Fatal("no licenses found", err)
	}

	for _, file := range licenses {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Contains(notices, bytes.TrimSpace(text)) {
			t.Errorf("THIRD_PARTY_NOTICES.md is missing %s", file)
		}
	}
}
