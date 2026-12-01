package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// maxListedFiles plafonne /api/files : au-delà, la liste est tronquée.
var maxListedFiles = 50000

// treeEntry est une entrée d'un répertoire, telle que l'arbre l'affiche.
type treeEntry struct {
	Name string `json:"name"`
	Path string `json:"path"` // chemin d'URL ; « / » final pour un répertoire
	Dir  bool   `json:"dir"`
}

// workspaceInfo décrit un workspace pour le shell et la CLI.
type workspaceInfo struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Root     string        `json:"root"`
	Kind     string        `json:"kind"`
	Active   bool          `json:"active"`
	Sessions []sessionInfo `json:"sessions"`
	Branch   string        `json:"branch"`   // branche de HEAD, sha court détaché ; vide hors git
	Chantier *chantierRef  `json:"chantier"` // premier Chantier en cours ; nil sans
}

// chantierRef nomme le Chantier en cours d'un workspace dans le sélecteur.
type chantierRef struct {
	Slug   string `json:"slug"`
	Titre  string `json:"titre"`
	Statut string `json:"statut"`
	Suivi  string `json:"suivi"`
}

// sessionInfo décrit une session ; name, status et tmux viennent du bonus
// ~/.claude/sessions/<pid>.json, vides sans lui (D8).
type sessionInfo struct {
	ID     string `json:"id"`
	PID    int    `json:"pid"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Tmux   string `json:"tmux"`
}

// workspaceRequest est le corps de POST /api/workspaces (D5).
type workspaceRequest struct {
	Action    string `json:"action"` // session-start, session-end, add, forget
	SessionID string `json:"session_id"`
	CWD       string `json:"cwd"`
	PID       int    `json:"pid"`
	Start     string `json:"starttime"`
	Path      string `json:"path"`
	WS        string `json:"ws"`
}

// maxRequestBody borne le corps d'un POST.
const maxRequestBody = 64 << 10

// workspacesReply répond à GET /api/workspaces : la version sert à la CLI
// pour s'assurer qu'elle parle à mdview.
type workspacesReply struct {
	Version    string          `json:"version"`
	Port       int             `json:"port"`
	Workspaces []workspaceInfo `json:"workspaces"`
}

// resolveReply répond à GET /api/resolve.
type resolveReply struct {
	WS  string `json:"ws"`
	URL string `json:"url"`
}

type fileList struct {
	Files     []string `json:"files"`
	Truncated bool     `json:"truncated"`
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(value)
}

// wsFromQuery rend le workspace nommé par ?ws=, nil s'il manque ou est
// inconnu.
func (s *Server) wsFromQuery(r *http.Request) *workspace {
	return s.workspaces.get(r.URL.Query().Get("ws"))
}

// handleWorkspacesRoute sert GET et POST /api/workspaces ; le garde n'admet
// le POST qu'avec l'en-tête X-Mdview.
func (s *Server) handleWorkspacesRoute(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.handlePostWorkspaces(w, r)
		return
	}
	s.handleWorkspaces(w, r)
}

// handleWorkspaces rend la version, le port et les workspaces servis, avec
// leurs sessions, leur branche et leur Chantier en cours : les actifs
// d'abord, puis les inactifs, chacun dans l'ordre d'arrivée.
func (s *Server) handleWorkspaces(w http.ResponseWriter, r *http.Request) {
	reply := workspacesReply{Version: s.version, Port: s.port, Workspaces: []workspaceInfo{}}
	for _, ws := range s.workspaces.all() {
		info := workspaceInfo{
			ID: ws.id, Name: filepath.Base(ws.realRoot), Root: ws.root, Kind: ws.kind,
			Active: s.workspaces.active(ws), Sessions: []sessionInfo{},
			Branch: gitBranch(ws.realRoot),
		}
		if found := ws.listChantiers(); len(found) > 0 {
			c := found[0]
			info.Chantier = &chantierRef{Slug: c.Slug, Titre: c.Titre, Statut: c.Statut, Suivi: ws.url(c.Suivi)}
		}
		for _, sess := range s.workspaces.sessionsOf(ws.id) {
			name, status, tmux := sessionBonus(s.sessionsDir, sess.PID)
			info.Sessions = append(info.Sessions, sessionInfo{ID: sess.ID, PID: sess.PID, Name: name, Status: status, Tmux: tmux})
		}
		reply.Workspaces = append(reply.Workspaces, info)
	}
	sort.SliceStable(reply.Workspaces, func(i, j int) bool {
		return reply.Workspaces[i].Active && !reply.Workspaces[j].Active
	})
	writeJSON(w, reply)
}

// handlePostWorkspaces applique une action au registre : arrivée ou départ
// d'une session, ajout d'un chemin, oubli d'un workspace. Il rend
// { ws, url } du workspace touché ; ws vide pour une session hors git,
// ignorée.
func (s *Server) handlePostWorkspaces(w http.ResponseWriter, r *http.Request) {
	var req workspaceRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBody)).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	switch req.Action {
	case "session-start":
		if req.SessionID == "" || !filepath.IsAbs(req.CWD) || req.PID <= 0 || req.Start == "" {
			http.Error(w, "session_id, absolute cwd, pid and starttime are required", http.StatusBadRequest)
			return
		}
		ws, err := s.workspaces.sessionStart(session{ID: req.SessionID, PID: req.PID, Start: req.Start}, req.CWD)
		if err != nil {
			http.Error(w, "cannot serve this directory", http.StatusUnprocessableEntity)
			return
		}
		if ws == nil {
			writeJSON(w, resolveReply{})
			return
		}
		writeJSON(w, resolveReply{WS: ws.id, URL: ws.url("/")})
	case "session-end":
		if req.SessionID == "" {
			http.Error(w, "session_id is required", http.StatusBadRequest)
			return
		}
		s.workspaces.sessionEnd(req.SessionID)
		writeJSON(w, resolveReply{})
	case "add":
		if !filepath.IsAbs(req.Path) {
			http.Error(w, "absolute path is required", http.StatusBadRequest)
			return
		}
		ws, url, err := s.workspaces.add(req.Path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "cannot serve this path", http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, resolveReply{WS: ws.id, URL: url})
	case "forget":
		switch err := s.workspaces.forget(req.WS); {
		case errors.Is(err, errUnknownWorkspace):
			http.NotFound(w, r)
		case errors.Is(err, errFixedWorkspace):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			writeJSON(w, resolveReply{WS: req.WS})
		}
	default:
		http.Error(w, "unknown action", http.StatusBadRequest)
	}
}

// handleResolve rend, pour un chemin absolu, le workspace de plus long
// préfixe et l'URL du chemin dans celui-ci ; 404 si aucun workspace ne le
// contient, ou si resolve le refuse ou ne le trouve pas.
func (s *Server) handleResolve(w http.ResponseWriter, r *http.Request) {
	abs := r.URL.Query().Get("path")
	if !filepath.IsAbs(abs) {
		http.NotFound(w, r)
		return
	}
	ws, rel := s.workspaces.forAbsolute(filepath.Clean(abs))
	if ws == nil {
		http.NotFound(w, r)
		return
	}
	urlPath := ws.urlFor(filepath.Join(ws.root, rel))
	if urlPath == "" {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, resolveReply{WS: ws.id, URL: ws.url(urlPath)})
}

// handleTree rend les entrées d'un répertoire, dossiers d'abord : l'arbre se
// charge au dépliage. Le chemin demandé et ceux des entrées portent le
// préfixe /<ws>/. Une entrée que resolve refuse n'y figure pas.
func (s *Server) handleTree(w http.ResponseWriter, r *http.Request) {
	id, urlPath := splitWsPath(r.URL.Query().Get("path"))
	ws := s.workspaces.get(id)
	if ws == nil {
		http.NotFound(w, r)
		return
	}
	dirPath, err := ws.resolve(urlPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	info, err := os.Stat(dirPath)
	if err != nil || !info.IsDir() {
		http.NotFound(w, r)
		return
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		http.Error(w, "failed to read directory", http.StatusInternalServerError)
		return
	}

	base := "/" + strings.Trim(path.Clean("/"+urlPath), "/")
	listing := make([]treeEntry, 0, len(entries))
	for _, entry := range entries {
		entryURL := path.Join(base, entry.Name())
		resolved, err := ws.resolve(entryURL)
		if err != nil {
			continue
		}
		isDir := entry.IsDir()
		if entry.Type()&fs.ModeSymlink != 0 {
			target, err := os.Stat(resolved)
			if err != nil {
				continue
			}
			isDir = target.IsDir()
		}
		if isDir {
			entryURL += "/"
		}
		listing = append(listing, treeEntry{Name: entry.Name(), Path: ws.url(entryURL), Dir: isDir})
	}

	sort.Slice(listing, func(i, j int) bool {
		if listing[i].Dir != listing[j].Dir {
			return listing[i].Dir
		}
		return strings.ToLower(listing[i].Name) < strings.ToLower(listing[j].Name)
	})
	writeJSON(w, listing)
}

// handleFiles rend la liste plate des fichiers du workspace de ?ws=, chemins
// préfixés, pour la recherche par nom (workspace.listFiles).
func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	ws := s.wsFromQuery(r)
	if ws == nil {
		http.NotFound(w, r)
		return
	}
	list, err := ws.listFiles()
	if err != nil {
		http.Error(w, "failed to list files", http.StatusInternalServerError)
		return
	}
	for i, f := range list.Files {
		list.Files[i] = ws.url(f)
	}
	writeJSON(w, list)
}
