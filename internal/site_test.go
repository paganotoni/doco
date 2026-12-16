package internal

import (
	"slices"
	"testing"
)

func page(title, index string) string {
	meta := "---\n"
	if title != "" {
		meta += "title: " + title + "\n"
	}
	if index != "" {
		meta += "index: " + index + "\n"
	}

	return meta + "---\nContent\n"
}

func TestNavigation(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name:  "pages are alphabetical without an index",
			files: map[string]string{"c.md": "", "a.md": "", "b.md": ""},
			want:  []string{": A, B, C"},
		},
		{
			name:  "pages are sorted by index, the rest go last",
			files: map[string]string{"a.md": "", "b.md": page("", "2"), "c.md": page("", "1")},
			want:  []string{": C, B, A"},
		},
		{
			name:  "titles come from the front matter or the file name",
			files: map[string]string{"getting_started.md": "", "built-with.md": "", "z.md": page("Custom", "")},
			want:  []string{": Built With, Getting Started, Custom"},
		},
		{
			name: "folders become sections named after them",
			files: map[string]string{
				"_meta.md": "---\nindex: -1\n---\n", "home.md": "",
				"the_cli/_meta.md": "---\nindex: 1\n---\n", "the_cli/init.md": "",
				"basics/_meta.md": "---\nindex: 0\n---\n", "basics/sidebar.md": "",
			},
			want: []string{": Home", "Basics: Sidebar", "The Cli: Init"},
		},
		{
			name: "a folder can set its title",
			files: map[string]string{
				"the_cli/_meta.md": "---\ntitle: The CLI\n---\n", "the_cli/init.md": "",
			},
			want: []string{"The CLI: Init"},
		},
		{
			name: "a folder without _meta.md counts as index 0",
			files: map[string]string{
				"_meta.md": "---\nindex: -1\n---\n", "home.md": "",
				"first/_meta.md": "---\nindex: 1\n---\n", "first/a.md": "",
				"plain/b.md":    "",
				"last/_meta.md": "---\nname: no index\n---\n", "last/c.md": "",
			},
			want: []string{": Home", "Plain: B", "First: A", "Last: C"},
		},
		{
			name:  "underscore and non markdown files are not pages",
			files: map[string]string{"a.md": "", "_draft.md": "", "notes.txt": ""},
			want:  []string{": A"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := load(t, project(t, c.files))
			if got := outline(s); !slices.Equal(got, c.want) {
				t.Errorf("expected %q, got %q", c.want, got)
			}
		})
	}
}

func TestPreviousAndNext(t *testing.T) {
	s, _ := load(t, project(t, map[string]string{
		"_meta.md": "---\nindex: -1\n---\n", "a.md": "", "b.md": "", "guides/c.md": "",
	}))

	docs := s.Documents()
	if len(docs) != 3 {
		t.Fatalf("expected 3 documents, got %d", len(docs))
	}
	if docs[0].prev != nil || docs[2].next != nil {
		t.Error("expected no links before the first or after the last page")
	}
	// The order continues across sections
	if docs[1].next.Link() != "guides/c.html" || docs[2].prev.Link() != "b.html" {
		t.Errorf("unexpected links %q and %q", docs[1].next.Link(), docs[2].prev.Link())
	}
}

func TestSearchData(t *testing.T) {
	s, _ := load(t, project(t, map[string]string{
		"guides/_meta.md": "---\ntitle: How to\n---\n",
		"guides/a.md":     "---\ntitle: First\n---\n\n# Head\n\n![an image](x.png) and `code`\n",
	}))

	data := s.SearchData()
	if len(data) != 1 {
		t.Fatalf("expected one entry, got %d", len(data))
	}
	for key, want := range map[string]string{
		"title": "First", "section": "How to", "link": "guides/a.html", "content": "Head an image and code",
	} {
		if data[0][key] != want {
			t.Errorf("expected %s to be %q, got %q", key, want, data[0][key])
		}
	}
}

func TestInvalidFrontMatter(t *testing.T) {
	src := project(t, map[string]string{"broken.md": "---\ntitle: [oops\n---\n"})
	if _, err := NewSite(src, siteConfig{}); err == nil {
		t.Error("expected an error")
	}

	src = project(t, map[string]string{"_meta.md": "---\nname: [oops\n---\n"})
	if _, err := ReadConfig(src); err == nil {
		t.Error("expected an error")
	}
}

func TestAddNormalizesWindowsPaths(t *testing.T) {
	s := &site{}
	doc, err := NewDocument("intro.md", []byte("# Intro\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Add(`guides\intro.md`, doc); err != nil {
		t.Fatal(err)
	}
	if got := s.Documents()[0].Link(); got != "guides/intro.html" {
		t.Errorf("expected link guides/intro.html, got %q", got)
	}
	if got := s.Sections[0].Name; got != "Guides" {
		t.Errorf("expected section Guides, got %q", got)
	}
}
