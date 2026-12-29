package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

// newProject runs init in a temporary folder and returns the docs folder.
func newProject(t *testing.T) string {
	t.Helper()
	docs := filepath.Join(t.TempDir(), "docs")
	if err := initialize(docs, io.Discard); err != nil {
		t.Fatal(err)
	}

	return docs
}

func TestBuild(t *testing.T) {
	t.Run("builds a new project", func(t *testing.T) {
		docs := newProject(t)
		public := filepath.Join(t.TempDir(), "public")
		if err := build(docs, public); err != nil {
			t.Fatal(err)
		}

		for _, file := range []string{"index.html", "index.md", "getting_started.html", "getting_started.md", "llms.txt", "llms-full.txt", "index.json", "assets/logo.png"} {
			if _, err := os.Stat(filepath.Join(public, file)); err != nil {
				t.Errorf("expected %s: %v", file, err)
			}
		}
	})

	t.Run("fails without a docs folder", func(t *testing.T) {
		if err := build(filepath.Join(t.TempDir(), "missing"), t.TempDir()); err == nil {
			t.Error("expected an error")
		}
	})

	t.Run("fails without _meta.md", func(t *testing.T) {
		if err := build(t.TempDir(), t.TempDir()); err == nil {
			t.Error("expected an error")
		}
	})
}

func TestInitializeKeepsExistingFolder(t *testing.T) {
	docs := newProject(t)
	index := filepath.Join(docs, "index.md")
	if err := os.WriteFile(index, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := initialize(docs, io.Discard); err == nil {
		t.Error("expected an error")
	}
	if content, _ := os.ReadFile(index); string(content) != "mine" {
		t.Error("expected the existing files to be left alone")
	}
}
