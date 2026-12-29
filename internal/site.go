package internal

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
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

		rel, err := filepath.Rel(folder, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		if slices.Contains(conf.Ignore, filepath.Base(p)) || slices.Contains(conf.Ignore, rel) {
			return nil
		}

		bb, err := os.ReadFile(p)
		if err != nil {
			return err
		}

		doc, err := NewDocument(rel, bb)
		if err != nil {
			return fmt.Errorf("error parsing %v: %w", rel, err)
		}

		return site.Add(rel, doc)
	})

	// Adding indexes to the sections
	for i, v := range site.Sections {
		metaFile := filepath.Join(folder, filepath.FromSlash(v.path), "_meta.md")

		bb, err := os.ReadFile(metaFile)
		if err == nil {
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

	// Sort site sections by index, preserving walk order for ties
	sort.Stable(site.Sections)

	// Sort documents, preserving walk order for ties, and rebind section pointers
	for i := range site.Sections {
		sort.Stable(site.Sections[i].Documents)
		for j := range site.Sections[i].Documents {
			site.Sections[i].Documents[j].section = &site.Sections[i]
		}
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

	for i := range s.Sections {
		if s.Sections[i].path != dir {
			continue
		}

		doc.section = &s.Sections[i]
		s.Sections[i].Documents = append(s.Sections[i].Documents, doc)
		return nil
	}

	sec := section{
		Name: secName,
		path: dir,
	}

	sec.Documents = append(sec.Documents, doc)
	s.Sections = append(s.Sections, sec)
	for i := range s.Sections {
		for j := range s.Sections[i].Documents {
			s.Sections[i].Documents[j].section = &s.Sections[i]
		}
	}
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
