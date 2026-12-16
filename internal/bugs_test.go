package internal

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestHorizontalRuleKeepsContent(t *testing.T) {
	knownBug(t, "a page without front matter loses the text before its second ---")

	got := string(htmlFromMarkdown([]byte("Before\n\n---\n\nMiddle\n\n---\n\nAfter\n")))
	contains(t, got, "Before", "Middle", "After")
}

func TestFolderArgumentSpelling(t *testing.T) {
	knownBug(t, "a trailing slash in --folder breaks every link")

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
	knownBug(t, "README.md is compared with the full path, so it is published")

	s, _ := load(t, project(t, map[string]string{"a.md": "", "README.md": ""}))
	if got, want := outline(s), []string{": A"}; !slices.Equal(got, want) {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestFoldersWithTheSameName(t *testing.T) {
	knownBug(t, "folders with the same name are merged and get wrong links")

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
	knownBug(t, "front matter with CRLF line endings is not read")

	doc, err := NewDocument("a.md", []byte("---\r\ntitle: Windows\r\n---\r\nBody\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Title != "Windows" {
		t.Errorf("expected the title from the front matter, got %q", doc.Title)
	}
}

func TestManyPagesKeepTheirOrder(t *testing.T) {
	knownBug(t, "pages without an index are scrambled when there are many")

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
