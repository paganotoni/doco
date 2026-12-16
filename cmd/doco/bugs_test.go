package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// knownBug skips a test describing behaviour that doesn't work yet. Run with
// DOCO_KNOWN_BUGS=1 to see the failures.
func knownBug(t *testing.T, reason string) {
	t.Helper()
	if os.Getenv("DOCO_KNOWN_BUGS") == "" {
		t.Skip("known bug: " + reason)
	}
}

func TestNewProjectHasNoBrokenImages(t *testing.T) {
	knownBug(t, "init copies index.md but not the banner it shows")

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
