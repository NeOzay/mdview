// Package client parle au démon mdview par son port (D9) : la CLI et les
// hooks de session ne connaissent du démon que 127.0.0.1:<port>.
package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jere-mie/mdview/internal/procfs"
)

// ErrNoDaemon dit qu'aucun démon mdview ne répond sur le port : rien
// n'écoute, ou ce qui écoute n'est pas mdview.
var ErrNoDaemon = errors.New("no mdview daemon")

// ErrNotFound dit que le démon ne connaît pas ce chemin ou ce workspace.
var ErrNotFound = errors.New("not found")

// Session est une session Claude Code d'un workspace.
type Session struct {
	ID     string `json:"id"`
	PID    int    `json:"pid"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Tmux   string `json:"tmux"`
}

// Workspace est un workspace servi par le démon.
type Workspace struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Root     string    `json:"root"`
	Kind     string    `json:"kind"`
	Active   bool      `json:"active"`
	Sessions []Session `json:"sessions"`
}

// Status est la réponse de GET /api/workspaces.
type Status struct {
	Version    string      `json:"version"`
	Port       int         `json:"port"`
	Workspaces []Workspace `json:"workspaces"`
}

// Reply est la réponse d'une action : le workspace touché et l'URL du
// chemin dans celui-ci.
type Reply struct {
	WS  string `json:"ws"`
	URL string `json:"url"`
}

// Client parle au démon de 127.0.0.1:<port>.
type Client struct {
	base string
	http *http.Client
}

// New rend un client du démon du port donné ; timeout borne chaque requête.
func New(port int, timeout time.Duration) *Client {
	return &Client{base: fmt.Sprintf("http://127.0.0.1:%d", port), http: &http.Client{Timeout: timeout}}
}

// Status rend la version, le port et les workspaces du démon. Une réponse
// sans version ne vient pas de mdview : ErrNoDaemon.
func (c *Client) Status() (Status, error) {
	var status Status
	resp, err := c.http.Get(c.base + "/api/workspaces")
	if err != nil {
		return status, ErrNoDaemon
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&status) != nil || status.Version == "" {
		return Status{}, ErrNoDaemon
	}
	return status, nil
}

// Add ajoute un chemin absolu au démon et rend son workspace et son URL.
func (c *Client) Add(path string) (Reply, error) {
	return c.post(map[string]any{"action": "add", "path": path})
}

// Forget retire un workspace du démon.
func (c *Client) Forget(ws string) error {
	_, err := c.post(map[string]any{"action": "forget", "ws": ws})
	return err
}

// SessionStart annonce une session au démon.
func (c *Client) SessionStart(id string, cwd string, pid int, start string) (Reply, error) {
	return c.post(map[string]any{"action": "session-start", "session_id": id, "cwd": cwd, "pid": pid, "starttime": start})
}

// SessionEnd annonce la fin d'une session.
func (c *Client) SessionEnd(id string) error {
	_, err := c.post(map[string]any{"action": "session-end", "session_id": id})
	return err
}

func (c *Client) post(body map[string]any) (Reply, error) {
	var reply Reply
	payload, err := json.Marshal(body)
	if err != nil {
		return reply, err
	}
	req, err := http.NewRequest(http.MethodPost, c.base+"/api/workspaces", bytes.NewReader(payload))
	if err != nil {
		return reply, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Mdview", "1")
	resp, err := c.http.Do(req)
	if err != nil {
		return reply, ErrNoDaemon
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return reply, ErrNotFound
	case resp.StatusCode != http.StatusOK:
		text, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return reply, fmt.Errorf("mdview daemon: %s: %s", resp.Status, strings.TrimSpace(string(text)))
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&reply); err != nil {
		return reply, fmt.Errorf("mdview daemon: unreadable reply: %w", err)
	}
	return reply, nil
}

// shells sont les noms de process sautés en remontant vers la session : le
// hook tourne sous un shell lancé par Claude Code.
var shells = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "fish": true}

// SessionProcess rend le pid et la date de départ du process de la session
// qui a lancé le hook : le premier ancêtre de from (from compris) qui n'est
// pas un shell (D7). Le nom du process de Claude Code varie (« claude », ou
// sa version en arrière-plan) : seul le shell se reconnaît.
func SessionProcess(procRoot string, from int) (int, string, error) {
	pid := from
	for depth := 0; depth < 32 && pid > 1; depth++ {
		stat, err := procfs.Read(procRoot, pid)
		if err != nil {
			return 0, "", err
		}
		if !shells[stat.Comm] {
			return pid, stat.Start, nil
		}
		pid = stat.PPID
	}
	return 0, "", errors.New("session process not found")
}
