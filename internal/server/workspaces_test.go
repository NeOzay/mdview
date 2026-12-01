package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

// addRoot ajoute un workspace fixe au serveur de test.
func addRoot(t *testing.T, s *Server, root string) *workspace {
	t.Helper()
	ws, err := s.workspaces.addFixed(root)
	if err != nil {
		t.Fatalf("addFixed(%s) = %v", root, err)
	}
	return ws
}

func fetchWithReferer(t *testing.T, h http.Handler, target string, referer string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.Host = "localhost"
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestFixedWorkspacesServedSideBySide(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(a, "a.md"), "# A")
	writeFile(t, filepath.Join(b, "b.md"), "# B")
	s := newTestServer(t, a, "")
	wsA, wsB := testWS(s), addRoot(t, s, b)
	h := s.handler()

	cases := map[string]int{
		"/" + wsA.id + "/a.md": http.StatusOK,
		"/" + wsB.id + "/b.md": http.StatusOK,
		"/" + wsA.id + "/b.md": http.StatusNotFound,
		"/" + wsB.id + "/a.md": http.StatusNotFound,
		"/inconnu-abcdef/a.md": http.StatusNotFound,
		"/a.md":                http.StatusNotFound,
	}
	for target, want := range cases {
		if code := fetch(t, h, http.MethodGet, target).Code; code != want {
			t.Errorf("%s: code = %d, want %d", target, code, want)
		}
	}
}

func TestDuplicateRootGivesOneWorkspace(t *testing.T) {
	root := t.TempDir()
	s := newTestServer(t, root, "")
	link := filepath.Join(t.TempDir(), "lien")
	mustSymlink(t, root, link)
	if again := addRoot(t, s, link); again != testWS(s) {
		t.Errorf("racine déjà servie, par un lien : nouveau workspace %q", again.id)
	}
	if n := len(s.workspaces.all()); n != 1 {
		t.Errorf("workspaces = %d, want 1", n)
	}
}

func TestPathOutsideItsWorkspaceRefused(t *testing.T) {
	parent := t.TempDir()
	a := filepath.Join(parent, "a")
	b := filepath.Join(parent, "b")
	writeFile(t, filepath.Join(a, "a.md"), "# A")
	writeFile(t, filepath.Join(b, "secret.md"), "# B")
	// Un lien de a vers un fichier et un répertoire de b, autre workspace.
	mustSymlink(t, filepath.Join(b, "secret.md"), filepath.Join(a, "lien.md"))
	mustSymlink(t, b, filepath.Join(a, "vers-b"))
	s := newTestServer(t, a, "")
	addRoot(t, s, b)
	h := s.handler()

	for _, target := range []string{
		wsPath(s, "/../b/secret.md"),
		wsPath(s, "/%2e%2e/b/secret.md"),
		wsPath(s, "/lien.md"),
		wsPath(s, "/vers-b/secret.md"),
		wsPath(s, "/vers-b/"),
	} {
		rec := fetch(t, h, http.MethodGet, target)
		if rec.Code == http.StatusOK || rec.Code == http.StatusMovedPermanently {
			t.Errorf("%s: code = %d, want refused", target, rec.Code)
		}
	}
}

func TestUnknownSegmentRedirectedByReferer(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "img", "x.png"), "\x89PNG\r\n\x1a\n")
	s := newTestServer(t, root, "")
	h := s.handler()
	page := "http://localhost" + wsPath(s, "/docs/page.md")

	rec := fetchWithReferer(t, h, "/img/x.png?v=1", page)
	if want := wsPath(s, "/img/x.png") + "?v=1"; rec.Code != http.StatusFound || rec.Header().Get("Location") != want {
		t.Errorf("depuis une page : code = %d, Location = %q, want 302 %q", rec.Code, rec.Header().Get("Location"), want)
	}

	for name, referer := range map[string]string{
		"sans Referer":      "",
		"depuis le shell":   "http://localhost/",
		"autre hôte":        "http://ailleurs.example" + wsPath(s, "/docs/page.md"),
		"workspace inconnu": "http://localhost/inconnu-abcdef/page.md",
	} {
		if rec := fetchWithReferer(t, h, "/img/x.png", referer); rec.Code != http.StatusNotFound {
			t.Errorf("%s : code = %d, want 404", name, rec.Code)
		}
	}
}

func TestWorkspaceRootRedirectsToShell(t *testing.T) {
	s := newTestServer(t, t.TempDir(), "")
	h := s.handler()
	want := "/#" + wsPath(s, "/")
	for _, target := range []string{wsPath(s, ""), wsPath(s, "/")} {
		rec := fetch(t, h, http.MethodGet, target)
		if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != want {
			t.Errorf("%s: code = %d, Location = %q, want 301 %q", target, rec.Code, rec.Header().Get("Location"), want)
		}
	}
}

func TestSplitWsPath(t *testing.T) {
	cases := []struct{ in, id, rest string }{
		{"/ws-abc123/a/b.md", "ws-abc123", "/a/b.md"},
		{"/ws-abc123/", "ws-abc123", "/"},
		{"/ws-abc123", "ws-abc123", "/"},
		{"/", "", "/"},
	}
	for _, c := range cases {
		if id, rest := splitWsPath(c.in); id != c.id || rest != c.rest {
			t.Errorf("splitWsPath(%q) = %q, %q, want %q, %q", c.in, id, rest, c.id, c.rest)
		}
	}
}

func TestAPIWorkspacesLists(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	s := newTestServer(t, a, "")
	s.version, s.port = "9.9.9", 8642
	wsB := addRoot(t, s, b)

	got := decode[workspacesReply](t, fetch(t, s.handler(), http.MethodGet, "/api/workspaces").Body.String())
	if got.Version != "9.9.9" || got.Port != 8642 || len(got.Workspaces) != 2 {
		t.Fatalf("reply = %+v", got)
	}
	if w := got.Workspaces[1]; w.ID != wsB.id || w.Root != b || w.Kind != kindFixed || w.Name != filepath.Base(wsB.realRoot) {
		t.Errorf("second workspace = %+v", w)
	}
	if got.Workspaces[0].ID != testWS(s).id {
		t.Errorf("order: first = %q, want %q", got.Workspaces[0].ID, testWS(s).id)
	}
}

func TestAPIResolveLongestPrefix(t *testing.T) {
	parent := t.TempDir()
	outer := filepath.Join(parent, "outer")
	inner := filepath.Join(outer, "inner")
	writeFile(t, filepath.Join(outer, "o.md"), "# o")
	writeFile(t, filepath.Join(inner, "docs", "i.md"), "# i")
	writeFile(t, filepath.Join(inner, ".env"), "SECRET=1")
	writeFile(t, filepath.Join(parent, "hors.md"), "# hors")
	s := newTestServer(t, outer, "")
	wsOuter, wsInner := testWS(s), addRoot(t, s, inner)
	h := s.handler()

	found := map[string]resolveReply{
		filepath.Join(outer, "o.md"):                 {wsOuter.id, "/" + wsOuter.id + "/o.md"},
		filepath.Join(inner, "docs", "i.md"):         {wsInner.id, "/" + wsInner.id + "/docs/i.md"},
		filepath.Join(inner, "docs"):                 {wsInner.id, "/" + wsInner.id + "/docs/"},
		inner:                                        {wsInner.id, "/" + wsInner.id + "/"},
		filepath.Join(inner, "x", "..", "docs/i.md"): {wsInner.id, "/" + wsInner.id + "/docs/i.md"},
	}
	for abs, want := range found {
		rec := fetch(t, h, http.MethodGet, "/api/resolve?path="+url.QueryEscape(abs))
		if rec.Code != http.StatusOK {
			t.Errorf("%s: code = %d, want 200", abs, rec.Code)
			continue
		}
		if got := decode[resolveReply](t, rec.Body.String()); got != want {
			t.Errorf("%s: %+v, want %+v", abs, got, want)
		}
	}

	for _, abs := range []string{
		filepath.Join(parent, "hors.md"),  // hors de tout workspace
		filepath.Join(inner, ".env"),      // refusé par resolve
		filepath.Join(inner, "absent.md"), // introuvable
		filepath.Join(outer, "..", "hors.md"),
		"docs/i.md", // relatif
		"",
	} {
		if code := fetch(t, h, http.MethodGet, "/api/resolve?path="+url.QueryEscape(abs)).Code; code != http.StatusNotFound {
			t.Errorf("%q: code = %d, want 404", abs, code)
		}
	}
}

func TestAPIFilesNeedsKnownWorkspace(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.md"), "x")
	h := newTestServer(t, root, "").handler()
	for _, target := range []string{"/api/files", "/api/files?ws=", "/api/files?ws=inconnu-abcdef"} {
		if code := fetch(t, h, http.MethodGet, target).Code; code != http.StatusNotFound {
			t.Errorf("%s: code = %d, want 404", target, code)
		}
	}
}

func TestGitBranch(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/main\n")
	// Un worktree : .git est un fichier qui mène à son propre HEAD.
	worktree := filepath.Join(repo, ".claude", "worktrees", "branche")
	writeFile(t, filepath.Join(repo, ".git", "worktrees", "branche", "HEAD"), "ref: refs/heads/branche\n")
	writeFile(t, filepath.Join(worktree, ".git"), "gitdir: ../../../.git/worktrees/branche\n")
	detached := t.TempDir()
	writeFile(t, filepath.Join(detached, ".git", "HEAD"), "0123456789abcdef0123456789abcdef01234567\n")

	cases := []struct{ root, want string }{
		{repo, "main"},
		{worktree, "branche"},
		{detached, "0123456"},
		{t.TempDir(), ""},
	}
	for _, c := range cases {
		if got := gitBranch(c.root); got != c.want {
			t.Errorf("gitBranch(%q) = %q, want %q", c.root, got, c.want)
		}
	}
}

func TestAPIWorkspacesActiveFirst(t *testing.T) {
	repo := gitRepo(t, t.TempDir())
	writeFile(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/feature\n")
	writeFile(t, filepath.Join(repo, ".claude", "implementation", "chose.md"),
		"+++\nslug = \"chose\"\ntitre = \"Une chose\"\nstatut = \"en-cours\"\n+++\n")
	s := newTestServer(t, t.TempDir(), "")
	h := s.handler()

	session := decode[resolveReply](t, post(t, h, sessionStartBody("s1", repo, 10, "1")).Body.String())
	post(t, h, `{"action":"session-end","session_id":"s1"}`)
	fixed := addRoot(t, s, t.TempDir())

	got := decode[workspacesReply](t, fetch(t, h, http.MethodGet, "/api/workspaces").Body.String()).Workspaces
	ids := []string{got[0].ID, got[1].ID, got[2].ID}
	want := []string{testWS(s).id, fixed.id, session.WS}
	if strings.Join(ids, " ") != strings.Join(want, " ") {
		t.Fatalf("ordre = %v, want %v (actifs puis inactifs)", ids, want)
	}
	last := got[2]
	if last.Active || last.Branch != "feature" {
		t.Errorf("workspace de session = active %v, branche %q", last.Active, last.Branch)
	}
	if c := last.Chantier; c == nil || c.Slug != "chose" || c.Titre != "Une chose" || !strings.HasPrefix(c.Suivi, "/"+session.WS+"/") {
		t.Errorf("chantier = %+v", c)
	}
	if got[0].Chantier != nil {
		t.Errorf("workspace sans Suivi : chantier = %+v, want nil", got[0].Chantier)
	}
}
