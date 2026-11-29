package server

import (
	"net/http"
	"path/filepath"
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
	for _, c := range []string{`id="tree"`, `id="content"`, `id="tabs"`, `<script type="module" src="/_mdview/app.js">`, `href="/_mdview/app.css"`, `racine — mdview`} {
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

func TestFileModeRootStillRendersFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "seul.md"), "# Seul")
	s := newTestServer(t, root, "")
	s.fileMode = true
	s.targetFile = filepath.Join(root, "seul.md")

	body := fetch(t, s.handler(), http.MethodGet, "/").Body.String()
	if strings.Contains(body, `id="tree"`) || !strings.Contains(body, `<h1 id="seul">Seul</h1>`) {
		t.Fatalf("expected file mode to render the file alone")
	}
}

func TestDirectoriesRedirectToShell(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "internal", "a.md"), "x")
	writeFile(t, filepath.Join(root, "un dossier", "é", "b.md"), "x")
	h := newTestServer(t, root, "").handler()

	cases := map[string]string{
		"/internal/":            "/#/internal/",
		"/internal":             "/#/internal/",
		"/internal/?raw":        "/#/internal/",
		"/un%20dossier/%C3%A9/": "/#/un%20dossier/%C3%A9/",
	}
	for target, want := range cases {
		rec := fetch(t, h, http.MethodGet, target)
		if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != want {
			t.Errorf("%s: code = %d, Location = %q, want 301 %q", target, rec.Code, rec.Header().Get("Location"), want)
		}
	}
}

func TestFileModeServesNothingElse(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "seul.md"), "# Seul")
	writeFile(t, filepath.Join(root, "voisin.md"), "# Voisin")
	writeFile(t, filepath.Join(root, "sub", "c.md"), "x")
	s := newTestServer(t, root, "")
	s.fileMode = true
	s.targetFile = filepath.Join(root, "seul.md")
	h := s.handler()

	for _, target := range []string{"/voisin.md", "/sub/", "/seul.md?raw", "/_mdview/nope"} {
		if code := fetch(t, h, http.MethodGet, target).Code; code != http.StatusNotFound {
			t.Errorf("file mode %s: code = %d, want 404", target, code)
		}
	}
}
