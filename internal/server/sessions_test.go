package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// post envoie une action à POST /api/workspaces, en-tête X-Mdview compris.
func post(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, writeRoute, strings.NewReader(body))
	req.Host = "localhost"
	req.Header.Set(writeHeader, writeHeaderValue)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// fakeProc écrit <procRoot>/<pid>/stat avec la date de départ start.
func fakeProc(t *testing.T, procRoot string, pid int, start string) {
	t.Helper()
	fields := make([]string, 20)
	for i := range fields {
		fields[i] = "0"
	}
	fields[19] = start
	line := strconv.Itoa(pid) + " (claude code) " + strings.Join(append([]string{"S"}, fields[1:]...), " ") + "\n"
	writeFile(t, filepath.Join(procRoot, strconv.Itoa(pid), "stat"), line)
}

// gitRepo crée un dépôt (un .git répertoire) et rend sa racine.
func gitRepo(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func sessionStartBody(id, cwd string, pid int, start string) string {
	return `{"action":"session-start","session_id":"` + id + `","cwd":"` + cwd + `","pid":` + strconv.Itoa(pid) + `,"starttime":"` + start + `"}`
}

func TestWriteRouteGuarded(t *testing.T) {
	repo := gitRepo(t, t.TempDir())
	s := newTestServer(t, t.TempDir(), "")
	h := s.handler()
	body := sessionStartBody("s1", repo, 42, "100")

	req := httptest.NewRequest(http.MethodPost, writeRoute, strings.NewReader(body))
	req.Host = "localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("sans %s : code = %d, want 403", writeHeader, rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, writeRoute, strings.NewReader(body))
	req.Host = "evil.example"
	req.Header.Set(writeHeader, writeHeaderValue)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMisdirectedRequest {
		t.Errorf("Host étranger : code = %d, want 421", rec.Code)
	}

	// Une autre route n'admet pas de POST, même avec l'en-tête.
	req = httptest.NewRequest(http.MethodPost, "/api/files", nil)
	req.Host = "localhost"
	req.Header.Set(writeHeader, writeHeaderValue)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /api/files : code = %d, want 405", rec.Code)
	}

	if n := len(s.workspaces.all()); n != 1 {
		t.Fatalf("workspaces après les refus = %d, want 1", n)
	}
	if rec := post(t, h, body); rec.Code != http.StatusOK {
		t.Fatalf("avec l'en-tête : code = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}
	if n := len(s.workspaces.all()); n != 2 {
		t.Errorf("workspaces après l'enregistrement = %d, want 2", n)
	}
}

func TestSessionsOfOneRepoShareAWorkspace(t *testing.T) {
	parent := t.TempDir()
	repo := gitRepo(t, filepath.Join(parent, "depot"))
	writeFile(t, filepath.Join(repo, "sub", "a.md"), "# a")
	// Un worktree : .git est un fichier, la racine est la sienne.
	worktree := filepath.Join(repo, ".claude", "worktrees", "branche")
	writeFile(t, filepath.Join(worktree, ".git"), "gitdir: ../../../.git/worktrees/branche\n")
	s := newTestServer(t, t.TempDir(), "")
	h := s.handler()

	first := decode[resolveReply](t, post(t, h, sessionStartBody("s1", repo, 10, "1")).Body.String())
	second := decode[resolveReply](t, post(t, h, sessionStartBody("s2", filepath.Join(repo, "sub"), 11, "1")).Body.String())
	if first.WS == "" || first.WS != second.WS {
		t.Fatalf("deux sessions du dépôt : ws %q et %q, want le même", first.WS, second.WS)
	}
	if want := workspaceID(mustWorkspace(t, repo).realRoot); first.WS != want {
		t.Errorf("ws = %q, want %q (D3, stable)", first.WS, want)
	}
	wt := decode[resolveReply](t, post(t, h, sessionStartBody("s3", worktree, 12, "1")).Body.String())
	if wt.WS == "" || wt.WS == first.WS {
		t.Fatalf("worktree : ws %q, want un second workspace", wt.WS)
	}
	if got := len(s.workspaces.sessionsOf(first.WS)); got != 2 {
		t.Errorf("sessions du dépôt = %d, want 2", got)
	}
	if ws := s.workspaces.get(first.WS); ws.kind != kindSession {
		t.Errorf("sorte = %q, want %q", ws.kind, kindSession)
	}
}

func TestSessionOutsideGitIgnored(t *testing.T) {
	s := newTestServer(t, t.TempDir(), "")
	rec := post(t, s.handler(), sessionStartBody("s1", t.TempDir(), 10, "1"))
	if got := decode[resolveReply](t, rec.Body.String()); rec.Code != http.StatusOK || got.WS != "" {
		t.Fatalf("hors git : code = %d, reply = %+v, want 200 et ws vide", rec.Code, got)
	}
	if n := len(s.workspaces.all()); n != 1 {
		t.Errorf("workspaces = %d, want 1", n)
	}
}

func TestDeadSessionMakesWorkspaceInactive(t *testing.T) {
	repo := gitRepo(t, t.TempDir())
	s := newTestServer(t, t.TempDir(), "")
	h := s.handler()
	fakeProc(t, s.procRoot, 10, "500")
	fakeProc(t, s.procRoot, 11, "600")
	reply := decode[resolveReply](t, post(t, h, sessionStartBody("vivante", repo, 10, "500")).Body.String())
	post(t, h, sessionStartBody("pid-reutilise", repo, 11, "599"))
	post(t, h, sessionStartBody("tuee", repo, 12, "700"))
	ws := s.workspaces.get(reply.WS)

	reap := func() { s.workspaces.reap(func(sess session) bool { return processAlive(s.procRoot, sess) }) }
	reap()
	if got := s.workspaces.sessionsOf(ws.id); len(got) != 1 || got[0].ID != "vivante" {
		t.Fatalf("après le relevé : sessions = %+v, want la seule vivante", got)
	}
	if !s.workspaces.active(ws) {
		t.Fatal("une session vit : workspace inactif")
	}

	// kill -9 : le process disparaît, sans SessionEnd.
	if err := os.RemoveAll(filepath.Join(s.procRoot, "10")); err != nil {
		t.Fatal(err)
	}
	reap()
	if s.workspaces.active(ws) {
		t.Fatal("plus de session vivante : workspace encore actif")
	}
	info := decode[workspacesReply](t, fetch(t, h, http.MethodGet, "/api/workspaces").Body.String())
	if w := info.Workspaces[1]; w.ID != ws.id || w.Active || len(w.Sessions) != 0 {
		t.Errorf("/api/workspaces : %+v, want inactif, sans session", w)
	}
}

func TestSessionEndAndForget(t *testing.T) {
	repo := gitRepo(t, t.TempDir())
	s := newTestServer(t, t.TempDir(), "")
	h := s.handler()
	reply := decode[resolveReply](t, post(t, h, sessionStartBody("s1", repo, 10, "1")).Body.String())
	ws := s.workspaces.get(reply.WS)

	post(t, h, `{"action":"session-end","session_id":"s1"}`)
	if s.workspaces.active(ws) {
		t.Fatal("session-end : workspace encore actif")
	}
	if rec := post(t, h, `{"action":"forget","ws":"`+testWS(s).id+`"}`); rec.Code != http.StatusConflict {
		t.Errorf("oublier un fixe : code = %d, want 409", rec.Code)
	}
	if rec := post(t, h, `{"action":"forget","ws":"inconnu-abcdef"}`); rec.Code != http.StatusNotFound {
		t.Errorf("oublier un inconnu : code = %d, want 404", rec.Code)
	}
	if rec := post(t, h, `{"action":"forget","ws":"`+ws.id+`"}`); rec.Code != http.StatusOK {
		t.Fatalf("oublier : code = %d", rec.Code)
	}
	if s.workspaces.get(ws.id) != nil {
		t.Error("workspace oublié encore servi")
	}
}

func TestAddPath(t *testing.T) {
	parent := t.TempDir()
	fixed := filepath.Join(parent, "fixe")
	other := filepath.Join(parent, "autre")
	writeFile(t, filepath.Join(fixed, "docs", "a.md"), "# a")
	writeFile(t, filepath.Join(other, "b.md"), "# b")
	writeFile(t, filepath.Join(other, ".env"), "SECRET=1")
	s := newTestServer(t, fixed, "")
	h := s.handler()

	// Sous un workspace connu : rien d'ajouté, l'URL dans celui-ci.
	got := decode[resolveReply](t, post(t, h, `{"action":"add","path":"`+filepath.Join(fixed, "docs", "a.md")+`"}`).Body.String())
	if got.WS != testWS(s).id || got.URL != wsPath(s, "/docs/a.md") || len(s.workspaces.all()) != 1 {
		t.Fatalf("add sous un fixe : %+v, %d workspaces", got, len(s.workspaces.all()))
	}

	// Un fichier ailleurs : son répertoire devient un workspace ajouté.
	got = decode[resolveReply](t, post(t, h, `{"action":"add","path":"`+filepath.Join(other, "b.md")+`"}`).Body.String())
	ws := s.workspaces.get(got.WS)
	if ws == nil || ws.kind != kindAdded || got.URL != "/"+ws.id+"/b.md" || !s.workspaces.active(ws) {
		t.Fatalf("add d'un fichier : %+v", got)
	}

	for body, want := range map[string]int{
		`{"action":"add","path":"` + filepath.Join(other, "absent.md") + `"}`: http.StatusNotFound,
		`{"action":"add","path":"` + filepath.Join(other, ".env") + `"}`:      http.StatusNotFound,
		`{"action":"add","path":"relatif"}`:                                   http.StatusBadRequest,
		`{"action":"inconnue"}`:                                               http.StatusBadRequest,
		`pas du json`:                                                         http.StatusBadRequest,
	} {
		if rec := post(t, h, body); rec.Code != want {
			t.Errorf("%s : code = %d, want %d", body, rec.Code, want)
		}
	}
}

func TestSessionStartWithEmptyHome(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // sans .claude/sessions/
	repo := gitRepo(t, t.TempDir())
	s := newTestServer(t, t.TempDir(), "")
	s.sessionsDir = defaultSessionsDir()
	h := s.handler()
	reply := decode[resolveReply](t, post(t, h, sessionStartBody("s1", repo, 10, "1")).Body.String())
	if reply.WS == "" {
		t.Fatal("session non enregistrée sans ~/.claude/sessions/")
	}
	info := decode[workspacesReply](t, fetch(t, h, http.MethodGet, "/api/workspaces").Body.String())
	if w := info.Workspaces[1]; len(w.Sessions) != 1 || w.Sessions[0].Name != "" || w.Sessions[0].Status != "" {
		t.Errorf("sessions = %+v, want une, sans bonus", w.Sessions)
	}
}

func TestSessionBonus(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "10.json"), `{"pid":10,"name":"revue","status":"busy","tmux":"main:1"}`)
	writeFile(t, filepath.Join(dir, "11.json"), `[1, 2]`)
	writeFile(t, filepath.Join(dir, "12.json"), `{"name": 3}`)
	writeFile(t, filepath.Join(dir, "13.abc.key"), `secret`)

	if name, status, tmux := sessionBonus(dir, 10); name != "revue" || status != "busy" || tmux != "main:1" {
		t.Errorf("bonus = %q %q %q", name, status, tmux)
	}
	for _, pid := range []int{11, 12, 13, 99} {
		if name, status, tmux := sessionBonus(dir, pid); name+status+tmux != "" {
			t.Errorf("pid %d : bonus = %q %q %q, want vide", pid, name, status, tmux)
		}
	}
	if name, _, _ := sessionBonus("", 10); name != "" {
		t.Error("sans répertoire : bonus non vide")
	}
}

func TestProcStartField22(t *testing.T) {
	root := t.TempDir()
	fakeProc(t, root, 7, "123456")
	if got := procStart(root, 7); got != "123456" {
		t.Errorf("procStart = %q, want 123456", got)
	}
	if got := procStart(root, 8); got != "" {
		t.Errorf("pid absent : procStart = %q", got)
	}
	// Le vrai /proc : le process du test a une date de départ.
	if _, err := os.Stat("/proc/self/stat"); err == nil {
		if procStart("/proc", os.Getpid()) == "" {
			t.Error("procStart(/proc, pid du test) vide")
		}
	}
}

func TestWorkspacesChangeBroadcast(t *testing.T) {
	repo := gitRepo(t, t.TempDir())
	s := newTestServer(t, t.TempDir(), "")
	conn := dialHub(t, s)
	post(t, s.handler(), sessionStartBody("s1", repo, 10, "1"))
	got := readMessages(t, conn, 1, 2*time.Second)
	if len(got) != 1 || got[0].Type != msgWorkspaces {
		t.Fatalf("messages = %+v, want workspaces", got)
	}
}
