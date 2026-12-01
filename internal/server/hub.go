package server

import (
	"encoding/json"
	"io"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// hub tient les connexions WebSocket, chacune rangée sous le workspace
// qu'elle regarde : un message ne part qu'aux connexions de son workspace.
type hub struct {
	mu    sync.Mutex
	conns map[*websocket.Conn]string
}

func newHub() *hub {
	return &hub{
		conns: make(map[*websocket.Conn]string),
	}
}

func (h *hub) Add(conn *websocket.Conn, ws string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.conns[conn] = ws
}

func (h *hub) Remove(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, conn)
}

// Types de message du hub.
const (
	msgChange     = "change"     // un fichier a changé : Path le désigne
	msgTree       = "tree"       // l'arborescence a pu changer
	msgWorkspaces = "workspaces" // la liste des workspaces a changé
)

// message est ce que le hub diffuse, en JSON.
type message struct {
	Type string `json:"type"`
	Path string `json:"path,omitempty"`
}

// Broadcast diffuse un message aux connexions du workspace ws.
func (h *hub) Broadcast(ws string, msg message) {
	h.send(msg, func(connWS string) bool { return connWS == ws })
}

// BroadcastAll diffuse un message à toutes les connexions.
func (h *hub) BroadcastAll(msg message) {
	h.send(msg, func(string) bool { return true })
}

func (h *hub) send(msg message, to func(ws string) bool) {
	payload, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.Lock()
	conns := make([]*websocket.Conn, 0, len(h.conns))
	for conn, connWS := range h.conns {
		if to(connWS) {
			conns = append(conns, conn)
		}
	}
	h.mu.Unlock()

	for _, conn := range conns {
		_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
			_ = conn.Close()
			h.Remove(conn)
		}
	}
}

func (h *hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for conn := range h.conns {
		_ = conn.Close()
		delete(h.conns, conn)
	}
}

// watchGrace est le délai entre la dernière connexion fermée d'un workspace
// et l'arrêt de son watcher : un rechargement de page ne le relance pas.
const watchGrace = 30 * time.Second

// watchers démarre le watcher d'un workspace à sa première connexion et
// l'arrête watchGrace après la dernière : un workspace que personne ne
// regarde n'est pas surveillé.
type watchers struct {
	mu      sync.Mutex
	grace   time.Duration
	start   func(*workspace) (io.Closer, error)
	entries map[string]*watchEntry
}

type watchEntry struct {
	refs   int
	closer io.Closer // nil tant que le watcher ne tourne pas
	timer  *time.Timer
}

func newWatchers(grace time.Duration, start func(*workspace) (io.Closer, error)) *watchers {
	return &watchers{grace: grace, start: start, entries: make(map[string]*watchEntry)}
}

// acquire compte une connexion de plus sur ws, et démarre son watcher s'il
// ne tourne pas. Un watcher qui ne démarre pas laisse la connexion sans
// rechargement ; la prochaine acquisition réessaie.
func (w *watchers) acquire(ws *workspace) {
	w.mu.Lock()
	defer w.mu.Unlock()
	entry := w.entries[ws.id]
	if entry == nil {
		entry = &watchEntry{}
		w.entries[ws.id] = entry
	}
	entry.refs++
	if entry.timer != nil {
		entry.timer.Stop()
		entry.timer = nil
	}
	if entry.closer == nil {
		if closer, err := w.start(ws); err == nil {
			entry.closer = closer
		}
	}
}

// release compte une connexion de moins sur ws ; à zéro, le watcher
// s'arrête après la grâce, sauf si une connexion revient avant.
func (w *watchers) release(ws *workspace) {
	w.mu.Lock()
	defer w.mu.Unlock()
	entry := w.entries[ws.id]
	if entry == nil || entry.refs == 0 {
		return
	}
	entry.refs--
	if entry.refs > 0 {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(w.grace, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if entry.timer != timer || entry.refs > 0 {
			return
		}
		if entry.closer != nil {
			_ = entry.closer.Close()
		}
		delete(w.entries, ws.id)
	})
	entry.timer = timer
}

// running dit si le watcher de ws tourne.
func (w *watchers) running(id string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	entry := w.entries[id]
	return entry != nil && entry.closer != nil
}

// closeAll arrête tous les watchers, à l'arrêt du serveur.
func (w *watchers) closeAll() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	var first error
	for id, entry := range w.entries {
		if entry.timer != nil {
			entry.timer.Stop()
		}
		if entry.closer != nil {
			if err := entry.closer.Close(); err != nil && first == nil {
				first = err
			}
		}
		delete(w.entries, id)
	}
	return first
}
