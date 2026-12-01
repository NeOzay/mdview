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
	s := newTestServer(t, root, "")
	h := s.handler()
	p := func(x string) string { return wsPath(s, x) }

	rec := fetch(t, h, http.MethodGet, "/api/tree?path="+p("/"))
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("code = %d, type = %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	got := decode[[]treeEntry](t, rec.Body.String())
	want := []treeEntry{
		{"Alpha", p("/Alpha/"), true},
		{"lien-zeta", p("/lien-zeta/"), true},
		{"sub", p("/sub/"), true},
		{"zeta", p("/zeta/"), true},
		{"A.md", p("/A.md"), false},
		{"b.md", p("/b.md"), false},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("tree = %v\nwant   %v", got, want)
	}

	sub := decode[[]treeEntry](t, fetch(t, h, http.MethodGet, "/api/tree?path="+p("/sub/")).Body.String())
	if fmt.Sprint(sub) != fmt.Sprint([]treeEntry{{"c.md", p("/sub/c.md"), false}}) {
		t.Fatalf("sub tree = %v", sub)
	}
}

func TestAPITreeRejectsBadPaths(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.md"), "x")
	writeFile(t, filepath.Join(root, ".env.d", "b.md"), "x")
	s := newTestServer(t, root, "")
	h := s.handler()

	cases := map[string]int{
		"/api/tree?path=" + wsPath(s, "/a.md"):    http.StatusNotFound,
		"/api/tree?path=" + wsPath(s, "/absent/"): http.StatusNotFound,
		"/api/tree?path=" + wsPath(s, "/.env.d/"): http.StatusNotFound,
		"/api/tree?path=" + wsPath(s, "/../"):     http.StatusBadRequest,
		"/api/tree?path=/":                        http.StatusNotFound,
		"/api/tree?path=/inconnu-abcdef/":         http.StatusNotFound,
		"/api/tree":                               http.StatusNotFound,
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
	s := newTestServer(t, root, "")
	h := s.handler()

	got := decode[fileList](t, fetch(t, h, http.MethodGet, "/api/files?ws="+testWS(s).id).Body.String())
	want := []string{wsPath(s, "/.claude/implementation/c.md"), wsPath(s, "/a.md"), wsPath(s, "/docs/b.toml"), wsPath(s, "/lien.md")}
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
	s := newTestServer(t, root, "")
	h := s.handler()

	got := decode[fileList](t, fetch(t, h, http.MethodGet, "/api/files?ws="+testWS(s).id).Body.String())
	if len(got.Files) != 4 || !got.Truncated {
		t.Fatalf("files = %v, truncated = %v", got.Files, got.Truncated)
	}
}

func TestAllRoutesReadOnly(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.md"), "x")
	s := newTestServer(t, root, "")
	h := s.handler()

	id := testWS(s).id
	for _, target := range []string{"/", wsPath(s, "/a.md"), wsPath(s, "/a.md?raw"), "/ws", "/api/tree?path=" + wsPath(s, "/"), "/api/files?ws=" + id, "/api/workspaces", "/api/resolve?path=" + root} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
			if method == http.MethodPost && target == writeRoute {
				continue // seule route d'écriture : TestWriteRouteGuarded
			}
			if code := fetch(t, h, method, target).Code; code != http.StatusMethodNotAllowed {
				t.Errorf("%s %s: code = %d, want 405", method, target, code)
			}
		}
	}
	for _, target := range []string{"/api/tree?path=" + wsPath(s, "/"), "/api/files?ws=" + id, "/api/workspaces", wsPath(s, "/a.md")} {
		if code := fetch(t, h, http.MethodHead, target).Code; code != http.StatusOK {
			t.Errorf("HEAD %s: code = %d, want 200", target, code)
		}
	}
}
