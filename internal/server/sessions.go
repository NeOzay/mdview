package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/jere-mie/mdview/internal/procfs"
)

// session est une session Claude Code, telle que son hook la décrit : son
// identifiant, le pid de son process et la date de départ de ce process
// (/proc/<pid>/stat, champ 22). Le couple pid et départ survit à la
// réutilisation d'un pid.
type session struct {
	ID    string
	PID   int
	Start string
}

// reapEvery est l'intervalle entre deux relevés des sessions mortes (D7).
const reapEvery = 10 * time.Second

// gitRoot rend le premier ancêtre de dir, dir compris, qui porte un .git,
// répertoire ou fichier (un worktree a le sien) ; vide s'il n'y en a pas.
// Il ne lance pas git.
func gitRoot(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for current := abs; ; {
		if _, err := os.Lstat(filepath.Join(current, ".git")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			return ""
		}
		current = parent
	}
}

// procStart lit la date de départ d'un process sous procRoot ; vide s'il
// n'existe pas ou si sa ligne est illisible.
func procStart(procRoot string, pid int) string {
	stat, err := procfs.Read(procRoot, pid)
	if err != nil {
		return ""
	}
	return stat.Start
}

// processAlive dit si le process d'une session vit encore : présent sous
// procRoot, avec la même date de départ.
func processAlive(procRoot string, s session) bool {
	start := procStart(procRoot, s.PID)
	return start != "" && start == s.Start
}

// sessionBonus lit name, status et tmux dans <sessionsDir>/<pid>.json, à
// l'affichage seulement (D8). Un fichier absent, illisible ou de forme
// inattendue rend des champs vides ; aucun autre fichier n'est lu.
func sessionBonus(sessionsDir string, pid int) (name, status, tmux string) {
	if sessionsDir == "" || pid <= 0 {
		return "", "", ""
	}
	data, err := os.ReadFile(filepath.Join(sessionsDir, strconv.Itoa(pid)+".json"))
	if err != nil {
		return "", "", ""
	}
	var fields map[string]any
	if json.Unmarshal(data, &fields) != nil {
		return "", "", ""
	}
	text := func(key string) string {
		value, _ := fields[key].(string)
		return value
	}
	return text("name"), text("status"), text("tmux")
}

// defaultSessionsDir est ~/.claude/sessions, vide sans répertoire personnel.
func defaultSessionsDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".claude", "sessions")
}

// reapLoop relève les sessions mortes toutes les reapEvery, jusqu'à stop.
func (s *Server) reapLoop(stop <-chan struct{}) {
	ticker := time.NewTicker(reapEvery)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			s.workspaces.reap(func(sess session) bool { return processAlive(s.procRoot, sess) })
		}
	}
}
