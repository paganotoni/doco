package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestNewProjectHasNoBrokenImages(t *testing.T) {
	docs := newProject(t)
	for _, name := range []string{"index.md", "getting_started.md"} {
		content, err := os.ReadFile(filepath.Join(docs, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, image := range regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)`).FindAllStringSubmatch(string(content), -1) {
			if !exists(docs, image[1]) {
				t.Errorf("%s shows %s, which init does not create", name, image[1])
			}
		}
	}
}
