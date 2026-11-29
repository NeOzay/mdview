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

	"github.com/jere-mie/mdview/internal/watcher"
)

// maxListedFiles plafonne /api/files : au-delà, la liste est tronquée.
var maxListedFiles = 50000

// treeEntry est une entrée d'un répertoire, telle que l'arbre l'affiche.
type treeEntry struct {
	Name string `json:"name"`
	Path string `json:"path"` // chemin d'URL ; « / » final pour un répertoire
	Dir  bool   `json:"dir"`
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

// handleTree rend les entrées d'un répertoire, dossiers d'abord : l'arbre se
// charge au dépliage. Une entrée que resolve refuse n'y figure pas.
func (s *Server) handleTree(w http.ResponseWriter, r *http.Request) {
	if s.fileMode {
		http.NotFound(w, r)
		return
	}

	urlPath := r.URL.Query().Get("path")
	if urlPath == "" {
		urlPath = "/"
	}
	dirPath, err := s.resolve(urlPath)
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
		resolved, err := s.resolve(entryURL)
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
		listing = append(listing, treeEntry{Name: entry.Name(), Path: entryURL, Dir: isDir})
	}

	sort.Slice(listing, func(i, j int) bool {
		if listing[i].Dir != listing[j].Dir {
			return listing[i].Dir
		}
		return strings.ToLower(listing[i].Name) < strings.ToLower(listing[j].Name)
	})
	writeJSON(w, listing)
}

// handleFiles rend la liste plate des fichiers de la racine, pour la
// recherche par nom. Elle ne lit que des noms, jamais un contenu.
func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	if s.fileMode {
		http.NotFound(w, r)
		return
	}

	list := fileList{Files: []string{}}
	errStop := errors.New("stop")
	err := filepath.WalkDir(s.rootPath, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == s.rootPath {
				return err
			}
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if p == s.rootPath {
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

		rel, err := filepath.Rel(s.rootPath, p)
		if err != nil {
			return nil
		}
		urlPath := "/" + filepath.ToSlash(rel)
		if d.Type()&fs.ModeSymlink != 0 {
			resolved, err := s.resolve(urlPath)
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
		http.Error(w, "failed to list files", http.StatusInternalServerError)
		return
	}
	writeJSON(w, list)
}
