package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func fetch(t *testing.T, h http.Handler, method string, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	req.Host = "localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestTextFilesRenderedAsPage(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "contract.toml"), "[t]\na = 1\n")
	writeFile(t, filepath.Join(root, "outil.py"), "def f():\n    return 1\n")
	writeFile(t, filepath.Join(root, "data.json"), "{\"a\": 1}\n")
	writeFile(t, filepath.Join(root, "NOTES"), "texte é\n")
	writeFile(t, filepath.Join(root, "page.html"), "<script>alert(1)</script>")
	s := newTestServer(t, root, "")
	h := s.handler()

	for _, name := range []string{"contract.toml", "outil.py", "data.json", "NOTES", "page.html"} {
		rec := fetch(t, h, http.MethodGet, wsPath(s, "/"+name))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: code = %d", name, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("%s: Content-Type = %q, want text/html", name, ct)
		}
		if cd := rec.Header().Get("Content-Disposition"); cd != "" {
			t.Errorf("%s: Content-Disposition = %q", name, cd)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `class="chroma"`) {
			t.Errorf("%s: expected chroma markup", name)
		}
		if !strings.Contains(body, `href="`+wsPath(s, "/"+name)+`?raw"`) {
			t.Errorf("%s: expected raw link", name)
		}
		if strings.Contains(body, "<script>alert(1)") {
			t.Errorf("%s: unescaped HTML", name)
		}
	}
}

func TestRawServesPlainText(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "page.html"), "<script>alert(1)</script>")
	writeFile(t, filepath.Join(root, "a.toml"), "a = 1\n")
	writeFile(t, filepath.Join(root, "doc.md"), "# Titre\n")
	s := newTestServer(t, root, "")
	h := s.handler()

	for _, name := range []string{"page.html", "a.toml", "doc.md"} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := fetch(t, h, method, wsPath(s, "/"+name+"?raw"))
			if rec.Code != http.StatusOK {
				t.Fatalf("%s %s?raw: code = %d", method, name, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
				t.Errorf("%s %s?raw: Content-Type = %q", method, name, ct)
			}
			if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("%s %s?raw: missing nosniff", method, name)
			}
		}
	}
	if body := fetch(t, h, http.MethodGet, wsPath(s, "/page.html?raw")).Body.String(); body != "<script>alert(1)</script>" {
		t.Errorf("raw body = %q", body)
	}
}

func TestBinaryAndMediaServedAsIs(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "blob.bin"), "<html>\x00\x01\x02")
	writeFile(t, filepath.Join(root, "img.png"), "\x89PNG\r\n\x1a\n")
	writeFile(t, filepath.Join(root, "logo.svg"), "<svg xmlns=\"http://www.w3.org/2000/svg\"><script>alert(1)</script></svg>")
	s := newTestServer(t, root, "")
	h := s.handler()

	cases := map[string]string{
		"blob.bin": "application/octet-stream",
		"img.png":  "image/png",
		"logo.svg": "image/svg+xml",
	}
	for name, want := range cases {
		rec := fetch(t, h, http.MethodGet, wsPath(s, "/"+name))
		if ct := rec.Header().Get("Content-Type"); ct != want {
			t.Errorf("%s: Content-Type = %q, want %q", name, ct, want)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: missing nosniff", name)
		}
	}
	if csp := fetch(t, h, http.MethodGet, wsPath(s, "/logo.svg")).Header().Get("Content-Security-Policy"); csp != "sandbox" {
		t.Errorf("logo.svg: Content-Security-Policy = %q, want sandbox", csp)
	}
}

func TestLargeTextFileLinksToRaw(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "gros.log"), strings.Repeat("ligne de journal\n", (2<<20)/17+10))
	s := newTestServer(t, root, "")
	h := s.handler()

	body := fetch(t, h, http.MethodGet, wsPath(s, "/gros.log")).Body.String()
	if !strings.Contains(body, `class="code-too-large"`) || strings.Contains(body, `class="chroma"`) {
		t.Fatalf("expected a too-large page without highlighting")
	}
}

func TestMissingFileShowsNotFoundPage(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.md"), "x")
	writeFile(t, filepath.Join(root, ".env"), "SECRET=1")
	s := newTestServer(t, root, "")
	h := s.handler()

	for _, target := range []string{"/absent.md", "/dossier/absent.md", "/.env", "/<b>x.md"} {
		rec := fetch(t, h, http.MethodGet, wsPath(s, target))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s: code = %d, want 404", target, rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Ce fichier n'existe pas.") {
			t.Errorf("%s: body = %q, want the not-found message", target, body)
		}
		if strings.Contains(body, "SECRET") || strings.Contains(body, "<b>") {
			t.Errorf("%s: body leaks or is not escaped: %q", target, body)
		}
	}
	if rec := fetch(t, h, http.MethodHead, wsPath(s, "/absent.md")); rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Errorf("HEAD /absent.md: code = %d, body = %d bytes", rec.Code, rec.Body.Len())
	}
}
