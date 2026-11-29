package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

func decode[T any](t *testing.T, body string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("json: %v (%q)", err, body)
	}
	return v
}

func TestAPITreeOrderedWithoutDenied(t *testing.T) {
	outside := t.TempDir()
	root := t.TempDir()
	for _, f := range []string{"b.md", "A.md", ".env", "k.pem", "zeta/x.md", "Alpha/y.md", "sub/c.md", "sub/.credentials.json"} {
		writeFile(t, filepath.Join(root, f), "x")
	}
	mustSymlink(t, outside, filepath.Join(root, "dehors"))
	mustSymlink(t, "zeta", filepath.Join(root, "lien-zeta"))
	h := newTestServer(t, root, "").handler()

	rec := fetch(t, h, http.MethodGet, "/api/tree?path=/")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("code = %d, type = %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	got := decode[[]treeEntry](t, rec.Body.String())
	want := []treeEntry{
		{"Alpha", "/Alpha/", true},
		{"lien-zeta", "/lien-zeta/", true},
		{"sub", "/sub/", true},
		{"zeta", "/zeta/", true},
		{"A.md", "/A.md", false},
		{"b.md", "/b.md", false},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("tree = %v\nwant   %v", got, want)
	}

	sub := decode[[]treeEntry](t, fetch(t, h, http.MethodGet, "/api/tree?path=/sub/").Body.String())
	if fmt.Sprint(sub) != fmt.Sprint([]treeEntry{{"c.md", "/sub/c.md", false}}) {
		t.Fatalf("sub tree = %v", sub)
	}
}

func TestAPITreeRejectsBadPaths(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.md"), "x")
	writeFile(t, filepath.Join(root, ".env.d", "b.md"), "x")
	h := newTestServer(t, root, "").handler()

	cases := map[string]int{
		"/api/tree?path=/a.md":    http.StatusNotFound,
		"/api/tree?path=/absent/": http.StatusNotFound,
		"/api/tree?path=/.env.d/": http.StatusNotFound,
		"/api/tree?path=/../":     http.StatusBadRequest,
	}
	for target, want := range cases {
		if code := fetch(t, h, http.MethodGet, target).Code; code != want {
			t.Errorf("%s: code = %d, want %d", target, code, want)
		}
	}
}

func TestAPIFilesExcludesIgnoredAndDenied(t *testing.T) {
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "hors.md"), "x")
	root := t.TempDir()
	for _, f := range []string{
		"a.md", "docs/b.toml", ".claude/implementation/c.md",
		".git/HEAD", ".venv/lib/x.py", "node_modules/m/i.js", "sub/node_modules/j.js",
		".credentials.json", ".envrc", "sub/k.key", ".env.d/z.md",
	} {
		writeFile(t, filepath.Join(root, f), "x")
	}
	mustSymlink(t, filepath.Join(outside, "hors.md"), filepath.Join(root, "dehors.md"))
	mustSymlink(t, "a.md", filepath.Join(root, "lien.md"))
	h := newTestServer(t, root, "").handler()

	got := decode[fileList](t, fetch(t, h, http.MethodGet, "/api/files").Body.String())
	want := []string{"/.claude/implementation/c.md", "/a.md", "/docs/b.toml", "/lien.md"}
	if fmt.Sprint(got.Files) != fmt.Sprint(want) || got.Truncated {
		t.Fatalf("files = %v (truncated %v)\nwant    %v", got.Files, got.Truncated, want)
	}
}

func TestAPIFilesCapped(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 10; i++ {
		writeFile(t, filepath.Join(root, fmt.Sprintf("f%02d.md", i)), "x")
	}
	saved := maxListedFiles
	maxListedFiles = 4
	t.Cleanup(func() { maxListedFiles = saved })
	h := newTestServer(t, root, "").handler()

	got := decode[fileList](t, fetch(t, h, http.MethodGet, "/api/files").Body.String())
	if len(got.Files) != 4 || !got.Truncated {
		t.Fatalf("files = %v, truncated = %v", got.Files, got.Truncated)
	}
}

func TestAllRoutesReadOnly(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.md"), "x")
	h := newTestServer(t, root, "").handler()

	for _, target := range []string{"/", "/a.md", "/a.md?raw", "/ws", "/api/tree?path=/", "/api/files"} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
			if code := fetch(t, h, method, target).Code; code != http.StatusMethodNotAllowed {
				t.Errorf("%s %s: code = %d, want 405", method, target, code)
			}
		}
	}
	for _, target := range []string{"/api/tree?path=/", "/api/files", "/a.md"} {
		if code := fetch(t, h, http.MethodHead, target).Code; code != http.StatusOK {
			t.Errorf("HEAD %s: code = %d, want 200", target, code)
		}
	}
}

func TestAPIHiddenInFileMode(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.md"), "x")
	s := newTestServer(t, root, "")
	s.fileMode = true
	s.targetFile = filepath.Join(root, "a.md")
	h := s.handler()

	for _, target := range []string{"/api/tree?path=/", "/api/files"} {
		if code := fetch(t, h, http.MethodGet, target).Code; code != http.StatusNotFound {
			t.Errorf("%s in file mode: code = %d, want 404", target, code)
		}
	}
}
