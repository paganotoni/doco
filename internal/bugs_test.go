package internal

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestHorizontalRuleKeepsContent(t *testing.T) {
	got := string(htmlFromMarkdown([]byte("Before\n\n---\n\nMiddle\n\n---\n\nAfter\n")))
	contains(t, got, "Before", "Middle", "After")
}

func TestFolderArgumentSpelling(t *testing.T) {
	src := project(t, map[string]string{"index.md": "Home"})
	for _, folder := range []string{src + string(filepath.Separator), src} {
		s, err := NewSite(folder, siteConfig{})
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Documents()[0].Link(); got != "index.html" {
			t.Errorf("folder %q: expected link index.html, got %q", folder, got)
		}
	}
}

func TestReadmeIsIgnored(t *testing.T) {
	s, _ := load(t, project(t, map[string]string{"a.md": "", "README.md": ""}))
	if got, want := outline(s), []string{": A"}; !slices.Equal(got, want) {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestCustomIgnoreConfig(t *testing.T) {
	s, _ := load(t, project(t, map[string]string{
		"_meta.md":        "---\nname: Test\nindex: -1\nignore:\n  - secret.md\n  - guides/draft.md\n---\n",
		"a.md":            "",
		"secret.md":       "",
		"guides/ok.md":    "",
		"guides/draft.md": "",
	}))
	if got, want := outline(s), []string{": A", "Guides: Ok"}; !slices.Equal(got, want) {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestFoldersWithTheSameName(t *testing.T) {
	s, _ := load(t, project(t, map[string]string{"api/guides/a.md": "", "web/guides/b.md": ""}))

	links := []string{}
	for _, doc := range s.Documents() {
		links = append(links, doc.Link())
	}
	slices.Sort(links)

	if want := []string{"api/guides/a.html", "web/guides/b.html"}; !slices.Equal(links, want) {
		t.Errorf("expected %q, got %q", want, links)
	}
}

func TestWindowsLineEndings(t *testing.T) {
	doc, err := NewDocument("a.md", []byte("---\r\ntitle: Windows\r\n---\r\nBody\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Title != "Windows" {
		t.Errorf("expected the title from the front matter, got %q", doc.Title)
	}
}

func TestManyPagesKeepTheirOrder(t *testing.T) {
	files, want := map[string]string{}, []string{}
	for i := range 40 {
		name := fmt.Sprintf("page%02d", i)
		files[name+".md"] = ""
		// Every third page has an index, placing it before the others
		if i%3 == 0 {
			files[name+".md"] = fmt.Sprintf("---\nindex: %d\n---\n", i)
			want = append(want, name+".html")
		}
	}
	for i := range 40 {
		if i%3 != 0 {
			want = append(want, fmt.Sprintf("page%02d.html", i))
		}
	}

	s, _ := load(t, project(t, files))
	got := []string{}
	for _, doc := range s.Documents() {
		got = append(got, doc.Link())
	}

	if !slices.Equal(got, want) {
		t.Errorf("expected %q, got %q", want, got)
	}
}
