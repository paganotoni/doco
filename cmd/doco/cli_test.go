package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain lets the test binary act as the doco command, so tests can run
// it with real arguments, or as a watcher that can be stopped.
func TestMain(m *testing.M) {
	if os.Getenv("DOCO_RUN_WATCH") == "1" {
		watch(os.Args[1], os.Args[2])
	}

	if os.Getenv("DOCO_RUN_MAIN") == "1" {
		main()
		os.Exit(0)
	}

	os.Exit(m.Run())
}

func doco(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "DOCO_RUN_MAIN=1")

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}

	return string(out)
}

func exists(path ...string) bool {
	_, err := os.Stat(filepath.Join(path...))
	return err == nil
}

func TestCommand(t *testing.T) {
	t.Run("no command prints the help", func(t *testing.T) {
		out := doco(t, t.TempDir())
		if !strings.Contains(out, "No command specified") || !strings.Contains(out, "Usage") {
			t.Errorf("unexpected output: %s", out)
		}
	})

	t.Run("help", func(t *testing.T) {
		if out := doco(t, t.TempDir(), "help"); !strings.Contains(out, "Usage") {
			t.Errorf("unexpected output: %s", out)
		}
	})

	t.Run("unknown command", func(t *testing.T) {
		if out := doco(t, t.TempDir(), "nope"); !strings.Contains(out, "Unknown command nope") {
			t.Errorf("unexpected output: %s", out)
		}
	})

	t.Run("init then build", func(t *testing.T) {
		dir := t.TempDir()
		doco(t, dir, "init")
		doco(t, dir, "build")

		if !exists(dir, "public", "index.html") {
			t.Error("expected public/index.html")
		}
	})

	t.Run("folder and output flags", func(t *testing.T) {
		dir := t.TempDir()
		doco(t, dir, "--folder", "manual", "init")
		doco(t, dir, "--folder", "manual", "--output", "site", "build")

		if !exists(dir, "site", "index.html") {
			t.Error("expected site/index.html")
		}
	})

	t.Run("build errors are reported", func(t *testing.T) {
		if out := doco(t, t.TempDir(), "build"); !strings.Contains(out, "docs folder does not exist") {
			t.Errorf("unexpected output: %s", out)
		}
	})
}
