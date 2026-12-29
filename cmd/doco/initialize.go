package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/paganotoni/doco/docs"
)

// Generates the initial documentation structure
func initialize(folder string, stdout io.Writer) error {
	fmt.Fprintln(stdout, "> Initializing docs folder")
	_, err := os.Stat(folder)
	if err == nil {
		return errors.New("folder exists, aborting init")
	}

	// Create folder
	err = os.Mkdir(folder, 0755)
	if err != nil {
		return fmt.Errorf("error creating the folder: %w", err)
	}

	// Create assets folder
	err = os.Mkdir(filepath.Join(folder, "assets"), 0755)
	if err != nil {
		return fmt.Errorf("error creating the folder: %w", err)
	}

	files := []string{
		"index.md",
		"getting_started.md",
		"assets/banner.png",
		"assets/logo.png",
		"assets/logo-dark.png",
		"assets/favicon.png",
		"assets/preview.png",
		"_meta.md",
	}

	for _, v := range files {
		if err := copyInitFile(folder, v); err != nil {
			return err
		}
	}

	return nil
}

func copyInitFile(folder, name string) error {
	// The starter configuration differs from the one of doco's own site
	source := name
	if name == "_meta.md" {
		source = "_init_meta.md"
	}

	f, err := docs.InitFiles.Open(source)
	if err != nil {
		return fmt.Errorf("error opening file %s: %w", name, err)
	}
	defer f.Close()

	file, err := os.Create(filepath.Join(folder, filepath.FromSlash(name)))
	if err != nil {
		return fmt.Errorf("error creating file %s: %w", name, err)
	}
	defer file.Close()

	if _, err := io.Copy(file, f); err != nil {
		return fmt.Errorf("error copying file %s: %w", name, err)
	}

	return nil
}
