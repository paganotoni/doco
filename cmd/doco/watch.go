package main

import (
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type fileStamp struct {
	modTime int64
	size    int64
}

// watch a folder for changes and rebuild the documentation
// when a change is detected.
func watch(docsFolder, dstFolder string) {
	log.Println("> 👀 Watching for changes in", docsFolder)

	prev, err := snapshotDir(docsFolder, dstFolder)
	if err != nil {
		log.Fatal(err)
	}

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		next, err := snapshotDir(docsFolder, dstFolder)
		if err != nil {
			log.Println("error:", err)
			continue
		}

		changed, ok := diffSnapshots(prev, next)
		if !ok {
			continue
		}
		prev = next

		if err := build(docsFolder, dstFolder); err != nil {
			log.Println("> ERROR:", err)
			continue
		}
		log.Println(">", changed, "changed, documentation rebuilt.")
	}
}

func snapshotDir(docsFolder, dstFolder string) (map[string]fileStamp, error) {
	snap := make(map[string]fileStamp)
	err := filepath.WalkDir(docsFolder, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			if isFileInDirectory(p, dstFolder) || isInFolder(".git", p) || isInFolder("node_modules", p) {
				return filepath.SkipDir
			}
			return nil
		}
		if isFileInDirectory(p, dstFolder) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		snap[p] = fileStamp{
			modTime: info.ModTime().UnixNano(),
			size:    info.Size(),
		}
		return nil
	})
	return snap, err
}

func diffSnapshots(prev, next map[string]fileStamp) (string, bool) {
	for p, stamp := range next {
		if old, ok := prev[p]; !ok || old != stamp {
			return p, true
		}
	}
	for p := range prev {
		if _, ok := next[p]; !ok {
			return p, true
		}
	}
	return "", false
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
	absFile, err := filepath.Abs(filePath)
	if err != nil {
		return false
	}
	absDir, err := filepath.Abs(directory)
	if err != nil {
		return false
	}

	rel, err := filepath.Rel(absDir, absFile)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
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
