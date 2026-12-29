package internal

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// generateLLMs writes llms.txt and llms-full.txt at the root of destination
// so AI agents can discover and ingest the documentation without parsing HTML.
func generateLLMs(destination string, s *site, conf siteConfig) error {
	var index strings.Builder
	fmt.Fprintf(&index, "# %s\n", conf.Name)
	if conf.Description != "" {
		fmt.Fprintf(&index, "\n> %s\n", conf.Description)
	}

	for _, sec := range s.Sections {
		if len(sec.Documents) == 0 {
			continue
		}
		secTitle := sec.Name
		if secTitle == "" {
			secTitle = cmp.Or(conf.RootTitle, "Documentation")
		}
		fmt.Fprintf(&index, "\n## %s\n\n", secTitle)
		for _, doc := range sec.Documents {
			u := conf.pageURL(doc.MarkdownLink())
			if doc.description != "" {
				fmt.Fprintf(&index, "- [%s](%s): %s\n", doc.Title, u, doc.description)
			} else {
				fmt.Fprintf(&index, "- [%s](%s)\n", doc.Title, u)
			}
		}
	}

	if err := os.WriteFile(filepath.Join(destination, "llms.txt"), []byte(index.String()), 0o644); err != nil {
		return err
	}

	var full strings.Builder
	fmt.Fprintf(&full, "# %s\n", conf.Name)
	if conf.Description != "" {
		fmt.Fprintf(&full, "\n> %s\n", conf.Description)
	}
	for _, doc := range s.Documents() {
		fmt.Fprintf(&full, "\n---\n\nSource: %s\n\n%s", conf.pageURL(doc.MarkdownLink()), doc.FullMarkdown())
	}

	return os.WriteFile(filepath.Join(destination, "llms-full.txt"), []byte(full.String()), 0o644)
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc string `xml:"loc"`
}

// generateSitemap writes sitemap.xml at the root of destination when conf.URL is set.
func generateSitemap(destination string, s *site, conf siteConfig) error {
	if conf.URL == "" {
		return nil
	}

	set := sitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
	}
	for _, doc := range s.Documents() {
		rel := doc.Link()
		if rel == "index.html" {
			rel = ""
		}
		set.URLs = append(set.URLs, sitemapURL{Loc: conf.pageURL(rel)})
	}

	out, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return err
	}

	content := append([]byte(xml.Header), out...)
	content = append(content, '\n')
	return os.WriteFile(filepath.Join(destination, "sitemap.xml"), content, 0o644)
}
