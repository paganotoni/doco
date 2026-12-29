package internal

import (
	"bytes"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/parser"
)

var (
	frontMatter   = regexp.MustCompile(`(?s)^\s*---\n.*?\n---(\n|$)`)
	markdownLink  = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	markdownMarks = regexp.MustCompile("(?m)^\\s*(#{1,6}|>)\\s|[*`]")
)

// NewDocument takes the path of a document and its content
// and returns a parsed document with the metadata applied.
func NewDocument(path string, content []byte) (document, error) {
	// Parse the metadata and apply it to the document
	var buf bytes.Buffer
	context := parser.NewContext()
	if err := mparser.Convert(content, &buf, parser.WithContext(context)); err != nil {
		return document{}, err
	}

	meta, err := parseMeta(content)
	if err != nil {
		return document{}, err
	}

	title, ok := meta["title"].(string)
	if !ok {
		// Humanizing the filename into a title
		title = strings.ReplaceAll(path, filepath.Ext(path), "") // Use filename as title
		title = filepath.Base(title)                             // remove the path
		title = strings.ReplaceAll(title, "-", " ")              // remove dashes
		title = strings.ReplaceAll(title, "_", " ")              // remove underscores
		title = titleCase(title)
	}

	index, ok := meta["index"].(int)
	if !ok {
		index = 10_000_000
	}

	description, ok := meta["description"].(string)
	if !ok {
		// Use filename as title
		description = ""
	}

	keywords, ok := meta["keywords"].(string)
	if !ok {
		keywords = ""
	}

	doc := document{
		filename: filepath.Base(path),

		index:       index,
		Title:       title,
		description: description,
		keywords:    keywords,
		markdown:    content,
	}

	return doc, nil
}

// document represents a single markdown document in the site
// it contains the metadata and the content of the document.
type document struct {
	filename    string
	Title       string
	index       int
	description string
	keywords    string

	// content
	markdown []byte
	section  *section

	prev *document
	next *document
}

func (doc document) String() string {
	return fmt.Sprintf(
		"Document: %s",
		strings.Join([]string{strings.TrimSpace(doc.section.Name), doc.Title}, " - "),
	)
}

// Source is the markdown of the document without its front matter.
func (doc document) Source() string {
	return strings.TrimSpace(frontMatter.ReplaceAllString(string(doc.markdown), ""))
}

// FullMarkdown returns the document as standalone markdown with its title heading.
func (doc document) FullMarkdown() string {
	source := doc.Source()
	if source == "" {
		return "# " + doc.Title + "\n"
	}
	return "# " + doc.Title + "\n\n" + source + "\n"
}

// Text is the content of the document as a single line of plain text,
// used by the search.
func (doc document) Text() string {
	text := markdownLink.ReplaceAllString(doc.Source(), "$1")
	text = markdownMarks.ReplaceAllString(text, "")

	return strings.Join(strings.Fields(text), " ")
}

func (doc document) Link() string {
	return path.Join(
		doc.section.path,
		strings.TrimSuffix(doc.filename, ".md")+".html",
	)
}

// MarkdownLink returns the relative path to the generated markdown mirror.
func (doc document) MarkdownLink() string {
	return path.Join(
		doc.section.path,
		strings.TrimSuffix(doc.filename, ".md")+".md",
	)
}

func (doc document) FileName() string {
	return path.Join(
		doc.section.path,
		strings.TrimSuffix(doc.filename, ".md")+".html",
	)
}

type documents []document

func (d documents) Len() int           { return len(d) }
func (d documents) Less(i, j int) bool { return d[i].index < d[j].index }
func (d documents) Swap(i, j int)      { d[i], d[j] = d[j], d[i] }

// titleCase capitalizes the first rune of each word and lowercases the rest.
func titleCase(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inWord := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				b.WriteRune(unicode.ToTitle(r))
				inWord = true
			} else {
				b.WriteRune(unicode.ToLower(r))
			}
		} else {
			b.WriteRune(r)
			inWord = false
		}
	}
	return b.String()
}
