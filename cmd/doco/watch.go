package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/fsnotify/fsnotify"
)

var ignoreFolders = []string{
	"node_modules",
	".git",
}

// watch a folder for changes and rebuild the documentation
// when a change is detected.
func watch(docsFolder, dstFolder string) {
	log.Println("> 👀 Watching for changes in", docsFolder)

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	// Start listening for events.
	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}

				// Ignoring changes in destination folder.
				if isFileInDirectory(event.Name, dstFolder) {
					return
				}

				build(docsFolder, dstFolder)
				log.Println(">", event.Name, "changed, documentation rebuilt.")

			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Println("error:", err)
			}
		}
	}()

	// add the folder and its subfolders to the watcher by
	// walking the folder.
	err = filepath.Walk(docsFolder, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if isInFolder(".git", path) {
			return nil
		}

		if isInFolder("node_modules", path) {
			return nil
		}

		err = watcher.Add(path)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// Block main goroutine forever.
	<-make(chan struct{})
}

// Serve the public folder
func serve(dstFolder string) error {
	listener, err := net.Listen("tcp", ":3000")
	if err != nil {
		return err
	}

	log.Println("> Serving documentation on http://localhost:3000/")
	return serveOn(listener, dstFolder)
}

// serveOn serves the folder on the listener until it is closed.
func serveOn(listener net.Listener, dstFolder string) error {
	dir := http.Dir(dstFolder)
	fs := http.FileServer(dir)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleaned := path.Clean("/" + r.URL.Path)

		if mdPath, ok := markdownCandidate(cleaned); ok {
			if mdFile, err := dir.Open(mdPath); err == nil {
				stat, statErr := mdFile.Stat()
				if statErr == nil && !stat.IsDir() {
					w.Header().Add("Vary", "Accept")
					if acceptsMarkdown(r.Header.Get("Accept")) {
						defer mdFile.Close()
						w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
						http.ServeContent(w, r, stat.Name(), stat.ModTime(), mdFile)
						return
					}
				}
				mdFile.Close()
			}
		}

		f, err := dir.Open(cleaned)
		if err != nil {
			if os.IsNotExist(err) {
				if page, readErr := os.ReadFile(filepath.Join(dstFolder, "404.html")); readErr == nil {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write(page)
					return
				}
			}
		} else {
			f.Close()
		}

		if strings.HasSuffix(cleaned, ".md") {
			w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		}

		fs.ServeHTTP(w, r)
	})

	return http.Serve(listener, handler)
}

func markdownCandidate(cleaned string) (string, bool) {
	if cleaned == "/" {
		return "/index.md", true
	}
	if strings.HasSuffix(cleaned, ".html") {
		return strings.TrimSuffix(cleaned, ".html") + ".md", true
	}
	return "", false
}

// acceptsMarkdown reports whether an HTTP Accept header explicitly requests
// text/markdown with a quality at least as high as text/html.
func acceptsMarkdown(accept string) bool {
	if accept == "" {
		return false
	}

	var mdQ, htmlQ float64
	for part := range strings.SplitSeq(accept, ",") {
		fields := strings.Split(strings.TrimSpace(part), ";")
		mediaType := strings.ToLower(strings.TrimSpace(fields[0]))
		if mediaType != "text/markdown" && mediaType != "text/html" {
			continue
		}

		q := 1.0
		for _, param := range fields[1:] {
			k, v, ok := strings.Cut(strings.TrimSpace(param), "=")
			if ok && strings.EqualFold(strings.TrimSpace(k), "q") {
				if parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
					q = parsed
				}
			}
		}

		if mediaType == "text/markdown" && q > mdQ {
			mdQ = q
		}
		if mediaType == "text/html" && q > htmlQ {
			htmlQ = q
		}
	}

	return mdQ > 0 && mdQ >= htmlQ
}

// check if a file path is within a directory
func isFileInDirectory(filePath, directory string) bool {
	// Convert both paths to absolute paths
	absFile, err := filepath.Abs(filePath)
	if err != nil {
		return false
	}
	absDir, err := filepath.Abs(directory)
	if err != nil {
		return false
	}

	// Use filepath.HasPrefix to check if the file is in the directory
	return strings.HasPrefix(absFile, absDir)
}

// Check if a file path contains .git in its path components
func isInFolder(folder, path string) bool {
	// Split path into components
	components := strings.Split(filepath.Clean(path), string(filepath.Separator))

	// Check if any component is .git
	for _, comp := range components {
		if comp == folder {
			return true
		}
	}
	return false
}
