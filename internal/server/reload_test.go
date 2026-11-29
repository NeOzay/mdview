package server

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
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
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(ts.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	for i := 0; i < 100; i++ {
		s.hub.mu.Lock()
		n := len(s.hub.conns)
		s.hub.mu.Unlock()
		if n > 0 {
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

	s.onFileEvent(watcher.Event{Path: filepath.Join(root, "docs", "a b.md")})
	got := readMessages(t, conn, 1, 2*time.Second)
	if len(got) != 1 || got[0] != (message{Type: msgChange, Path: "/docs/a b.md"}) {
		t.Fatalf("write: messages = %+v", got)
	}

	s.onFileEvent(watcher.Event{Path: filepath.Join(root, "neuf.md"), Tree: true})
	got = readMessages(t, conn, 3, 300*time.Millisecond)
	if len(got) != 2 || got[0] != (message{Type: msgChange, Path: "/neuf.md"}) || got[1] != (message{Type: msgTree}) {
		t.Fatalf("create: messages = %+v", got)
	}
}

func TestFileEventSilentForDeniedAndOutside(t *testing.T) {
	root := t.TempDir()
	s := newTestServer(t, root, "")
	conn := dialHub(t, s)

	s.onFileEvent(watcher.Event{Path: filepath.Join(root, ".env"), Tree: true})
	s.onFileEvent(watcher.Event{Path: filepath.Join(root, "sub", "cle.pem")})
	s.onFileEvent(watcher.Event{Path: filepath.Join(filepath.Dir(root), "ailleurs.md")})
	if got := readMessages(t, conn, 1, 300*time.Millisecond); len(got) != 0 {
		t.Fatalf("messages = %+v, want none", got)
	}
}
