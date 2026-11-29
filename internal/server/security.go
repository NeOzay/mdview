package server

import (
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

// errDenied et errOutside enveloppent fs.ErrNotExist : un chemin refusé se
// présente comme un fichier absent, sans dire qu'il existe.
var (
	errDenied  = fmt.Errorf("path denied: %w", fs.ErrNotExist)
	errOutside = fmt.Errorf("link target outside root: %w", fs.ErrNotExist)
)

// loopbackHosts sont les noms toujours admis dans l'en-tête Host, quel que
// soit le port.
var loopbackHosts = []string{"localhost", "127.0.0.1", "::1"}

// allowedHostSet rend les noms admis : les noms de boucle locale, plus la
// valeur de -H.
func allowedHostSet(listenHost string) map[string]bool {
	set := make(map[string]bool, len(loopbackHosts)+1)
	for _, h := range loopbackHosts {
		set[h] = true
	}
	if h := hostName(listenHost); h != "" {
		set[h] = true
	}
	return set
}

// hostName extrait le nom d'un en-tête Host, sans port ni crochets IPv6, en
// minuscules.
func hostName(hostport string) string {
	h := hostport
	if host, _, err := net.SplitHostPort(hostport); err == nil {
		h = host
	}
	h = strings.TrimSuffix(strings.TrimPrefix(h, "["), "]")
	return strings.ToLower(strings.TrimSuffix(h, "."))
}

// guard enveloppe tout le routeur : aucune requête, WebSocket compris,
// n'atteint un handler sans passer par lui.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.allowedHosts[hostName(r.Host)] {
			http.Error(w, "misdirected request", http.StatusMisdirectedRequest)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// checkOrigin admet une poignée de main WebSocket sans en-tête Origin, ou dont
// l'origine porte un nom admis.
func (s *Server) checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	return s.allowedHosts[hostName(u.Host)]
}

// isDeniedName dit si un nom de fichier ou de répertoire ne se sert jamais.
func isDeniedName(name string) bool {
	n := strings.ToLower(name)
	return n == ".credentials.json" ||
		strings.HasPrefix(n, ".env") ||
		strings.HasSuffix(n, ".key") ||
		strings.HasSuffix(n, ".pem")
}

// isDeniedPath dit si un segment d'un chemin relatif porte un nom refusé.
func isDeniedPath(rel string) bool {
	for _, segment := range strings.Split(filepath.ToSlash(rel), "/") {
		if isDeniedName(segment) {
			return true
		}
	}
	return false
}

// checkServedTarget refuse de démarrer sur un chemin dont un segment porte un
// nom de la liste de refus, tel quel ou après résolution des liens : passé en
// argument, il échapperait à resolve, qui ne juge que les chemins sous la
// racine.
func checkServedTarget(path string) error {
	paths := []string{path}
	if target, err := filepath.EvalSymlinks(path); err == nil {
		paths = append(paths, target)
	}
	for _, p := range paths {
		if isDeniedPath(p) {
			return fmt.Errorf("refusing to serve %s: %w", path, errDenied)
		}
	}
	return nil
}

func escapesRoot(rel string) bool {
	return rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel)
}

// resolve traduit un chemin d'URL en chemin de fichier sous la racine. Il
// refuse la remontée, les noms de la liste de refus — sur le chemin demandé
// comme sur la cible des liens — et les liens dont la cible sort de la racine.
// Tout handler qui lit le disque passe par lui.
func (s *Server) resolve(urlPath string) (string, error) {
	resolved, err := resolvePath(s.rootPath, urlPath)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(s.rootPath, resolved)
	if err != nil {
		return "", err
	}
	if isDeniedPath(rel) {
		return "", errDenied
	}

	target, err := filepath.EvalSymlinks(resolved)
	if err != nil {
		return "", err
	}
	relTarget, err := filepath.Rel(s.realRoot, target)
	if err != nil || escapesRoot(relTarget) {
		return "", errOutside
	}
	if isDeniedPath(relTarget) {
		return "", errDenied
	}

	return resolved, nil
}
