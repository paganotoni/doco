package internal

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/yuin/goldmark/parser"
)

// Reads the folder and returns the parsed site with all the documents
// this site will be used to generate the static html files.
func NewSite(folder string, conf siteConfig) (*site, error) {
	site := &site{
		Sections: sections{},
	}

	err := filepath.Walk(folder, func(p string, d os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Ignore directories, files that don't have the .md extension
		// and files that start with an underscore.
		if d.IsDir() || filepath.Ext(p) != ".md" || strings.HasPrefix(filepath.Base(p), "_") {
			return nil
		}

		if slices.Contains(conf.Ignore, p) {
			return nil
		}

		f, err := os.Open(p)
		if err != nil {
			return err
		}

		bb, err := io.ReadAll(f)
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(folder, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		doc, err := NewDocument(rel, bb)
		if err != nil {
			return fmt.Errorf("error parsing %v: %w", rel, err)
		}

		return site.Add(rel, doc)
	})

	// Adding indexes to the sections
	for i, v := range site.Sections {
		metaFile := filepath.Join(folder, filepath.FromSlash(v.path), "_meta.md")

		f, err := os.Open(metaFile)
		if err == nil {
			bb, err := io.ReadAll(f)
			if err != nil {
				continue
			}

			// Parse the metadata and apply it to the document
			var buf bytes.Buffer
			context := parser.NewContext()
			if err := mparser.Convert(bb, &buf, parser.WithContext(context)); err != nil {
				continue
			}

			meta, err := parseMeta(bb)
			if err != nil {
				continue
			}

			// Folder names don't always make good titles, allow overriding them
			if title, ok := meta["title"].(string); ok && site.Sections[i].path != "." {
				site.Sections[i].Name = title
			}

			site.Sections[i].Collapsed, _ = meta["collapsed"].(bool)

			var ok bool
			site.Sections[i].index, ok = meta["index"].(int)
			if !ok {
				// 10 million to make sure it is the last one by default
				site.Sections[i].index = 10_000_000
			}
		}
	}

	// Sort site secitons by index
	sort.Sort(site.Sections)

	// Sort documents
	for i := range site.Sections {
		sort.Sort(site.Sections[i].Documents)
	}

	// Adding next and previous to documents
	docs := site.Documents()
	for i := range docs {
		if i != 0 {
			docs[i].prev = docs[i-1]
		}

		if i < len(docs)-1 {
			docs[i].next = docs[i+1]
		}
	}

	return site, err
}

// site represents the documentation site
// it contains all the sections and documents
// that are used to generate the static html files.
type site struct {
	Name string

	Sections sections
}

func (s *site) Documents() (docs []*document) {
	for j := range s.Sections {
		for i := range s.Sections[j].Documents {
			docs = append(docs, &s.Sections[j].Documents[i])
		}
	}

	return docs
}

func (s *site) String() string {
	pp := "Site: \n"
	for _, sec := range s.Sections {
		pp += "   Section: " + sec.String()
	}

	return pp
}

func (s *site) SearchData() []map[string]any {
	result := []map[string]any{}
	for _, sec := range s.Sections {
		for _, doc := range sec.Documents {
			result = append(result, map[string]any{
				"title":       doc.Title,
				"section":     sec.Name,
				"link":        doc.Link(),
				"markdown":    doc.MarkdownLink(),
				"description": doc.description,
				"content":     doc.Text(),
			})
		}
	}

	return result
}

func (s *site) Add(docPath string, doc document) error {
	docPath = filepath.ToSlash(strings.ReplaceAll(docPath, `\`, "/"))
	dir := path.Dir(docPath)

	// humanizing section name
	secName := path.Base(dir)
	secName = strings.ReplaceAll(secName, "-", " ")
	secName = strings.ReplaceAll(secName, "_", " ")
	secName = titleCase(secName)

	// Cover the root case by setting the section name to
	// an empty string
	if secName == "." {
		secName = ""
	}

	for i, v := range s.Sections {
		if v.Name != secName {
			continue
		}

		doc.section = &v
		v.Documents = append(v.Documents, doc)
		s.Sections[i] = v

		return nil
	}

	sec := section{
		Name: secName,
		path: dir,
	}

	doc.section = &sec
	sec.Documents = append(sec.Documents, doc)

	s.Sections = append(s.Sections, sec)
	return nil
}

// A section is a group of documents that are in the same folder.
// The section name is the folder name.
type section struct {
	Name  string
	path  string
	index int

	// Collapsed sections start closed in the sidebar
	Collapsed bool

	Documents documents
}

// Contains tells if the section has the document with the given link.
func (s section) Contains(link string) bool {
	return slices.ContainsFunc(s.Documents, func(d document) bool {
		return d.Link() == link
	})
}

func (s *section) String() string {
	pp := s.Name + "\n"
	for _, doc := range s.Documents {
		pp += "      " + doc.String() + "\n"
	}

	return pp
}

type sections []section

func (a sections) Len() int           { return len(a) }
func (a sections) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a sections) Less(i, j int) bool { return a[i].index < a[j].index }
