package watcher

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
)

// ignoredDirs ne sont pas surveillés : ils sont gros, et rien n'y est lu.
var ignoredDirs = map[string]bool{".git": true, ".venv": true, "node_modules": true}

// IsIgnoredDir dit si un répertoire de ce nom est écarté de la surveillance.
func IsIgnoredDir(name string) bool {
	return ignoredDirs[name]
}

// Event est un changement sur le disque.
type Event struct {
	Path string // chemin absolu de l'entrée touchée
	// Tree est vrai quand l'arborescence a pu changer : création,
	// suppression ou renommage.
	Tree bool
}

type Watcher struct {
	targetPath string
	fileMode   bool
	watcher    *fsnotify.Watcher
	onChange   func(Event)
	closeOnce  sync.Once
	closeErr   error
}

func New(targetPath string, onChange func(Event)) (*Watcher, error) {
	info, err := os.Stat(targetPath)
	if err != nil {
		return nil, fmt.Errorf("stat target: %w", err)
	}

	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("create fsnotify watcher: %w", err)
	}

	w := &Watcher{
		targetPath: filepath.Clean(targetPath),
		fileMode:   !info.IsDir(),
		watcher:    fsWatcher,
		onChange:   onChange,
	}

	if w.fileMode {
		if err := w.watcher.Add(filepath.Dir(w.targetPath)); err != nil {
			_ = w.watcher.Close()
			return nil, fmt.Errorf("watch parent directory: %w", err)
		}
	} else {
		if err := w.addRecursive(w.targetPath); err != nil {
			_ = w.watcher.Close()
			return nil, err
		}
	}

	go w.loop()
	return w, nil
}

// Close arrête la surveillance ; un second appel ne fait rien et rend
// l'erreur du premier.
func (w *Watcher) Close() error {
	w.closeOnce.Do(func() { w.closeErr = w.watcher.Close() })
	return w.closeErr
}

func (w *Watcher) loop() {
	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			w.handleEvent(event)
		case _, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
		}
	}
}

func (w *Watcher) handleEvent(event fsnotify.Event) {
	if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename|fsnotify.Remove) == 0 {
		return
	}

	eventPath := filepath.Clean(event.Name)
	tree := event.Op&(fsnotify.Create|fsnotify.Rename|fsnotify.Remove) != 0
	if w.fileMode {
		if eventPath == w.targetPath && w.onChange != nil {
			w.onChange(Event{Path: eventPath, Tree: tree})
		}
		return
	}

	if w.inIgnoredDir(eventPath) {
		return
	}

	if event.Op&fsnotify.Create != 0 {
		if info, err := os.Stat(eventPath); err == nil && info.IsDir() {
			_ = w.addRecursive(eventPath)
		}
	}

	if w.onChange != nil {
		w.onChange(Event{Path: eventPath, Tree: tree})
	}
}

// inIgnoredDir dit si le chemin est, ou passe par, un répertoire écarté.
func (w *Watcher) inIgnoredDir(path string) bool {
	rel, err := filepath.Rel(w.targetPath, path)
	if err != nil {
		return false
	}
	for _, segment := range strings.Split(filepath.ToSlash(rel), "/") {
		if ignoredDirs[segment] {
			return true
		}
	}
	return false
}

func (w *Watcher) addRecursive(root string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if path != root && ignoredDirs[d.Name()] {
			return filepath.SkipDir
		}
		if err := w.watcher.Add(path); err != nil {
			return fmt.Errorf("watch directory %s: %w", path, err)
		}
		return nil
	})
}
