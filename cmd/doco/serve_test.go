package main

import (
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// startServer serves the folder on a free port and returns its address.
func startServer(t *testing.T, public string) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	go serveOn(listener, public)

	return "http://" + listener.Addr().String()
}

func get(url string) (status int, contentType, body string, err error) {
	client := http.Client{Timeout: time.Second}
	res, err := client.Get(url)
	if err != nil {
		return 0, "", "", err
	}
	defer res.Body.Close()

	content, err := io.ReadAll(res.Body)

	return res.StatusCode, res.Header.Get("Content-Type"), string(content), err
}

func TestServe(t *testing.T) {
	docs, public := newProject(t), filepath.Join(t.TempDir(), "public")
	if err := build(docs, public); err != nil {
		t.Fatal(err)
	}
	url := startServer(t, public)

	for _, c := range []struct {
		path, contentType, contains string
		status                      int
	}{
		{"/", "text/html", "<title>", 200},
		{"/getting_started.html", "text/html", "Getting Started", 200},
		{"/getting_started.md", "text/markdown", "# Getting Started", 200},
		{"/llms.txt", "text/plain", "# Doco", 200},
		{"/llms-full.txt", "text/plain", "# Getting Started", 200},
		{"/index.json", "application/json", `"link":"index.html"`, 200},
		{"/assets/doco/fonts.css", "text/css", "@font-face", 200},
		{"/assets/doco/highlight.min.js", "text/javascript", "hljs", 200},
		{"/assets/doco/fonts/SourceSans3VF-Upright.ttf.woff2", "font/woff2", "wOF2", 200},
		{"/missing.html", "text/html", "Page not found", 404},
	} {
		status, contentType, body, err := get(url + c.path)
		if err != nil {
			t.Fatal(err)
		}
		if status != c.status {
			t.Errorf("%s: expected status %d, got %d", c.path, c.status, status)
		}
		if !strings.HasPrefix(contentType, c.contentType) {
			t.Errorf("%s: expected %s, got %s", c.path, c.contentType, contentType)
		}
		if !strings.Contains(body, c.contains) {
			t.Errorf("%s: expected the body to contain %q", c.path, c.contains)
		}
	}
}

func TestServeMarkdownNegotiation(t *testing.T) {
	docs, public := newProject(t), filepath.Join(t.TempDir(), "public")
	if err := build(docs, public); err != nil {
		t.Fatal(err)
	}
	url := startServer(t, public)

	fetch := func(path, accept string) (int, http.Header, string) {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, url+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		client := http.Client{Timeout: time.Second}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, res.Header, string(body)
	}

	for _, c := range []struct {
		name, path, accept, wantType, contains string
		wantStatus                             int
	}{
		{"root prefers markdown", "/", "text/markdown", "text/markdown", "# ", 200},
		{"page prefers markdown", "/getting_started.html", "text/markdown, text/html;q=0.8", "text/markdown", "# Getting Started", 200},
		{"html preferred over markdown", "/getting_started.html", "text/html, text/markdown;q=0.5", "text/html", "<title>", 200},
		{"browser accept gets html", "/getting_started.html", "text/html,application/xhtml+xml,*/*;q=0.8", "text/html", "<title>", 200},
		{"missing page stays 404", "/missing.html", "text/markdown", "text/html", "Page not found", 404},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, headers, body := fetch(c.path, c.accept)
			if status != c.wantStatus {
				t.Errorf("expected status %d, got %d", c.wantStatus, status)
			}
			if ct := headers.Get("Content-Type"); !strings.HasPrefix(ct, c.wantType) {
				t.Errorf("expected Content-Type %s, got %s", c.wantType, ct)
			}
			if c.wantStatus == 200 && !strings.Contains(headers.Get("Vary"), "Accept") {
				t.Errorf("expected Vary: Accept header, got %q", headers.Get("Vary"))
			}
			if !strings.Contains(body, c.contains) {
				t.Errorf("expected body to contain %q, got %q", c.contains, body)
			}
		})
	}
}

func TestServeDoesNotLeaveTheFolder(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	public := filepath.Join(root, "public")
	if err := os.Mkdir(public, 0o755); err != nil {
		t.Fatal(err)
	}
	url := startServer(t, public)

	for _, path := range []string{"/../secret.txt", "/%2e%2e/secret.txt", "/..%2fsecret.txt"} {
		_, _, body, err := get(url + path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(body, "secret\n") || body == "secret" {
			t.Errorf("%s reached a file outside the folder", path)
		}
	}
}

// command prepares the doco command to run in dir.
func command(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "DOCO_RUN_MAIN=1")

	return cmd
}

// TestServeCommand needs port 3000, which the command always uses.
func TestServeCommand(t *testing.T) {
	probe, err := net.Listen("tcp", ":3000")
	if err != nil {
		t.Skip("port 3000 is in use: ", err)
	}
	probe.Close()

	dir := t.TempDir()
	doco(t, dir, "init")

	cmd := command(dir, "serve")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})

	// shows waits for the page to have the content, writing it until then as
	// the watcher may not be ready for the first change.
	shows := func(content string, write bool) bool {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if write {
				if err := os.WriteFile(filepath.Join(dir, "docs", "index.md"), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			time.Sleep(100 * time.Millisecond)

			if _, _, body, err := get("http://localhost:3000/"); err == nil && strings.Contains(body, content) {
				return true
			}
		}

		return false
	}

	if !shows("Introducing Doco", false) {
		t.Fatal("expected the built site to be served")
	}
	if !shows("edited while serving", true) {
		t.Error("expected the change to be served")
	}
}

func TestServeReportsBusyPort(t *testing.T) {
	// Either this listener or some other program holds the port
	if listener, err := net.Listen("tcp", ":3000"); err == nil {
		defer listener.Close()
	}

	dir := t.TempDir()
	doco(t, dir, "init")

	out, _ := command(dir, "serve").CombinedOutput()
	if !strings.Contains(string(out), "address already in use") {
		t.Errorf("expected the reason in the output: %s", out)
	}
}

func TestServeReportsMissingDocsFolder(t *testing.T) {
	out, _ := command(t.TempDir(), "serve").CombinedOutput()
	if !strings.Contains(string(out), "docs folder does not exist") {
		t.Errorf("expected missing docs folder error in output: %s", out)
	}
}
