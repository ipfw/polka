package server

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"

	"github.com/vestigiumincaligne/polka/internal/store"
)

var (
	fb2HrefPattern    = regexp.MustCompile(`(?i)((?:xlink:)?href\s*=\s*["'])#([^"']+)(["'])`)
	fb2SectionPattern = regexp.MustCompile(`(?i)<section(?:\s[^<>]*?)?>`)
	// Only a declaration at the very beginning counts.
	xmlDeclPattern     = regexp.MustCompile(`^\s*<\?xml\s[^>]*\?>\s*`)
	xmlEncodingPattern = regexp.MustCompile(`^\s*<\?xml\s[^>]*?encoding\s*=\s*["']([^"']+)["']`)
	fb2IDPattern       = regexp.MustCompile(`(?i)\sid\s*=\s*["'][^"']+["']`)
)

// handleBookEpub converts an FB2 book on first request. It reads the source
// through Library.Open and writes only to DataDir/epub-cache; the library
// (including a mounted Flibusta archive) is never modified.
func (s *Server) handleBookEpub(w http.ResponseWriter, r *http.Request) {
	f := s.bookFileOr404(w, r)
	if f == nil {
		return
	}
	if !strings.EqualFold(f.Ext, "fb2") {
		http.NotFound(w, r)
		return
	}
	if path := s.ensureEpub(w, r, f); path != "" {
		serveEpub(w, r, path, f)
	}
}

// ensureEpub shares the on-demand cache with mail delivery. An empty
// path means an error response has already been written.
func (s *Server) ensureEpub(w http.ResponseWriter, r *http.Request, f *store.BookFile) string {
	if _, err := exec.LookPath("pandoc"); err != nil {
		s.log.Error("epub conversion", "book", f.ID, "error", "pandoc not found")
		http.Error(w, "pandoc is not installed", http.StatusInternalServerError)
		return ""
	}

	// Keep generated formats versioned so a preprocessing fix never serves an
	// older cached EPUB with broken navigation or resources.
	cacheDir := filepath.Join(s.cfg.DataDir, "epub-cache", "v2")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		s.apiError(w, err)
		return ""
	}
	cachePath := filepath.Join(cacheDir, strconv.FormatInt(f.ID, 10)+".epub")
	if validRegularFile(cachePath) {
		return cachePath
	}

	rc, _, err := s.lib.Open(f.Folder, f.File, f.Ext)
	if err != nil {
		s.apiError(w, err)
		return ""
	}
	data, readErr := io.ReadAll(rc)
	closeErr := rc.Close()
	if readErr != nil {
		s.apiError(w, readErr)
		return ""
	}
	if closeErr != nil {
		s.apiError(w, closeErr)
		return ""
	}

	tmpDir, err := os.MkdirTemp(cacheDir, ".convert-*")
	if err != nil {
		s.apiError(w, err)
		return ""
	}
	defer os.RemoveAll(tmpDir)

	inputPath, err := prepareFB2ForPandoc(data, tmpDir)
	if err != nil {
		s.log.Warn("epub preprocess", "book", f.ID, "error", err)
		http.Error(w, "invalid FB2", http.StatusUnprocessableEntity)
		return ""
	}
	tmpEpub := filepath.Join(tmpDir, "book.epub")
	cmd := exec.CommandContext(r.Context(), "pandoc", inputPath, "--from=fb2", "--to=epub3", "-o", tmpEpub)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		s.log.Error("epub conversion", "book", f.ID, "error", err, "output", strings.TrimSpace(string(output)))
		http.Error(w, "epub conversion failed", http.StatusInternalServerError)
		return ""
	}
	if !validRegularFile(tmpEpub) {
		http.Error(w, "epub conversion produced no output", http.StatusInternalServerError)
		return ""
	}
	if err := os.Rename(tmpEpub, cachePath); err != nil {
		s.apiError(w, err)
		return ""
	}
	s.log.Info("epub created", "book", f.ID, "path", cachePath)
	return cachePath
}

func validRegularFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular() && st.Size() > 0
}

func serveEpub(w http.ResponseWriter, r *http.Request, path string, f *store.BookFile) {
	w.Header().Set("Content-Type", "application/epub+zip")
	w.Header().Set("Content-Disposition", contentDisposition("attachment",
		bookFileName(partsFromBookFile(f), "epub"), idFileName(f.ID, "epub")))
	http.ServeFile(w, r, path)
}

// fb2ToUTF8 converts a book to UTF-8, the only encoding pandoc reads (a good
// part of the FB2 files out there are windows-1251), and drops the characters
// XML forbids.
func fb2ToUTF8(data []byte) ([]byte, error) {
	label := ""
	hasBOM := bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if hasBOM {
		data = data[3:]
	}
	if m := xmlEncodingPattern.FindSubmatch(data); m != nil {
		label = string(m[1])
	}
	switch {
	case hasBOM:
		label = "utf-8"
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		label = "utf-16le"
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		label = "utf-16be"
	}
	if label != "" && !strings.EqualFold(label, "utf-8") {
		rd, err := charset.NewReaderLabel(label, bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("fb2 encoding %q: %w", label, err)
		}
		if data, err = io.ReadAll(rd); err != nil {
			return nil, fmt.Errorf("fb2 encoding %q: %w", label, err)
		}
		data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	}
	data = bytes.ToValidUTF8(data, []byte("\uFFFD"))
	data = bytes.Map(func(r rune) rune {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' || r == 0xFFFE || r == 0xFFFF {
			return -1
		}
		return r
	}, data)
	data = xmlDeclPattern.ReplaceAll(data, nil)
	return append([]byte(`<?xml version="1.0" encoding="UTF-8"?>`+"\n"), data...), nil
}

// prepareFB2ForPandoc extracts embedded <binary> payloads beside the temporary
// FB2 and rewrites local #image references. All generated paths are confined to
// dir even if catalog/XML metadata contains path separators.
func prepareFB2ForPandoc(data []byte, dir string) (string, error) {
	data, err := fb2ToUTF8(data)
	if err != nil {
		return "", err
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false // like the reader; pandoc has the final say
	names := make(map[string]string)
	used := make(map[string]string)

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("parse fb2: %w", err)
		}
		start, ok := tok.(xml.StartElement)
		if !ok || !strings.EqualFold(start.Name.Local, "binary") {
			continue
		}
		var id string
		for _, attr := range start.Attr {
			if strings.EqualFold(attr.Name.Local, "id") {
				id = attr.Value
				break
			}
		}
		var payload string
		if err := dec.DecodeElement(&payload, &start); err != nil {
			return "", fmt.Errorf("decode binary element: %w", err)
		}
		if id == "" {
			continue
		}
		name := filepath.Base(strings.ReplaceAll(id, "\\", "/"))
		if name == "" || name == "." || name == ".." {
			return "", fmt.Errorf("invalid embedded filename %q", id)
		}
		if previous, exists := used[name]; exists && previous != id {
			return "", fmt.Errorf("embedded filename collision: %q and %q", previous, id)
		}
		raw, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(payload), ""))
		if err != nil {
			continue // a damaged picture is no reason to refuse the book
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o600); err != nil {
			return "", fmt.Errorf("write embedded file %q: %w", name, err)
		}
		names[id] = name
		used[name] = id
	}

	fixed := fb2HrefPattern.ReplaceAllStringFunc(string(data), func(match string) string {
		parts := fb2HrefPattern.FindStringSubmatch(match)
		if len(parts) != 4 {
			return match
		}
		name, ok := names[parts[2]]
		if !ok {
			return match
		}
		return parts[1] + name + parts[3]
	})
	sectionNumber := 0
	fixed = fb2SectionPattern.ReplaceAllStringFunc(fixed, func(tag string) string {
		sectionNumber++
		if fb2IDPattern.MatchString(tag) {
			return tag
		}
		return tag[:len(tag)-1] + fmt.Sprintf(` id="polka-section-%d">`, sectionNumber)
	})
	path := filepath.Join(dir, "book.fb2")
	if err := os.WriteFile(path, []byte(fixed), 0o600); err != nil {
		return "", fmt.Errorf("write temporary fb2: %w", err)
	}
	return path, nil
}
