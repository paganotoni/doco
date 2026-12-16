//go:build e2e

// Browser tests of the generated site. They need Chrome or Chromium:
//
//	go test -tags e2e ./cmd/doco
package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

const siteMeta = `---
name: E2E
index: -1
copy: "© $YEAR E2E"
announcement:
  text: Big news
  link: /other.html
quick_links:
  - text: Repo
    link: /other.html
    icon: code
---
`

const sitePage = "---\ntitle: Home\nindex: 1\n---\n\nIntro text.\n\n## First part\n\n" +
	"```sh\n$ echo hello\n```\n\n![picture](assets/pic.svg)\n\n" +
	"FILLER## Second part\n\nThe end.\n\nFILLER"

// site builds and serves a site for the browser and returns its address.
func testSite(t *testing.T) string {
	t.Helper()
	docs := filepath.Join(t.TempDir(), "docs")
	filler := strings.Repeat("A paragraph to make the page scroll.\n\n", 30)
	files := map[string]string{
		"_meta.md":         siteMeta,
		"index.md":         strings.ReplaceAll(sitePage, "FILLER", filler),
		"other.md":         "---\nindex: 2\n---\n\nNothing about zebras here, only giraffes.\n",
		"guides/_meta.md":  "---\ncollapsed: true\n---\n",
		"guides/hidden.md": "Deep page about giraffes.\n",
		"assets/pic.svg":   `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40"><rect width="40" height="40"/></svg>`,
	}
	for name, content := range files {
		path := filepath.Join(docs, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	public := filepath.Join(t.TempDir(), "public")
	if err := build(docs, public); err != nil {
		t.Fatal(err)
	}

	return startServer(t, public)
}

// openBrowser returns a new browser with an empty profile. The test fails if
// the pages throw errors or request anything from another host.
func openBrowser(t *testing.T, url string, width, height int64) context.Context {
	t.Helper()
	alloc, cancel := chromedp.NewExecAllocator(context.Background(), chromedp.DefaultExecAllocatorOptions[:]...)
	t.Cleanup(cancel)
	ctx, cancel := chromedp.NewContext(alloc)
	t.Cleanup(cancel)
	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	t.Cleanup(cancel)

	var mu sync.Mutex
	problems := []string{}
	if err := chromedp.Listen(ctx, func(event any) {
		mu.Lock()
		defer mu.Unlock()
		switch e := event.(type) {
		case *runtime.EventExceptionThrown:
			text := e.ExceptionDetails.Text
			if exception := e.ExceptionDetails.Exception; exception != nil {
				text += " " + exception.Description
			}
			problems = append(problems, "exception: "+text)
		case *network.EventRequestWillBeSent:
			if !strings.HasPrefix(e.Request.URL, url) && !strings.HasPrefix(e.Request.URL, "data:") {
				problems = append(problems, "external request: "+e.Request.URL)
			}
		}
	}); err != nil {
		t.Fatal("cannot start the browser: ", err)
	}
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		for _, problem := range problems {
			t.Error(problem)
		}
	})

	run(t, ctx,
		call(network.Enable, network.EnableParams{}),
		prefersColorScheme("light"),
		chromedp.EmulateViewport(width, height),
		chromedp.Navigate(url),
	)

	return ctx
}

// call is an action that sends a command of the devtools protocol.
func call[P, R any](command cdp.Command[P, R], params P) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		_, err := cdp.Call(ctx, t, command, params)
		return err
	})
}

func prefersColorScheme(value string) chromedp.Action[chromedp.Void] {
	return call(emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
		Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: value}},
	})
}

func run(t *testing.T, ctx context.Context, actions ...chromedp.Action[chromedp.Void]) {
	t.Helper()
	if err := chromedp.Do(ctx, actions...); err != nil {
		t.Fatal(err)
	}
}

// waitFor waits until the javascript expression is true.
func waitFor(t *testing.T, ctx context.Context, expression string) {
	t.Helper()
	// Polls don't survive a navigation, so they are retried until the deadline
	var err error
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		var ok bool
		ok, err = chromedp.Run(ctx, chromedp.Evaluate[bool]("!!("+expression+")"))
		if err == nil && ok {
			return
		}
	}
	t.Fatalf("timed out waiting for %s (last error: %v)", expression, err)
}

const (
	searchOpen  = `document.querySelector("#search").open`
	resultCount = `document.querySelectorAll("#search-results a").length`
)

func visible(selector string) string {
	return `(document.querySelector("` + selector + `")?.checkVisibility() ?? false)`
}

func TestBrowserSearch(t *testing.T) {
	url := testSite(t)
	ctx := openBrowser(t, url, 1400, 900)
	selected := `document.querySelector("#search-results a.selected b").textContent`

	run(t, ctx, chromedp.KeyEvent("k", chromedp.KeyModifiers(2))) // Ctrl+K
	waitFor(t, ctx, searchOpen+" && "+resultCount+" === 3")

	run(t, ctx, chromedp.SendKeys(chromedp.CSS("#search-input"), "GIRAFFES"))
	waitFor(t, ctx, resultCount+` === 2 && document.querySelector("#search-results mark").textContent === "giraffes"`)
	waitFor(t, ctx, selected+` === "Other"`)

	run(t, ctx, chromedp.KeyEvent(kb.ArrowDown))
	waitFor(t, ctx, selected+` === "Hidden"`)
	run(t, ctx, chromedp.KeyEvent(kb.ArrowDown), chromedp.KeyEvent(kb.ArrowUp))
	waitFor(t, ctx, selected+` === "Other"`)

	run(t, ctx, chromedp.KeyEvent(kb.Enter))
	waitFor(t, ctx, `location.pathname === "/other.html"`)

	run(t, ctx, chromedp.Click(chromedp.CSS("#search-button")),
		chromedp.SendKeys(chromedp.CSS("#search-input"), "qqqq"))
	waitFor(t, ctx, visible("#search-results .empty"))

	run(t, ctx, chromedp.KeyEvent(kb.Escape))
	waitFor(t, ctx, "!"+searchOpen)

	// Clicking outside closes it too, and it opens empty again
	run(t, ctx, chromedp.Click(chromedp.CSS("#search-button")))
	waitFor(t, ctx, searchOpen+` && document.querySelector("#search-input").value === ""`)
	run(t, ctx, chromedp.MouseClickXY(10, 500))
	waitFor(t, ctx, "!"+searchOpen)
}

func TestBrowserTheme(t *testing.T) {
	url := testSite(t)
	ctx := openBrowser(t, url, 1400, 900)
	const background = `getComputedStyle(document.body).backgroundColor`
	const light, dark = `"rgb(252, 252, 255)"`, `"rgb(18, 19, 36)"`

	waitFor(t, ctx, background+" === "+light)
	run(t, ctx, chromedp.Click(chromedp.CSS("#theme-button")))
	waitFor(t, ctx, background+" === "+dark)

	// The choice is remembered
	run(t, ctx, chromedp.Navigate(url+"/other.html"))
	waitFor(t, ctx, background+" === "+dark)
	run(t, ctx, chromedp.Click(chromedp.CSS("#theme-button")))
	waitFor(t, ctx, background+" === "+light)

	// Without a choice the system decides
	run(t, ctx, chromedp.Evaluate[chromedp.Void](`localStorage.clear()`),
		prefersColorScheme("dark"),
		chromedp.Reload())
	waitFor(t, ctx, background+" === "+dark)
}

func TestBrowserCopy(t *testing.T) {
	url := testSite(t)
	ctx := openBrowser(t, url, 1400, 900)
	for _, name := range []string{"clipboard-read", "clipboard-write"} {
		_, err := chromedp.CallBrowser(ctx, browser.SetPermission, browser.SetPermissionParams{
			Permission: &browser.PermissionDescriptor{Name: name},
			Setting:    browser.PermissionSettingGranted,
			Origin:     url,
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	clipboard := func() string {
		t.Helper()
		text, err := chromedp.Run(ctx, chromedp.Evaluate[string](`navigator.clipboard.readText()`,
			chromedp.EvalAwaitPromise))
		if err != nil {
			t.Fatal(err)
		}

		return text
	}

	run(t, ctx, chromedp.Click(chromedp.CSS(".code button")))
	waitFor(t, ctx, `document.querySelector(".code button").textContent === "Copied"`)
	if got := strings.TrimSpace(clipboard()); got != "echo hello" {
		t.Errorf("expected the command without the prompt, got %q", got)
	}
	waitFor(t, ctx, `document.querySelector(".code button").textContent === "Copy"`)

	run(t, ctx, chromedp.Click(chromedp.CSS("#copy-page")))
	waitFor(t, ctx, `document.querySelector("#copy-page").textContent === "Copied"`)
	if got := clipboard(); !strings.HasPrefix(got, "# Home\n\nIntro text.") || !strings.Contains(got, "$ echo hello") {
		t.Errorf("expected the markdown of the page, got %.80q", got)
	}
}

func TestBrowserTableOfContents(t *testing.T) {
	url := testSite(t)
	ctx := openBrowser(t, url, 1400, 900)
	const current = `document.querySelector(".page > .toc a.on").textContent`

	waitFor(t, ctx, `[...document.querySelectorAll(".page > .toc a")].map(a => a.textContent).join() === "First part,Second part"`)
	waitFor(t, ctx, current+` === "First part"`)

	run(t, ctx, chromedp.Click(chromedp.CSS(`.page > .toc a[href="#second-part"]`)))
	waitFor(t, ctx, current+` === "Second part"`)

	// Narrow windows get a menu under the top bar
	run(t, ctx, chromedp.EmulateViewport(1100, 800), chromedp.Navigate(url))
	waitFor(t, ctx, "!"+visible(".page > .toc")+" && "+visible("#toc-button"))
	run(t, ctx, chromedp.Click(chromedp.CSS("#toc-button")))
	waitFor(t, ctx, visible("#toc-list"))
	run(t, ctx, chromedp.Click(chromedp.CSS(`#toc-list a[href="#second-part"]`)))
	waitFor(t, ctx, "!"+visible("#toc-list")+` && location.hash === "#second-part"`)

	// Pages without headings have nothing to list
	run(t, ctx, chromedp.Navigate(url+"/other.html"))
	waitFor(t, ctx, "!"+visible("#toc-button"))
}

func TestBrowserSidebar(t *testing.T) {
	url := testSite(t)
	ctx := openBrowser(t, url, 1400, 900)
	const hidden = `#sidebar a[href="/guides/hidden.html"]`

	waitFor(t, ctx, visible("#sidebar")+" && !"+visible("#menu-button"))
	waitFor(t, ctx, "!"+visible(`#sidebar a[href='/guides/hidden.html']`))
	run(t, ctx, chromedp.Click(chromedp.CSS("#sidebar summary")))
	run(t, ctx, chromedp.Click(chromedp.CSS(hidden)))
	waitFor(t, ctx, `location.pathname === "/guides/hidden.html"`)
	waitFor(t, ctx, `document.querySelector("#sidebar a[aria-current]").textContent === "Hidden"`)
}

func TestBrowserMobileMenu(t *testing.T) {
	url := testSite(t)
	ctx := openBrowser(t, url, 500, 900)
	open := func() {
		run(t, ctx, chromedp.Click(chromedp.CSS("#menu-button")))
		waitFor(t, ctx, visible("#sidebar"))
	}

	waitFor(t, ctx, "!"+visible("#sidebar")+" && "+visible("#menu-button"))

	open()
	run(t, ctx, chromedp.KeyEvent(kb.Escape))
	waitFor(t, ctx, "!"+visible("#sidebar"))

	open()
	run(t, ctx, chromedp.MouseClickXY(480, 500))
	waitFor(t, ctx, "!"+visible("#sidebar"))

	open()
	run(t, ctx, chromedp.Click(chromedp.CSS(`#sidebar nav a[href="/other.html"]`)))
	waitFor(t, ctx, `location.pathname === "/other.html"`)

	// Nothing makes the page scroll sideways
	run(t, ctx, chromedp.Navigate(url))
	waitFor(t, ctx, `document.documentElement.scrollWidth <= window.innerWidth`)
}

func TestBrowserContent(t *testing.T) {
	url := testSite(t)
	ctx := openBrowser(t, url, 1400, 900)

	t.Run("year", func(t *testing.T) {
		waitFor(t, ctx, `document.querySelector("#copy").textContent === "© " + new Date().getFullYear() + " E2E"`)
	})

	t.Run("highlighting", func(t *testing.T) {
		waitFor(t, ctx, `document.querySelector(".code code").classList.contains("hljs")`)
		waitFor(t, ctx, `document.querySelector(".code .lang").textContent === "sh"`)
	})

	t.Run("bundled fonts load", func(t *testing.T) {
		for _, family := range []string{"Outfit", "Source Sans 3", "JetBrains Mono", "Material Symbols Outlined"} {
			waitFor(t, ctx, `[...document.fonts].some(f => f.family.replaceAll('"', "") === "`+family+`" && f.status === "loaded")`)
		}
	})

	t.Run("image zoom", func(t *testing.T) {
		run(t, ctx, chromedp.Click(chromedp.CSS("#htmlcontainer img")))
		waitFor(t, ctx, `document.querySelector("#zoom").open`)
		run(t, ctx, chromedp.Click(chromedp.CSS("#zoom")))
		waitFor(t, ctx, `!document.querySelector("#zoom").open`)
	})

	t.Run("announcement hides on narrow windows", func(t *testing.T) {
		waitFor(t, ctx, visible(".announcement"))
		run(t, ctx, chromedp.EmulateViewport(1100, 800))
		waitFor(t, ctx, "!"+visible(".announcement"))
	})
}
