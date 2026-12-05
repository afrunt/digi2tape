// Package playlist reads M3U, M3U8 and PLS playlists into ordered local paths.
package playlist

import (
	"bufio"
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Exts are the playlist extensions.
var Exts = []string{".m3u", ".m3u8", ".pls"}

// Is reports whether path has a playlist extension.
func Is(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, e := range Exts {
		if e == ext {
			return true
		}
	}
	return false
}

// List is a parsed playlist.
type List struct {
	// Paths are the local entries in playlist order, without duplicates.
	Paths []string
	// Skipped counts entries that are not local files (URLs).
	Skipped int
}

// Load reads a playlist file.
func Load(path string) (List, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return List{}, err
	}
	return Parse(b, filepath.Dir(path), strings.EqualFold(filepath.Ext(path), ".pls")), nil
}

// Parse parses playlist data; relative entries resolve against dir.
func Parse(b []byte, dir string, pls bool) List {
	b = bytes.TrimPrefix(b, []byte("\xEF\xBB\xBF"))
	text := string(b)
	if !utf8.Valid(b) {
		text = latin1(b)
	}
	var raw []string
	if pls {
		raw = parsePLS(text)
	} else {
		raw = parseM3U(text)
	}
	var l List
	seen := map[string]bool{}
	for _, e := range raw {
		p, ok := resolve(e, dir)
		if !ok {
			l.Skipped++
			continue
		}
		if !seen[p] {
			seen[p] = true
			l.Paths = append(l.Paths, p)
		}
	}
	return l
}

func latin1(b []byte) string {
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}

func parseM3U(text string) []string {
	var out []string
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}

func parsePLS(text string) []string {
	type entry struct {
		n int
		p string
	}
	var es []entry
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if !ok || len(k) < 5 || !strings.EqualFold(k[:4], "file") {
			continue
		}
		n, err := strconv.Atoi(k[4:])
		if err != nil {
			continue
		}
		es = append(es, entry{n, strings.TrimSpace(v)})
	}
	sort.SliceStable(es, func(i, j int) bool { return es[i].n < es[j].n })
	out := make([]string, 0, len(es))
	for _, e := range es {
		if e.p != "" {
			out = append(out, e.p)
		}
	}
	return out
}

// resolve turns an entry into a clean absolute local path; URLs other than
// file:// are rejected.
func resolve(e, dir string) (string, bool) {
	if i := strings.Index(e, "://"); i > 1 && !isDrive(e) {
		u, err := url.Parse(e)
		if err != nil || !strings.EqualFold(u.Scheme, "file") {
			return "", false
		}
		p := u.Path
		if len(p) >= 3 && p[0] == '/' && isDrive(p[1:]) {
			p = p[1:]
		}
		e = filepath.FromSlash(p)
	}
	if filepath.Separator == '/' {
		e = strings.ReplaceAll(e, `\`, "/")
	}
	if !filepath.IsAbs(e) {
		e = filepath.Join(dir, e)
	}
	return filepath.Clean(e), true
}

func isDrive(s string) bool {
	return len(s) >= 2 && s[1] == ':' && ((s[0] >= 'a' && s[0] <= 'z') || (s[0] >= 'A' && s[0] <= 'Z'))
}
