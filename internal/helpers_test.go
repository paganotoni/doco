package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFiles creates the files, with paths relative to root.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// project is a docs folder with an assets folder and the given files.
func project(t *testing.T, files map[string]string) string {
	t.Helper()
	src := t.TempDir()
	writeFiles(t, src, map[string]string{"_meta.md": "---\nname: Test\n---\n", "assets/keep.txt": "keep"})
	writeFiles(t, src, files)

	return src
}

// load parses the docs folder the way the build command does.
func load(t *testing.T, src string) (*site, siteConfig) {
	t.Helper()
	conf, err := ReadConfig(src)
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewSite(src, conf)
	if err != nil {
		t.Fatal(err)
	}

	return s, conf
}

// generate builds the site and returns the destination folder.
func generate(t *testing.T, files map[string]string) string {
	t.Helper()
	src, dst := project(t, files), filepath.Join(t.TempDir(), "public")
	s, conf := load(t, src)
	if err := Generate(src, dst, s, conf); err != nil {
		t.Fatal(err)
	}

	return dst
}

func readFile(t *testing.T, path ...string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func contains(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("expected to find %q", want)
		}
	}
}

func lacks(t *testing.T, got string, unwanted ...string) {
	t.Helper()
	for _, value := range unwanted {
		if strings.Contains(got, value) {
			t.Errorf("expected not to find %q", value)
		}
	}
}

// outline describes the navigation as "Section: Title, Title".
func outline(s *site) []string {
	result := []string{}
	for _, section := range s.Sections {
		titles := []string{}
		for _, doc := range section.Documents {
			titles = append(titles, doc.Title)
		}
		result = append(result, section.Name+": "+strings.Join(titles, ", "))
	}

	return result
}

// knownBug skips a test describing behaviour that doesn't work yet. Run with
// DOCO_KNOWN_BUGS=1 to see the failures.
func knownBug(t *testing.T, reason string) {
	t.Helper()
	if os.Getenv("DOCO_KNOWN_BUGS") == "" {
		t.Skip("known bug: " + reason)
	}
}
