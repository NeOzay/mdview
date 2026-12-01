package server

import (
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestRootServesShell(t *testing.T) {
	root := filepath.Join(t.TempDir(), "racine")
	writeFile(t, filepath.Join(root, "a.md"), "# a")
	h := newTestServer(t, root, "").handler()

	rec := fetch(t, h, http.MethodGet, "/")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("code = %d, type = %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	body := rec.Body.String()
	for _, c := range []string{`id="tree"`, `id="content"`, `id="tabs"`, `<script type="module" src="/_mdview/app.js">`, `href="/_mdview/app.css"`, `id="ws-button"`, `id="ws-menu"`} {
		if !strings.Contains(body, c) {
			t.Errorf("expected shell to contain %q", c)
		}
	}
}

func TestShellFilesServed(t *testing.T) {
	h := newTestServer(t, t.TempDir(), "").handler()

	cases := map[string]string{
		"/_mdview/app.js":    "text/javascript; charset=utf-8",
		"/_mdview/logic.mjs": "text/javascript; charset=utf-8",
		"/_mdview/app.css":   "text/css; charset=utf-8",
	}
	for target, want := range cases {
		rec := fetch(t, h, http.MethodGet, target)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != want {
			t.Errorf("%s: code = %d, type = %q, want %q", target, rec.Code, rec.Header().Get("Content-Type"), want)
		}
		if rec.Body.Len() == 0 {
			t.Errorf("%s: empty body", target)
		}
	}
	if !strings.Contains(fetch(t, h, http.MethodGet, "/_mdview/app.js").Body.String(), `from "./logic.mjs"`) {
		t.Errorf("expected app.js to import logic.mjs")
	}
	for _, target := range []string{"/_mdview/app.html", "/_mdview/absent.js", "/_mdview/", "/_mdview/tests/logic.test.mjs"} {
		if code := fetch(t, h, http.MethodGet, target).Code; code != http.StatusNotFound {
			t.Errorf("%s: code = %d, want 404", target, code)
		}
	}
}

// moduleImport relève les modules relatifs qu'un module ES importe.
var moduleImport = regexp.MustCompile(`(?m)(?:^import|\bfrom)\s*"\./([^"]+)"`)

// Tout module qu'app.js importe, de proche en proche, est servi : un module
// absent de //go:embed casserait tout le shell.
func TestShellModulesAllServed(t *testing.T) {
	h := newTestServer(t, t.TempDir(), "").handler()

	seen := map[string]bool{"app.js": true}
	queue := []string{"app.js"}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		rec := fetch(t, h, http.MethodGet, shellPrefix+name)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
			t.Errorf("%s: code = %d, type = %q, want 200 text/javascript", name, rec.Code, rec.Header().Get("Content-Type"))
			continue
		}
		for _, m := range moduleImport.FindAllStringSubmatch(rec.Body.String(), -1) {
			if !seen[m[1]] {
				seen[m[1]] = true
				queue = append(queue, m[1])
			}
		}
	}
	if len(seen) < 3 {
		t.Fatalf("modules relevés = %v : le relevé des imports ne voit rien", seen)
	}
}

func TestDirectoriesRedirectToShell(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "internal", "a.md"), "x")
	writeFile(t, filepath.Join(root, "un dossier", "é", "b.md"), "x")
	s := newTestServer(t, root, "")
	h := s.handler()

	cases := map[string]string{
		"/internal/":            "/#/internal/",
		"/internal":             "/#/internal/",
		"/internal/?raw":        "/#/internal/",
		"/un%20dossier/%C3%A9/": "/#/un%20dossier/%C3%A9/",
	}
	for target, want := range cases {
		rec := fetch(t, h, http.MethodGet, wsPath(s, target))
		want = "/#" + wsPath(s, strings.TrimPrefix(want, "/#"))
		if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != want {
			t.Errorf("%s: code = %d, Location = %q, want 301 %q", target, rec.Code, rec.Header().Get("Location"), want)
		}
	}
}
