package server

import (
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/jere-mie/mdview/internal/assets"
	"github.com/jere-mie/mdview/internal/renderer"
)

// newTestServer monte un serveur en mode répertoire sur root, sans watcher ni
// écoute réseau.
func newTestServer(t *testing.T, root string, listenHost string) *Server {
	t.Helper()
	s := &Server{
		workspaces:   newRegistry(),
		renderer:     renderer.New(),
		appTmpl:      template.Must(template.New("app").Parse(assets.AppTemplate())),
		hub:          newHub(),
		allowedHosts: allowedHostSet(listenHost),
	}
	if _, err := s.workspaces.addFixed(root); err != nil {
		t.Fatalf("addFixed(root) = %v", err)
	}
	// Aucun watcher réel : un test qui en compte les démarrages remplace
	// s.watchers.
	s.watchers = newWatchers(watchGrace, func(*workspace) (io.Closer, error) { return io.NopCloser(nil), nil })
	s.procRoot = t.TempDir()
	s.sessionsDir = ""
	s.workspaces.onChange = s.workspacesChanged
	s.upgrader = websocket.Upgrader{CheckOrigin: s.checkOrigin}
	t.Cleanup(s.hub.Close)
	t.Cleanup(func() { _ = s.watchers.closeAll() })
	return s
}

// testWS rend le premier workspace du serveur de test.
func testWS(s *Server) *workspace {
	return s.workspaces.all()[0]
}

// wsPath préfixe un chemin sous la racine du workspace du serveur de test.
func wsPath(s *Server, p string) string {
	return "/" + testWS(s).id + p
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, h http.Handler, method string, host string, target string) int {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	req.Host = host
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestGuardRejectsForeignHost(t *testing.T) {
	h := newTestServer(t, t.TempDir(), "").handler()

	for _, host := range []string{"evil.example", "evil.example:8642", "localhost.evil.example", "127.0.0.2:8642", ""} {
		if code := get(t, h, http.MethodGet, host, "/"); code != http.StatusMisdirectedRequest {
			t.Errorf("Host %q: code = %d, want 421", host, code)
		}
	}
}

func TestGuardAcceptsLoopbackAndListenHost(t *testing.T) {
	h := newTestServer(t, t.TempDir(), "mybox").handler()

	for _, host := range []string{"localhost", "localhost:8699", "LOCALHOST:1", "127.0.0.1:8642", "[::1]:8642", "[::1]", "mybox:9000"} {
		if code := get(t, h, http.MethodGet, host, "/"); code != http.StatusOK {
			t.Errorf("Host %q: code = %d, want 200", host, code)
		}
	}
}

func TestGuardAdmitsOnlyGetAndHead(t *testing.T) {
	h := newTestServer(t, t.TempDir(), "").handler()

	if code := get(t, h, http.MethodHead, "localhost", "/"); code != http.StatusOK {
		t.Errorf("HEAD: code = %d, want 200", code)
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		if code := get(t, h, method, "localhost", "/"); code != http.StatusMethodNotAllowed {
			t.Errorf("%s: code = %d, want 405", method, code)
		}
	}
}

func TestWebSocketOrigin(t *testing.T) {
	s := newTestServer(t, t.TempDir(), "")
	ts := httptest.NewServer(s.handler())
	defer ts.Close()
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?ws=" + testWS(s).id

	cases := []struct {
		origin string
		ok     bool
	}{
		{"", true},
		{"http://localhost:8642", true},
		{"http://127.0.0.1:8699", true},
		{"http://evil.example", false},
		{"http://localhost.evil.example:8642", false},
		{"null", false},
	}
	for _, c := range cases {
		header := http.Header{}
		if c.origin != "" {
			header.Set("Origin", c.origin)
		}
		conn, resp, err := websocket.DefaultDialer.Dial(wsURL, header)
		if conn != nil {
			_ = conn.Close()
		}
		if c.ok && err != nil {
			t.Errorf("origin %q: refused (%v), want accepted", c.origin, err)
		}
		if !c.ok {
			if err == nil {
				t.Errorf("origin %q: accepted, want refused", c.origin)
			} else if resp == nil || resp.StatusCode != http.StatusForbidden {
				t.Errorf("origin %q: err = %v, want 403", c.origin, err)
			}
		}
	}
}

func TestIsDeniedName(t *testing.T) {
	denied := []string{".credentials.json", ".env", ".env.local", ".envrc", ".env_local", "a.key", "B.PEM", "server.pem"}
	allowed := []string{".venv", "env.md", "keys.md", "monkey.md", "credentials.json", "README.md"}
	for _, n := range denied {
		if !isDeniedName(n) {
			t.Errorf("isDeniedName(%q) = false, want true", n)
		}
	}
	for _, n := range allowed {
		if isDeniedName(n) {
			t.Errorf("isDeniedName(%q) = true, want false", n)
		}
	}
}

func TestDeniedFilesNotServed(t *testing.T) {
	root := t.TempDir()
	names := []string{".credentials.json", ".env", ".env.local", ".envrc", "a.key", "b.pem"}
	for _, n := range names {
		writeFile(t, filepath.Join(root, n), "secret")
		writeFile(t, filepath.Join(root, "sub", "deep", n), "secret")
	}
	writeFile(t, filepath.Join(root, ".env.d", "visible.md"), "# caché par son répertoire")
	writeFile(t, filepath.Join(root, "ok.md"), "# ok")
	s := newTestServer(t, root, "")
	h := s.handler()

	for _, n := range names {
		for _, target := range []string{"/" + n, "/sub/deep/" + n, "/" + n + "?raw", "/sub/deep/" + n + "?raw"} {
			if code := get(t, h, http.MethodGet, "localhost", wsPath(s, target)); code != http.StatusNotFound {
				t.Errorf("%s: code = %d, want 404", target, code)
			}
		}
	}
	if code := get(t, h, http.MethodGet, "localhost", wsPath(s, "/.env.d/visible.md")); code != http.StatusNotFound {
		t.Errorf("/.env.d/visible.md: code = %d, want 404", code)
	}
	if code := get(t, h, http.MethodGet, "localhost", wsPath(s, "/ok.md")); code != http.StatusOK {
		t.Errorf("/ok.md: code = %d, want 200", code)
	}
}

func TestSymlinks(t *testing.T) {
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "hors.md"), "# hors racine")

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "skills", "outil", "outil.py"), "print('ok')\n")
	writeFile(t, filepath.Join(root, ".env"), "SECRET=1")
	mustSymlink(t, filepath.Join(outside, "hors.md"), filepath.Join(root, "dehors.md"))
	mustSymlink(t, outside, filepath.Join(root, "dossier-dehors"))
	mustSymlink(t, "../skills/outil/outil.py", filepath.Join(root, "bin", "outil"))
	mustSymlink(t, ".env", filepath.Join(root, "innocent.txt"))
	s := newTestServer(t, root, "")
	h := s.handler()

	cases := map[string]int{
		"/dehors.md":              http.StatusNotFound,
		"/dossier-dehors/hors.md": http.StatusNotFound,
		"/dossier-dehors/":        http.StatusNotFound,
		"/innocent.txt":           http.StatusNotFound,
		"/bin/outil":              http.StatusOK,
		"/skills/outil/outil.py":  http.StatusOK,
		"/inexistant.md":          http.StatusNotFound,
		"/bin/":                   http.StatusMovedPermanently,
	}
	for target, want := range cases {
		if code := get(t, h, http.MethodGet, "localhost", wsPath(s, target)); code != want {
			t.Errorf("%s: code = %d, want %d", target, code, want)
		}
	}
}

func TestSymlinkedRootServed(t *testing.T) {
	real := t.TempDir()
	writeFile(t, filepath.Join(real, "a.md"), "# a")
	link := filepath.Join(t.TempDir(), "racine")
	mustSymlink(t, real, link)
	s := newTestServer(t, link, "")
	h := s.handler()

	if code := get(t, h, http.MethodGet, "localhost", wsPath(s, "/a.md")); code != http.StatusOK {
		t.Errorf("/a.md sous une racine liée: code = %d, want 200", code)
	}
}

func mustSymlink(t *testing.T, target string, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
}

func TestDeniedTargetRefusedAtStart(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".env"), "SECRET=1")
	writeFile(t, filepath.Join(dir, ".env.d", "x.md"), "# x")
	writeFile(t, filepath.Join(dir, "a.key"), "k")
	link := filepath.Join(dir, "lien.md")
	mustSymlink(t, filepath.Join(dir, ".env"), link)

	for _, path := range []string{
		filepath.Join(dir, ".env"),
		filepath.Join(dir, ".env.d"),
		filepath.Join(dir, "a.key"),
		link,
	} {
		s, err := New(Config{Paths: []string{path}, Renderer: renderer.New()})
		if err == nil {
			_ = s.listener.Close()
			t.Errorf("New(%s) a démarré, want refus", filepath.Base(path))
		}
	}

	if err := checkServedTarget(filepath.Join(dir, ".env.d", "x.md")); err == nil {
		t.Errorf("checkServedTarget(.env.d/x.md) = nil, want refus")
	}
}
