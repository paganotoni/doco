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

// Generates the static html files for the site
// and writes them to the destination folder.
func Generate(srcFolder, destination string, s *site, conf siteConfig) error {
	// Cleanup the folder
	err := os.RemoveAll(destination)
	if err != nil {
		return err
	}

	// Generate pages for each of the sections and documents inside them
	// and write them to the destination folder.
	for _, v := range s.Sections {
		err := os.MkdirAll(filepath.Join(destination, filepath.FromSlash(v.path)), os.ModePerm)
		if err != nil {
			return err
		}

		type docData struct {
			Config siteConfig
			Site   *site

			Title       string
			SectionName string
			Description string
			Keywords    string
			Link        string

			Markdown []byte
			Source   string
			Style    template.CSS
			JS       template.JS

			NextLink  string
			NextTitle string
			PrevLink  string
			PrevTitle string
		}

		for _, doc := range v.Documents {
			d := docData{
				Config: conf,
				Site:   s,
				Style:  style,
				JS:     docoJS,

				Title:       doc.Title,
				SectionName: v.Name,
				Markdown:    doc.markdown,
				Source:      "# " + doc.Title + "\n\n" + doc.Source(),
				Link:        doc.Link(),

				// Pages without their own values use the site ones
				Description: cmp.Or(doc.description, conf.Description),
				Keywords:    cmp.Or(doc.keywords, conf.Keywords),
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
		}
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
