package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIsFileInDirectory(t *testing.T) {
	if !isFileInDirectory("public/a.html", "public") {
		t.Error("expected the file to be in the directory")
	}
	if isFileInDirectory("docs/a.md", "public") {
		t.Error("expected the file not to be in the directory")
	}
}

func TestIsInFolder(t *testing.T) {
	if !isInFolder(".git", "docs/.git/config") {
		t.Error("expected to find .git")
	}
	if isInFolder(".git", "docs/.github/a.yml") {
		t.Error("expected .github not to match .git")
	}
}

// startWatch watches the docs folder in a separate process.
func startWatch(t *testing.T, docs, public string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], docs, public)
	cmd.Env = append(os.Environ(), "DOCO_RUN_WATCH=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})
}

// rebuilds writes the page until the built site shows it, the watcher may not
// be ready for the first change.
func rebuilds(t *testing.T, source, built, content string) bool {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if err := os.WriteFile(source, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)

		page, _ := os.ReadFile(built)
		if strings.Contains(string(page), content) {
			return true
		}
	}

	return false
}

func TestWatch(t *testing.T) {
	t.Run("rebuilds on every change", func(t *testing.T) {
		docs, public := newProject(t), filepath.Join(t.TempDir(), "public")
		startWatch(t, docs, public)

		for _, content := range []string{"first change", "second change"} {
			if !rebuilds(t, filepath.Join(docs, "index.md"), filepath.Join(public, "index.html"), content) {
				t.Fatalf("expected a rebuild with %q", content)
			}
		}
	})

	t.Run("watches folders created later", func(t *testing.T) {
		knownBug(t, "only the folders that exist when watching starts are watched")

		docs, public := newProject(t), filepath.Join(t.TempDir(), "public")
		startWatch(t, docs, public)
		source, built := filepath.Join(docs, "index.md"), filepath.Join(public, "index.html")
		if !rebuilds(t, source, built, "ready") {
			t.Fatal("watcher did not start")
		}

		guides := filepath.Join(docs, "guides")
		if err := os.Mkdir(guides, 0o755); err != nil {
			t.Fatal(err)
		}
		source, built = filepath.Join(guides, "a.md"), filepath.Join(public, "guides", "a.html")
		for _, content := range []string{"first change", "second change"} {
			if !rebuilds(t, source, built, content) {
				t.Fatalf("expected a rebuild with %q", content)
			}
		}
	})

	t.Run("keeps watching with the output inside docs", func(t *testing.T) {
		knownBug(t, "a change in the output folder ends the watcher")

		docs := newProject(t)
		public := filepath.Join(docs, "public")
		if err := build(docs, public); err != nil {
			t.Fatal(err)
		}
		startWatch(t, docs, public)

		for _, content := range []string{"first change", "second change", "third change"} {
			if !rebuilds(t, filepath.Join(docs, "index.md"), filepath.Join(public, "index.html"), content) {
				t.Fatalf("expected a rebuild with %q", content)
			}
		}
	})
}
