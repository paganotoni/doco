package internal

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var safeColor = regexp.MustCompile(`^(?:#(?:[0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})|[a-zA-Z]+)$`)

func sanitizeColor(s string) string {
	s = strings.TrimSpace(s)
	if !safeColor.MatchString(s) {
		return ""
	}
	return s
}

func sanitizeURL(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	switch strings.ToLower(u.Scheme) {
	case "", "http", "https", "mailto":
		return s
	default:
		return ""
	}
}

const (
	// metafile is the name of the file that contains the
	// configuration of the site.
	metafile = "_meta.md"

	// Default values for configuration
	defaultName        = "Doco"
	defaultDescription = "Documentation site"
	defaultKeywords    = "documentation, site, doco"
	defaultCopy        = "© $YEAR Doco"
	defaultGithub      = "https://github.com/paganotoni/doco"
)

// siteConfig represents the configuration of the site
type siteConfig struct {
	Name        string
	URL         string // Base URL of the site (e.g. https://doco.sh), optional
	Favicon     string
	Description string
	Keywords    string
	Github      string // Github link to display, empty means no link

	// RootTitle is the sidebar heading for the pages in the root folder,
	// empty means they are listed without a heading.
	RootTitle  string
	ThemeColor string // Accent color, empty means the default

	// Page and AI features, enabled by default
	DisableCopyPage bool
	DisableTOC      bool
	DisableLLMs     bool

	CTA           Link // Button shown in the top bar
	Logo          Link
	Announcement  Link
	ExternalLinks []Link
	QuickLinks    []Link

	Copy    string
	OGImage string
	// Files and folders to be ignored
	Ignore []string
}

type Link struct {
	Text     string
	Link     string
	Icon     string
	ImageSrc string

	// DarkImageSrc is used instead of ImageSrc on the dark theme
	DarkImageSrc string
}

// loadConfigFile reads the configuration file from the given folder
func loadConfigFile(folder string) ([]byte, error) {
	content, err := os.ReadFile(filepath.Join(folder, metafile))
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	return content, nil
}

// parseConfig parses the configuration from the given content
func parseConfig(content []byte) (siteConfig, error) {
	var c siteConfig

	meta, err := parseMeta(content)
	if err != nil {
		return c, fmt.Errorf("failed to parse meta: %w", err)
	}

	def := func(val any, defs string) string {
		v, ok := val.(string)
		if !ok || v == "" {
			return defs
		}
		return v
	}

	// Parse basic configuration
	c.Name = def(meta["name"], defaultName)
	c.URL = strings.TrimRight(sanitizeURL(def(meta["url"], "")), "/")
	c.Description = def(meta["description"], defaultDescription)
	c.Keywords = def(meta["keywords"], defaultKeywords)
	c.Copy = def(meta["copy"], defaultCopy)
	c.Github = sanitizeURL(def(meta["github"], defaultGithub))
	c.Favicon = sanitizeURL(def(meta["favicon"], ""))
	c.OGImage = sanitizeURL(def(meta["ogimage"], ""))

	// Parse logo configuration
	if logo, ok := meta["logo"].(map[string]any); ok {
		c.Logo.ImageSrc = sanitizeURL(def(logo["src"], ""))
		c.Logo.Link = sanitizeURL(def(logo["link"], ""))
		c.Logo.DarkImageSrc = sanitizeURL(def(logo["dark_src"], ""))
	}

	c.RootTitle = def(meta["root_title"], "")

	if theme, ok := meta["theme"].(map[string]any); ok {
		c.ThemeColor = sanitizeColor(def(theme["color"], ""))
	}

	if enabled, ok := meta["copy_page"].(bool); ok {
		c.DisableCopyPage = !enabled
	}

	if enabled, ok := meta["toc"].(bool); ok {
		c.DisableTOC = !enabled
	}

	if enabled, ok := meta["llms"].(bool); ok {
		c.DisableLLMs = !enabled
	}

	// Parse the top bar button
	if cta, ok := meta["cta"].(map[string]any); ok {
		c.CTA.Text = def(cta["text"], "")
		c.CTA.Link = sanitizeURL(def(cta["link"], ""))
	}

	// Parse announcement configuration
	if announcement, ok := meta["announcement"].(map[string]any); ok {
		c.Announcement.Text = def(announcement["text"], "")
		c.Announcement.Link = sanitizeURL(def(announcement["link"], ""))
	}

	// Parse quick links
	if qlinks, ok := meta["quick_links"].([]any); ok {
		for _, v := range qlinks {
			if l, ok := v.(map[string]any); ok {
				c.QuickLinks = append(c.QuickLinks, Link{
					Text: def(l["text"], ""),
					Link: sanitizeURL(def(l["link"], "")),
					Icon: def(l["icon"], ""),
				})
			}
		}
	}

	// Parse external links
	if elinks, ok := meta["external_links"].([]any); ok {
		for _, v := range elinks {
			if l, ok := v.(map[string]any); ok {
				c.ExternalLinks = append(c.ExternalLinks, Link{
					Text: def(l["text"], ""),
					Link: sanitizeURL(def(l["link"], "")),
				})
			}
		}
	}

	// Parse ignore patterns
	if ignore, ok := meta["ignore"].([]any); ok {
		for _, v := range ignore {
			if s, ok := v.(string); ok && s != "" {
				c.Ignore = append(c.Ignore, s)
			}
		}
	}

	// Set default ignore patterns
	if len(c.Ignore) == 0 {
		c.Ignore = []string{"README.md", "README"}
	}

	return c, nil
}

// pageURL returns the absolute URL for rel when URL is configured, or a
// root-relative path otherwise.
func (c siteConfig) pageURL(rel string) string {
	rel = strings.TrimPrefix(rel, "/")
	if c.URL != "" {
		return c.URL + "/" + rel
	}
	return "/" + rel
}

// ReadConfig parses the _meta.md file and returns the config for the site.
func ReadConfig(folder string) (siteConfig, error) {
	content, err := loadConfigFile(folder)
	if err != nil {
		return siteConfig{}, err
	}

	return parseConfig(content)
}
