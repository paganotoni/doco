package internal

import (
	"embed"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

// bundled holds the files that generated sites need, so they don't load
// anything from other hosts.
//
//go:embed assets/thirdparty assets/logo.png assets/logo-dark.png
var bundled embed.FS

// bundledPath is where the bundled files go within the generated site.
const bundledPath = "assets/doco"

// writeBundled copies the bundled files into the destination folder.
func writeBundled(destination string, conf siteConfig) error {
	skip := map[string]bool{}

	// The icon font is large and only used by the quick links
	if len(conf.QuickLinks) == 0 {
		skip["icons.css"] = true
		skip["material-symbols-outlined.woff2"] = true
		skip["material-symbols.txt"] = true
	}

	// The default logo is only needed by sites without their own
	if conf.Logo.ImageSrc != "" {
		skip["logo.png"] = true
		skip["logo-dark.png"] = true
	}

	copyFiles := func(root string) error {
		files, err := fs.Sub(bundled, root)
		if err != nil {
			return err
		}

		return fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			// thirdparty is walked on its own to be at the top of bundledPath
			if d.IsDir() && name == "thirdparty" {
				return fs.SkipDir
			}

			if d.IsDir() || skip[path.Base(name)] {
				return nil
			}

			content, err := fs.ReadFile(files, name)
			if err != nil {
				return err
			}

			target := filepath.Join(destination, bundledPath, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(target), os.ModePerm); err != nil {
				return err
			}

			return os.WriteFile(target, content, 0o644)
		})
	}

	if err := copyFiles("assets/thirdparty"); err != nil {
		return err
	}

	return copyFiles("assets")
}
