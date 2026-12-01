package server

import (
	"io"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/jere-mie/mdview/internal/assets"
)

// shellPrefix est le préfixe réservé aux fichiers du shell.
const shellPrefix = "/_mdview/"

// shellTypes fixe le type des fichiers du shell : un module ES n'est chargé
// que sous un type JavaScript, quelle que soit la base MIME du système.
var shellTypes = map[string]string{
	".js":  "text/javascript; charset=utf-8",
	".mjs": "text/javascript; charset=utf-8",
	".css": "text/css; charset=utf-8",
}

// startTime date les fichiers embarqués, qui n'en ont pas.
var startTime = time.Now()

// renderShell rend la page unique : arbre à droite, fichier en iframe. Le
// shell lit les workspaces par /api/workspaces : la page ne dépend d'aucun.
func (s *Server) renderShell(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if err := s.appTmpl.Execute(w, nil); err != nil {
		http.Error(w, "failed to render shell", http.StatusInternalServerError)
	}
}

// handleShellFile sert les fichiers du shell (app.js, ses modules, app.css,
// logic.mjs), embarqués.
func (s *Server) handleShellFile(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, shellPrefix)
	contentType, known := shellTypes[path.Ext(name)]
	if !known || strings.Contains(name, "/") {
		http.NotFound(w, r)
		return
	}
	f, err := assets.ShellFiles().Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	seeker, ok := f.(io.ReadSeeker)
	if !ok {
		http.Error(w, "failed to read shell file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, name, startTime, seeker)
}
