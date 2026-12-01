package server

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/jere-mie/mdview/internal/watcher"
)

// workspace est une racine servie : tout chemin d'URL d'un workspace se
// résout sous sa racine, et sous elle seule.
type workspace struct {
	id       string // <nom>-<h>, stable d'un démarrage à l'autre (workspaceID)
	kind     string // kindFixed (workspaces.go)
	root     string // racine telle que donnée
	realRoot string // racine après résolution des liens, absolue
}

// newWorkspace prépare le workspace d'un répertoire racine.
func newWorkspace(root string) (*workspace, error) {
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("resolve root: %w", err)
	}
	if real, err = filepath.Abs(real); err != nil {
		return nil, fmt.Errorf("resolve root: %w", err)
	}
	return &workspace{id: workspaceID(real), root: root, realRoot: real}, nil
}

// workspaceID rend l'identifiant d'une racine réelle : le nom de son
// répertoire réduit à [a-z0-9._-], suivi des 6 premiers chiffres hexadécimaux
// du SHA-256 du chemin. Il ne dépend que du chemin : aucun état sur disque.
func workspaceID(realRoot string) string {
	sum := sha256.Sum256([]byte(realRoot))
	return idName(filepath.Base(realRoot)) + "-" + hex.EncodeToString(sum[:])[:6]
}

// idName réduit un nom de répertoire à [a-z0-9._-] : majuscules abaissées,
// tout autre caractère remplacé par un tiret, tirets répétés fondus en un,
// points et tirets retirés aux bords. Un nom qui ne garde rien devient « ws ».
func idName(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.', r == '_':
			b.WriteRune(r)
		default:
			if !strings.HasSuffix(b.String(), "-") {
				b.WriteByte('-')
			}
		}
	}
	reduced := strings.Trim(b.String(), ".-")
	if reduced == "" {
		return "ws"
	}
	return reduced
}

// url préfixe un chemin d'URL sous la racine par /<id> ; un chemin vide,
// qui ne mène nulle part, reste vide.
func (ws *workspace) url(p string) string {
	if p == "" {
		return ""
	}
	return "/" + ws.id + p
}

// resolve traduit un chemin d'URL en chemin de fichier sous la racine. Il
// refuse la remontée, les noms de la liste de refus — sur le chemin demandé
// comme sur la cible des liens — et les liens dont la cible sort de la racine.
// Tout handler qui lit le disque passe par lui.
func (ws *workspace) resolve(urlPath string) (string, error) {
	resolved, err := resolvePath(ws.root, urlPath)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(ws.root, resolved)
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
	if target, err = filepath.Abs(target); err != nil {
		return "", err
	}
	relTarget, err := filepath.Rel(ws.realRoot, target)
	if err != nil || escapesRoot(relTarget) {
		return "", errOutside
	}
	if isDeniedPath(relTarget) {
		return "", errDenied
	}

	return resolved, nil
}

// urlFor rend le chemin d'URL d'un fichier sous la racine, s'il passe resolve
// et existe ; vide sinon.
func (ws *workspace) urlFor(path string) string {
	rel, err := filepath.Rel(ws.root, path)
	if err != nil || escapesRoot(rel) {
		return ""
	}
	urlPath := "/"
	if rel != "." {
		urlPath += filepath.ToSlash(rel)
	}
	resolved, err := ws.resolve(urlPath)
	if err != nil {
		return ""
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return ""
	}
	if info.IsDir() && !strings.HasSuffix(urlPath, "/") {
		return urlPath + "/"
	}
	return urlPath
}

// projectDirs rend la racine et ses sous-répertoires directs : là où le
// panneau cherche un .claude/implementation/.
func (ws *workspace) projectDirs() []string {
	dirs := []string{ws.root}
	entries, err := os.ReadDir(ws.root)
	if err != nil {
		return dirs
	}
	for _, entry := range entries {
		name := entry.Name()
		if watcher.IsIgnoredDir(name) || isDeniedName(name) {
			continue
		}
		path := filepath.Join(ws.root, name)
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			dirs = append(dirs, path)
		}
	}
	return dirs
}

// listFiles rend la liste plate des fichiers de la racine, pour la
// recherche par nom. Elle ne lit que des noms, jamais un contenu.
func (ws *workspace) listFiles() (fileList, error) {
	list := fileList{Files: []string{}}
	errStop := errors.New("stop")
	err := filepath.WalkDir(ws.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == ws.root {
				return err
			}
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if p == ws.root {
			return nil
		}
		if isDeniedName(d.Name()) || (d.IsDir() && watcher.IsIgnoredDir(d.Name())) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(ws.root, p)
		if err != nil {
			return nil
		}
		urlPath := "/" + filepath.ToSlash(rel)
		if d.Type()&fs.ModeSymlink != 0 {
			resolved, err := ws.resolve(urlPath)
			if err != nil {
				return nil
			}
			if info, err := os.Stat(resolved); err != nil || info.IsDir() {
				return nil
			}
		}

		if len(list.Files) >= maxListedFiles {
			list.Truncated = true
			return errStop
		}
		list.Files = append(list.Files, urlPath)
		return nil
	})
	if err != nil && !errors.Is(err, errStop) {
		return fileList{}, err
	}
	return list, nil
}
