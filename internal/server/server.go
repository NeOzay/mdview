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
	"github.com/jere-mie/mdview/internal/renderer"
	"github.com/jere-mie/mdview/internal/watcher"
)

type Config struct {
	Path     string
	Port     int
	Host     string
	Version  string
	Renderer *renderer.Renderer
}

type Server struct {
	rootPath   string
	realRoot   string
	targetFile string
	fileMode   bool
	version    string
	renderer   *renderer.Renderer
	appTmpl    *template.Template
	listener   net.Listener
	httpServer *http.Server
	hub        *hub
	watcher    *watcher.Watcher
	// allowedHosts porte les noms admis dans l'en-tête Host et l'origine
	// WebSocket (security.go).
	allowedHosts map[string]bool
	upgrader     websocket.Upgrader
}

func New(cfg Config) (*Server, error) {
	if cfg.Renderer == nil {
		return nil, errors.New("renderer is required")
	}

	info, err := os.Stat(cfg.Path)
	if err != nil {
		return nil, fmt.Errorf("stat path: %w", err)
	}
	if err := checkServedTarget(cfg.Path); err != nil {
		return nil, err
	}

	s := &Server{
		version:  cfg.Version,
		renderer: cfg.Renderer,
		appTmpl:  template.Must(template.New("app").Parse(assets.AppTemplate())),
		hub:      newHub(),
	}
	s.allowedHosts = allowedHostSet(cfg.Host)
	s.upgrader = websocket.Upgrader{CheckOrigin: s.checkOrigin}

	if info.IsDir() {
		s.rootPath = cfg.Path
	} else {
		s.fileMode = true
		s.targetFile = cfg.Path
		s.rootPath = filepath.Dir(cfg.Path)
	}
	if s.realRoot, err = filepath.EvalSymlinks(s.rootPath); err != nil {
		return nil, fmt.Errorf("resolve root: %w", err)
	}

	fileWatcher, err := watcher.New(cfg.Path, s.onFileEvent)
	if err != nil {
		return nil, fmt.Errorf("create watcher: %w", err)
	}
	s.watcher = fileWatcher

	listener, actualPort, err := listenWithFallback(cfg.Host, cfg.Port, 1000)
	if err != nil {
		_ = s.watcher.Close()
		return nil, err
	}
	s.listener = listener

	s.httpServer = &http.Server{
		Addr:              listenAddr(cfg.Host, actualPort),
		Handler:           s.handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return s, nil
}

// onFileEvent traduit un événement du watcher en messages du hub : `change`
// porte le chemin d'URL du fichier, `tree` suit une création, une suppression
// ou un renommage. Un chemin refusé ne se diffuse pas.
func (s *Server) onFileEvent(event watcher.Event) {
	rel, err := filepath.Rel(s.rootPath, event.Path)
	if err != nil || escapesRoot(rel) || isDeniedPath(rel) {
		return
	}
	s.hub.Broadcast(message{Type: msgChange, Path: "/" + filepath.ToSlash(rel)})
	if event.Tree && !s.fileMode {
		s.hub.Broadcast(message{Type: msgTree})
	}
}

// handler rend le routeur enveloppé par le garde : toute route s'enregistre
// ici, et rien ne s'enregistre hors du garde.
func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleWebSocket)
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
	if s.watcher != nil {
		if err := s.watcher.Close(); err != nil {
			return err
		}
	}

	s.hub.Close()
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	s.hub.Add(conn)
	defer func() {
		s.hub.Remove(conn)
		_ = conn.Close()
	}()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) {
	if s.fileMode {
		s.handleFileMode(w, r)
		return
	}

	s.handleDirectoryMode(w, r)
}

func (s *Server) handleFileMode(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	s.renderMarkdownFile(w, r, s.targetFile, filepath.Base(s.targetFile), "/"+filepath.Base(s.targetFile))
}

func (s *Server) handleDirectoryMode(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		s.renderShell(w)
		return
	}

	resolvedPath, err := s.resolve(r.URL.Path)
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
		s.renderMarkdownFile(w, r, resolvedPath, filepath.Base(resolvedPath), r.URL.Path)
		return
	}

	s.serveFile(w, r, resolvedPath, info)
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
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request, filePath string, info os.FileInfo) {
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
		s.renderCodeFile(w, r, f, info)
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

func (s *Server) renderCodeFile(w http.ResponseWriter, r *http.Request, f *os.File, info os.FileInfo) {
	opts := renderer.Options{
		Title:          info.Name(),
		LiveReload:     true,
		ReloadEndpoint: "/ws",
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

// renderMarkdownFile rend un Markdown ; reloadPath est le chemin dont un
// message `change` recharge la page.
func (s *Server) renderMarkdownFile(w http.ResponseWriter, r *http.Request, filePath string, title string, reloadPath string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}

	rendered, err := s.renderer.Render(content, renderer.Options{
		Title:          title,
		LiveReload:     true,
		ReloadEndpoint: "/ws",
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
	if host == "" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, fmt.Sprintf("%d", port))
}

func listenWithFallback(host string, startPort int, maxAttempts int) (net.Listener, int, error) {
	if host == "" {
		host = "127.0.0.1"
	}
	if startPort < 1 || startPort > 65535 {
		return nil, 0, fmt.Errorf("invalid server port %d", startPort)
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts && startPort+attempt <= 65535; attempt++ {
		candidatePort := startPort + attempt
		listener, err := net.Listen("tcp", listenAddr(host, candidatePort))
		if err == nil {
			return listener, candidatePort, nil
		}
		lastErr = err
	}

	if lastErr == nil {
		lastErr = errors.New("no ports available")
	}
	return nil, 0, fmt.Errorf("listen on %s starting at %d: %w", host, startPort, lastErr)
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
