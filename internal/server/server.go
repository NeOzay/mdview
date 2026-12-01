package server

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jere-mie/mdview/internal/assets"
	"github.com/jere-mie/mdview/internal/procfs"
	"github.com/jere-mie/mdview/internal/renderer"
	"github.com/jere-mie/mdview/internal/watcher"
)

// listenHost est la seule adresse d'écoute : le démon ne sert que la
// machine locale (S3).
const listenHost = "127.0.0.1"

type Config struct {
	// Paths sont les répertoires servis, un workspace fixe chacun ; aucun,
	// le démon ne sert que les sessions et les chemins ajoutés.
	Paths []string
	// Port est le port d'écoute ; 0 en prend un libre (tests).
	Port     int
	Version  string
	Renderer *renderer.Renderer
}

type Server struct {
	workspaces *registry
	version    string
	port       int
	renderer   *renderer.Renderer
	appTmpl    *template.Template
	listener   net.Listener
	httpServer *http.Server
	hub        *hub
	watchers   *watchers
	// procRoot et sessionsDir sont /proc et ~/.claude/sessions, remplacés
	// en test (sessions.go).
	procRoot    string
	sessionsDir string
	stopReap    chan struct{}
	// allowedHosts porte les noms admis dans l'en-tête Host et l'origine
	// WebSocket (security.go).
	allowedHosts map[string]bool
	upgrader     websocket.Upgrader
}

func New(cfg Config) (*Server, error) {
	if cfg.Renderer == nil {
		return nil, errors.New("renderer is required")
	}

	s := &Server{
		workspaces: newRegistry(),
		version:    cfg.Version,
		renderer:   cfg.Renderer,
		appTmpl:    template.Must(template.New("app").Parse(assets.AppTemplate())),
		hub:        newHub(),
	}
	s.allowedHosts = allowedHostSet(listenHost)
	s.upgrader = websocket.Upgrader{CheckOrigin: s.checkOrigin}

	for _, p := range cfg.Paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("stat path: %w", err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s is not a directory", p)
		}
		if _, err := s.workspaces.addFixed(p); err != nil {
			return nil, err
		}
	}

	s.watchers = newWatchers(watchGrace, s.startWatcher)
	s.procRoot = procfs.Root
	s.sessionsDir = defaultSessionsDir()
	s.workspaces.onChange = s.workspacesChanged

	// Un port pris fait échouer le démarrage : les hooks et la CLI
	// posteraient sinon à un autre démon, ou à rien (S9).
	if cfg.Port < 0 || cfg.Port > 65535 {
		return nil, fmt.Errorf("invalid server port %d", cfg.Port)
	}
	listener, err := net.Listen("tcp", listenAddr(listenHost, cfg.Port))
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", listenAddr(listenHost, cfg.Port), err)
	}
	s.listener = listener
	s.port = listener.Addr().(*net.TCPAddr).Port

	s.stopReap = make(chan struct{})
	go s.reapLoop(s.stopReap)

	s.httpServer = &http.Server{
		Addr:              listenAddr(listenHost, s.port),
		Handler:           s.handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return s, nil
}

// workspacesChanged prévient toutes les connexions que la liste des
// workspaces a changé.
func (s *Server) workspacesChanged() {
	s.hub.BroadcastAll(message{Type: msgWorkspaces})
}

// startWatcher surveille la racine d'un workspace ; ses événements partent
// aux connexions de ce workspace.
func (s *Server) startWatcher(ws *workspace) (io.Closer, error) {
	w, err := watcher.New(ws.root, func(event watcher.Event) { s.onFileEvent(ws, event) })
	if err != nil {
		return nil, fmt.Errorf("create watcher: %w", err)
	}
	return w, nil
}

// onFileEvent traduit un événement du watcher d'un workspace en messages du
// hub : `change` porte le chemin d'URL du fichier, préfixé du workspace,
// `tree` suit une création, une suppression ou un renommage. Un chemin
// refusé ne se diffuse pas.
func (s *Server) onFileEvent(ws *workspace, event watcher.Event) {
	rel, err := filepath.Rel(ws.root, event.Path)
	if err != nil || escapesRoot(rel) || isDeniedPath(rel) {
		return
	}
	s.hub.Broadcast(ws.id, message{Type: msgChange, Path: "/" + ws.id + "/" + filepath.ToSlash(rel)})
	if event.Tree {
		s.hub.Broadcast(ws.id, message{Type: msgTree})
	}
}

// handler rend le routeur enveloppé par le garde : toute route s'enregistre
// ici, et rien ne s'enregistre hors du garde.
func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleWebSocket)
	mux.HandleFunc("/api/workspaces", s.handleWorkspacesRoute)
	mux.HandleFunc("/api/resolve", s.handleResolve)
	mux.HandleFunc("/api/tree", s.handleTree)
	mux.HandleFunc("/api/files", s.handleFiles)
	mux.HandleFunc("/api/chantiers", s.handleChantiers)
	mux.HandleFunc(shellPrefix, s.handleShellFile)
	mux.HandleFunc("/", s.handleRequest)
	return s.guard(mux)
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		err := s.httpServer.Serve(s.listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.stopReap != nil {
		close(s.stopReap)
		s.stopReap = nil
	}
	if err := s.watchers.closeAll(); err != nil {
		return err
	}

	s.hub.Close()
	return s.httpServer.Shutdown(ctx)
}

// handleWebSocket ouvre la connexion d'un client sur le workspace de ?ws= :
// shell ou page, il ne reçoit que les messages de ce workspace, et tient son
// watcher en marche tant qu'il est connecté.
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	ws := s.wsFromQuery(r)
	if ws == nil {
		http.NotFound(w, r)
		return
	}
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	s.hub.Add(conn, ws.id)
	s.watchers.acquire(ws)
	defer func() {
		s.hub.Remove(conn)
		s.watchers.release(ws)
		_ = conn.Close()
	}()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

// handleRequest sert le shell sur /, et un chemin /<ws>/<chemin> dans son
// workspace. Un premier segment qui n'est pas un workspace, demandé depuis
// une page d'un workspace — un lien ou une image absolus-racine —, est
// redirigé sous ce workspace ; sinon il est introuvable.
func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		s.renderShell(w)
		return
	}

	id, rest := splitWsPath(r.URL.Path)
	ws := s.workspaces.get(id)
	if ws == nil {
		if from := s.workspaces.fromReferer(r); from != nil {
			target := "/" + from.id + r.URL.EscapedPath()
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusFound)
			return
		}
		notFoundPage(w, r)
		return
	}
	s.serveWorkspacePath(w, r, ws, rest)
}

// serveWorkspacePath sert rest, chemin sous la racine de ws : il passe
// toujours par ws.resolve. Les liens et le rechargement portent le chemin
// d'URL complet, préfixe compris.
func (s *Server) serveWorkspacePath(w http.ResponseWriter, r *http.Request, ws *workspace, rest string) {
	resolvedPath, err := ws.resolve(rest)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			notFoundPage(w, r)
			return
		}
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	info, err := os.Stat(resolvedPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			notFoundPage(w, r)
			return
		}
		http.Error(w, "failed to read path", http.StatusInternalServerError)
		return
	}

	if info.IsDir() {
		// Un répertoire s'ouvre dans l'arbre du shell : /x/ renvoie vers /#/x/.
		target := r.URL.EscapedPath()
		if !strings.HasSuffix(target, "/") {
			target += "/"
		}
		http.Redirect(w, r, "/#"+target, http.StatusMovedPermanently)
		return
	}

	if _, raw := r.URL.Query()["raw"]; raw {
		serveRaw(w, r, resolvedPath, info)
		return
	}

	if isMarkdownFile(resolvedPath) {
		s.renderMarkdownFile(w, r, ws, resolvedPath, filepath.Base(resolvedPath), r.URL.Path)
		return
	}

	s.serveFile(w, r, ws, resolvedPath, info)
}

// serveRaw sert le fichier tel quel, en texte brut : rien de servi ne
// s'exécute dans l'origine de mdview, un .html pas plus qu'un autre.
func serveRaw(w http.ResponseWriter, r *http.Request, filePath string, info os.FileInfo) {
	f, err := os.Open(filePath)
	if err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

// serveFile rend un fichier texte en page colorée, ou sert un autre fichier
// sous le type de son extension, sans laisser le navigateur le deviner.
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request, ws *workspace, filePath string, info os.FileInfo) {
	f, err := os.Open(filePath)
	if err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	head := make([]byte, renderer.SniffSize)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}
	head = head[:n]

	if renderer.IsText(filePath, head) {
		s.renderCodeFile(w, r, ws, f, info)
		return
	}

	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(filePath)))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if strings.HasPrefix(contentType, "image/svg") {
		// Un SVG ouvert seul est un document : ses scripts ne tournent pas.
		w.Header().Set("Content-Security-Policy", "sandbox")
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func (s *Server) renderCodeFile(w http.ResponseWriter, r *http.Request, ws *workspace, f *os.File, info os.FileInfo) {
	opts := renderer.Options{
		Title:          info.Name(),
		LiveReload:     true,
		ReloadEndpoint: reloadEndpoint(ws),
		ReloadPath:     r.URL.Path,
		RawURL:         (&url.URL{Path: r.URL.Path, RawQuery: "raw"}).String(),
	}

	var rendered []byte
	var err error
	if info.Size() > renderer.MaxCodeSize {
		rendered, err = s.renderer.RenderTooLarge(info.Name(), info.Size(), opts)
	} else {
		var content []byte
		if _, err = f.Seek(0, io.SeekStart); err == nil {
			content, err = io.ReadAll(f)
		}
		if err == nil {
			rendered, err = s.renderer.RenderCode(content, info.Name(), opts)
		}
	}
	if err != nil {
		http.Error(w, "failed to render file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(rendered)
}

// reloadEndpoint est l'adresse WebSocket d'une page de ws : elle ne reçoit
// que les messages de son workspace.
func reloadEndpoint(ws *workspace) string {
	return "/ws?ws=" + url.QueryEscape(ws.id)
}

// renderMarkdownFile rend un Markdown ; reloadPath est le chemin dont un
// message `change` recharge la page.
func (s *Server) renderMarkdownFile(w http.ResponseWriter, r *http.Request, ws *workspace, filePath string, title string, reloadPath string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}

	rendered, err := s.renderer.Render(content, renderer.Options{
		Title:          title,
		LiveReload:     true,
		ReloadEndpoint: reloadEndpoint(ws),
		ReloadPath:     reloadPath,
	})
	if err != nil {
		http.Error(w, "failed to render markdown", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(rendered)
}

func resolvePath(root string, requestPath string) (string, error) {
	for _, segment := range strings.Split(requestPath, "/") {
		if segment == ".." {
			return "", fmt.Errorf("path escapes root: %s", requestPath)
		}
	}

	relative := strings.TrimPrefix(path.Clean("/"+requestPath), "/")
	resolved := filepath.Join(root, filepath.FromSlash(relative))

	rel, err := filepath.Rel(root, resolved)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes root: %s", requestPath)
	}

	return resolved, nil
}

func isMarkdownFile(filePath string) bool {
	switch strings.ToLower(filepath.Ext(filePath)) {
	case ".md", ".markdown", ".mdown", ".mkd":
		return true
	default:
		return false
	}
}

func listenAddr(host string, port int) string {
	return net.JoinHostPort(host, fmt.Sprintf("%d", port))
}

func (s *Server) ListenAddr() string {
	if s.httpServer == nil {
		return ""
	}
	return s.httpServer.Addr
}

// notFoundPage répond 404 par une page lisible dans un onglet du shell : un
// lien vers un fichier supprimé, ou une ancre vers un chemin absent, y
// mène. Un nom refusé y mène aussi, sans rien dire de plus qu'un absent.
func notFoundPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	if r.Method == http.MethodHead {
		return
	}
	fmt.Fprintf(w, `<!doctype html>
<html lang="fr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Introuvable — mdview</title>
<style>
:root { color-scheme: light; --fg: #1f2328; --muted: #59636e; --bg: #ffffff; }
:root[data-theme="dark"] { color-scheme: dark; --fg: #f0f6fc; --muted: #9198a1; --bg: #0d1117; }
body { margin: 0; padding: 48px 24px; background: var(--bg); color: var(--fg);
  font: 15px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif; }
p { margin: 0 0 8px; }
code { color: var(--muted); font: 13px ui-monospace, SFMono-Regular, Menlo, monospace; word-break: break-all; }
</style>
</head>
<body>
<p>Ce fichier n'existe pas.</p>
<p><code>%s</code></p>
</body>
</html>
`, template.HTMLEscapeString(r.URL.Path))
}
