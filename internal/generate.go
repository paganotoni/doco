package internal

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var (
	//go:embed assets/doco.css
	style template.CSS

	//go:embed assets/doco.js
	docoJS template.JS

	//go:embed page.html
	pageHTML string
	pageTmpl = template.Must(
		template.New("page").Funcs(template.FuncMap{
			"htmlFrom": htmlFromMarkdown,
		}).Parse(pageHTML),
	)

	// mparser is the markdown parser used to parse the content
	mparser = goldmark.New(
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(), // read note
			parser.WithASTTransformers(
				util.Prioritized(headingAnchorTransformer{}, 100),
			),
		),

		goldmark.WithExtensions(
			extension.GFM,
		),
	)
)

type docData struct {
	Config siteConfig
	Site   *site

	Title        string
	SectionName  string
	Description  string
	Keywords     string
	Link         string
	MarkdownLink string

	Markdown    []byte
	Source      string
	Style       template.CSS
	CustomStyle template.CSS
	JS          template.JS

	NextLink  string
	NextTitle string
	PrevLink  string
	PrevTitle string
}

// Generates the static html files for the site
// and writes them to the destination folder.
func Generate(srcFolder, destination string, s *site, conf siteConfig) error {
	// Cleanup the folder
	err := os.RemoveAll(destination)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(destination, os.ModePerm); err != nil {
		return err
	}

	var customStyle template.CSS
	if css, err := os.ReadFile(filepath.Join(srcFolder, "styles.css")); err == nil {
		customStyle = template.CSS(css)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("error reading styles.css: %w", err)
	}

	// Generate pages for each of the sections and documents inside them
	// and write them to the destination folder.
	for _, v := range s.Sections {
		err := os.MkdirAll(filepath.Join(destination, filepath.FromSlash(v.path)), os.ModePerm)
		if err != nil {
			return err
		}

		for _, doc := range v.Documents {
			d := docData{
				Config:      conf,
				Site:        s,
				Style:       style,
				CustomStyle: customStyle,
				JS:          docoJS,

				Title:       doc.Title,
				SectionName: v.Name,
				Markdown:    doc.markdown,
				Source:      strings.TrimSuffix(doc.FullMarkdown(), "\n"),
				Link:        doc.Link(),

				// Pages without their own values use the site ones
				Description: cmp.Or(doc.description, conf.Description),
				Keywords:    cmp.Or(doc.keywords, conf.Keywords),
			}

			if !conf.DisableLLMs {
				d.MarkdownLink = doc.MarkdownLink()
			}

			if doc.next != nil {
				d.NextLink = doc.next.Link()
				d.NextTitle = doc.next.Title
			}

			if doc.prev != nil {
				d.PrevLink = doc.prev.Link()
				d.PrevTitle = doc.prev.Title
			}

			bb := bytes.NewBuffer([]byte{})
			err = pageTmpl.Execute(bb, d)
			if err != nil {
				return err
			}

			f := filepath.Join(destination, filepath.FromSlash(doc.FileName()))
			err = os.WriteFile(f, bb.Bytes(), 0o644)
			if err != nil {
				return err
			}

			if !conf.DisableLLMs {
				mdPath := filepath.Join(destination, filepath.FromSlash(doc.MarkdownLink()))
				if err := os.WriteFile(mdPath, []byte(doc.FullMarkdown()), 0o644); err != nil {
					return err
				}
			}
		}
	}

	if !conf.DisableLLMs {
		if err := generateLLMs(destination, s, conf); err != nil {
			return fmt.Errorf("error generating llms files: %w", err)
		}
	}

	if err := generateSitemap(destination, s, conf); err != nil {
		return fmt.Errorf("error generating sitemap: %w", err)
	}

	if err := generateNotFound(srcFolder, destination, s, conf, customStyle); err != nil {
		return fmt.Errorf("error generating 404 page: %w", err)
	}

	// Copy assets folder to the destination folder.
	err = copyDir(filepath.Join(srcFolder, "assets"), filepath.Join(destination, "assets"))
	if err != nil {
		return fmt.Errorf("error copying assets: %w", err)
	}

	err = writeBundled(destination, conf)
	if err != nil {
		return fmt.Errorf("error writing doco assets: %w", err)
	}

	// Generating the site index file to be used by the search.
	f, err := os.Create(filepath.Join(destination, "index.json"))
	if err != nil {
		return fmt.Errorf("error generating search index: %w", err)
	}

	encoder := json.NewEncoder(f)
	err = encoder.Encode(s.SearchData())
	if err != nil {
		return fmt.Errorf("error generating search index: %w", err)
	}

	return nil
}

// generateNotFound writes a 404.html page to the destination folder unless one
// was already generated. A _404.md file in srcFolder overrides the default body.
func generateNotFound(srcFolder, destination string, s *site, conf siteConfig, customStyle template.CSS) error {
	target := filepath.Join(destination, "404.html")
	if _, err := os.Stat(target); err == nil {
		return nil
	}

	title := "Page not found"
	markdown := []byte("The page you are looking for does not exist.\n\n[Go back to the home page](/).\n")
	description := conf.Description
	keywords := conf.Keywords

	if content, err := os.ReadFile(filepath.Join(srcFolder, "_404.md")); err == nil {
		doc, err := NewDocument("_404.md", content)
		if err != nil {
			return err
		}
		meta, err := parseMeta(content)
		if err != nil {
			return err
		}
		if t, ok := meta["title"].(string); ok && t != "" {
			title = t
		}
		markdown = doc.markdown
		description = cmp.Or(doc.description, conf.Description)
		keywords = cmp.Or(doc.keywords, conf.Keywords)
	}

	notFoundConf := conf
	notFoundConf.DisableCopyPage = true
	notFoundConf.DisableTOC = true

	d := docData{
		Config:      notFoundConf,
		Site:        s,
		Style:       style,
		CustomStyle: customStyle,
		JS:          docoJS,
		Title:       title,
		Description: description,
		Keywords:    keywords,
		Markdown:    markdown,
	}

	var bb bytes.Buffer
	if err := pageTmpl.Execute(&bb, d); err != nil {
		return err
	}

	return os.WriteFile(target, bb.Bytes(), 0o644)
}

// copyDir copies a directory recursively from src to dst
// src and dst must be absolute paths. This is useful to copy the
// assets recursively.
func copyDir(src string, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		dstPath := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}

		srcFile, err := os.Open(path)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		dstFile, err := os.Create(dstPath)
		if err != nil {
			return err
		}
		defer dstFile.Close()

		_, err = io.Copy(dstFile, srcFile)
		if err != nil {
			return err
		}

		return os.Chmod(dstPath, info.Mode())
	})
}

// htmlFromMarkdown generates html from markdown
// this is useful for the content of the page
// to be generated.
func htmlFromMarkdown(m []byte) template.HTML {
	// Remove the front matter meta from the markdown
	content := string(m)
	content = strings.Replace(content, "---", "", 1)
	c := strings.Index(string(content), "---")
	if c != -1 {
		content = content[c+3:]
	}

	// Convert the markdown to html
	var buf bytes.Buffer
	if err := mparser.Convert([]byte(content), &buf); err != nil {
		return template.HTML("")
	}

	return template.HTML(buf.String())
}

// headingAnchorTransformer appends a "#" anchor link to every heading with an id.
type headingAnchorTransformer struct{}

func (headingAnchorTransformer) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}
		id, ok := h.AttributeString("id")
		if !ok {
			return ast.WalkSkipChildren, nil
		}
		idBytes, ok := id.([]byte)
		if !ok || len(idBytes) == 0 {
			return ast.WalkSkipChildren, nil
		}
		link := ast.NewLink()
		link.Destination = append([]byte("#"), idBytes...)
		link.Title = []byte("Link to this section")
		link.SetAttributeString("class", []byte("heading-anchor"))
		link.AppendChild(link, ast.NewString([]byte("#")))

		h.AppendChild(h, ast.NewString([]byte(" ")))
		h.AppendChild(h, link)
		return ast.WalkSkipChildren, nil
	})
}
