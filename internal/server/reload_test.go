package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jere-mie/mdview/internal/watcher"
)

// dialHub ouvre un client WebSocket sur le serveur de test et attend que le
// hub l'ait enregistré.
func dialHub(t *testing.T, s *Server) *websocket.Conn {
	t.Helper()
	ts := httptest.NewServer(s.handler())
	t.Cleanup(ts.Close)
	return dialWS(t, s, ts, testWS(s))
}

// dialWS ouvre un client WebSocket sur le workspace ws et attend que le hub
// l'ait enregistré.
func dialWS(t *testing.T, s *Server, ts *httptest.Server, ws *workspace) *websocket.Conn {
	t.Helper()
	s.hub.mu.Lock()
	before := len(s.hub.conns)
	s.hub.mu.Unlock()
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(ts.URL, "http")+"/ws?ws="+ws.id, nil)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	for i := 0; i < 100; i++ {
		s.hub.mu.Lock()
		n := len(s.hub.conns)
		s.hub.mu.Unlock()
		if n > before {
			return conn
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("hub never registered the connection")
	return nil
}

// readMessages lit jusqu'à max messages, ou jusqu'au délai. Gorilla ne
// relit plus après un délai expiré : seul le dernier appel d'un test peut
// attendre jusqu'au délai.
func readMessages(t *testing.T, conn *websocket.Conn, max int, d time.Duration) []message {
	t.Helper()
	var got []message
	_ = conn.SetReadDeadline(time.Now().Add(d))
	for len(got) < max {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return got
		}
		var m message
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatalf("non-JSON message %q", data)
		}
		got = append(got, m)
	}
	return got
}

func TestFileEventMessages(t *testing.T) {
	root := t.TempDir()
	s := newTestServer(t, root, "")
	conn := dialHub(t, s)

	s.onFileEvent(testWS(s), watcher.Event{Path: filepath.Join(root, "docs", "a b.md")})
	got := readMessages(t, conn, 1, 2*time.Second)
	if len(got) != 1 || got[0] != (message{Type: msgChange, Path: wsPath(s, "/docs/a b.md")}) {
		t.Fatalf("write: messages = %+v", got)
	}

	s.onFileEvent(testWS(s), watcher.Event{Path: filepath.Join(root, "neuf.md"), Tree: true})
	got = readMessages(t, conn, 3, 300*time.Millisecond)
	if len(got) != 2 || got[0] != (message{Type: msgChange, Path: wsPath(s, "/neuf.md")}) || got[1] != (message{Type: msgTree}) {
		t.Fatalf("create: messages = %+v", got)
	}
}

func TestFileEventSilentForDeniedAndOutside(t *testing.T) {
	root := t.TempDir()
	s := newTestServer(t, root, "")
	conn := dialHub(t, s)

	s.onFileEvent(testWS(s), watcher.Event{Path: filepath.Join(root, ".env"), Tree: true})
	s.onFileEvent(testWS(s), watcher.Event{Path: filepath.Join(root, "sub", "cle.pem")})
	s.onFileEvent(testWS(s), watcher.Event{Path: filepath.Join(filepath.Dir(root), "ailleurs.md")})
	if got := readMessages(t, conn, 1, 300*time.Millisecond); len(got) != 0 {
		t.Fatalf("messages = %+v, want none", got)
	}
}

// countingStart compte les watchers démarrés et arrêtés, par workspace.
type countingStart struct {
	mu      sync.Mutex
	started map[string]int
	closed  map[string]int
}

type countingCloser struct {
	c  *countingStart
	id string
}

func (cc countingCloser) Close() error {
	cc.c.mu.Lock()
	defer cc.c.mu.Unlock()
	cc.c.closed[cc.id]++
	return nil
}

func (c *countingStart) start(ws *workspace) (io.Closer, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.started[ws.id]++
	return countingCloser{c, ws.id}, nil
}

func (c *countingStart) counts(id string) (int, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.started[id], c.closed[id]
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("délai dépassé : %s", what)
}

func TestWatcherOnlyWhileWorkspaceWatched(t *testing.T) {
	s := newTestServer(t, t.TempDir(), "")
	wsA, wsB := testWS(s), addRoot(t, s, t.TempDir())
	counter := &countingStart{started: map[string]int{}, closed: map[string]int{}}
	s.watchers = newWatchers(50*time.Millisecond, counter.start)
	ts := httptest.NewServer(s.handler())
	t.Cleanup(ts.Close)

	if s.watchers.running(wsA.id) || s.watchers.running(wsB.id) {
		t.Fatal("un watcher tourne sans connexion")
	}

	first := dialWS(t, s, ts, wsA)
	second := dialWS(t, s, ts, wsA)
	if started, _ := counter.counts(wsA.id); started != 1 || !s.watchers.running(wsA.id) {
		t.Fatalf("deux connexions sur A : %d démarrage(s), running = %v ; want 1, true", started, s.watchers.running(wsA.id))
	}
	if s.watchers.running(wsB.id) {
		t.Fatal("B tourne sans être regardé")
	}

	// Une connexion fermée sur deux : le watcher reste.
	_ = first.Close()
	time.Sleep(120 * time.Millisecond)
	if _, closed := counter.counts(wsA.id); closed != 0 {
		t.Fatal("watcher arrêté alors qu'une connexion reste")
	}

	// La dernière fermée, puis une reconnexion dans la grâce : pas de
	// redémarrage.
	_ = second.Close()
	waitFor(t, "départ des connexions du hub", func() bool {
		s.hub.mu.Lock()
		defer s.hub.mu.Unlock()
		return len(s.hub.conns) == 0
	})
	dialWS(t, s, ts, wsA).Close()
	waitFor(t, "arrêt du watcher de A après la grâce", func() bool { return !s.watchers.running(wsA.id) })
	if started, closed := counter.counts(wsA.id); started != 1 || closed != 1 {
		t.Errorf("A : %d démarrage(s), %d arrêt(s) ; want 1, 1", started, closed)
	}
}

func TestChangeGoesOnlyToItsWorkspace(t *testing.T) {
	rootA, rootB := t.TempDir(), t.TempDir()
	s := newTestServer(t, rootA, "")
	wsA, wsB := testWS(s), addRoot(t, s, rootB)
	ts := httptest.NewServer(s.handler())
	t.Cleanup(ts.Close)
	connA, connB := dialWS(t, s, ts, wsA), dialWS(t, s, ts, wsB)

	s.onFileEvent(wsB, watcher.Event{Path: filepath.Join(rootB, "b.md"), Tree: true})
	got := readMessages(t, connB, 2, 2*time.Second)
	if len(got) != 2 || got[0] != (message{Type: msgChange, Path: "/" + wsB.id + "/b.md"}) || got[1].Type != msgTree {
		t.Fatalf("B : messages = %+v", got)
	}
	if got := readMessages(t, connA, 1, 200*time.Millisecond); len(got) != 0 {
		t.Fatalf("A a reçu un message de B : %+v", got)
	}
}

func TestWebSocketNeedsKnownWorkspace(t *testing.T) {
	s := newTestServer(t, t.TempDir(), "")
	h := s.handler()
	for _, target := range []string{"/ws", "/ws?ws=", "/ws?ws=inconnu-abcdef"} {
		if code := fetch(t, h, http.MethodGet, target).Code; code != http.StatusNotFound {
			t.Errorf("%s: code = %d, want 404", target, code)
		}
	}
}

func TestPagesReloadOnTheirWorkspace(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.md"), "# a")
	writeFile(t, filepath.Join(root, "b.toml"), "a = 1")
	s := newTestServer(t, root, "")
	h := s.handler()
	want := `"/ws?ws=` + testWS(s).id + `"`
	for _, page := range []string{"/a.md", "/b.toml"} {
		if body := fetch(t, h, http.MethodGet, wsPath(s, page)).Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s : endpoint %s absent de la page", page, want)
		}
	}
}
