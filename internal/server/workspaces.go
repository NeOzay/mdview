package server

import (
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Sortes de workspace (D6). Un workspace fixe vient d'un argument de
// `serve` : il n'est jamais inactif et ne s'oublie pas. Un workspace de
// session naît d'un hook SessionStart et reste actif tant qu'une de ses
// sessions vit. Un workspace ajouté vient de `mdview <chemin>` et reste actif
// jusqu'à « oublier » ou au redémarrage du démon.
const (
	kindFixed   = "fixe"
	kindSession = "session"
	kindAdded   = "ajouté"
)

var (
	errUnknownWorkspace = errors.New("unknown workspace")
	errFixedWorkspace   = errors.New("a fixed workspace cannot be forgotten")
)

// registry tient les workspaces servis, dans leur ordre d'arrivée, et les
// sessions de chacun. onChange est appelé, verrou relâché, après tout
// changement visible : ajout, retrait, session arrivée ou partie.
type registry struct {
	mu       sync.RWMutex
	list     []*workspace
	byID     map[string]*workspace
	sessions map[string]map[string]session // ws → session_id → session
	onChange func()
}

func newRegistry() *registry {
	return &registry{byID: make(map[string]*workspace), sessions: make(map[string]map[string]session)}
}

func (r *registry) changed() {
	if r.onChange != nil {
		r.onChange()
	}
}

// register enregistre un workspace de racine root et de sorte kind ; une
// racine déjà enregistrée, sous ce nom ou par un lien, rend le workspace
// existant, sorte inchangée. added dit si le workspace est nouveau.
func (r *registry) register(root string, kind string) (ws *workspace, added bool, err error) {
	if err := checkServedTarget(root); err != nil {
		return nil, false, err
	}
	fresh, err := newWorkspace(root)
	if err != nil {
		return nil, false, err
	}
	fresh.kind = kind

	r.mu.Lock()
	defer r.mu.Unlock()
	if known, ok := r.byID[fresh.id]; ok {
		return known, false, nil
	}
	r.list = append(r.list, fresh)
	r.byID[fresh.id] = fresh
	return fresh, true, nil
}

// addFixed enregistre un répertoire passé à `serve`.
func (r *registry) addFixed(root string) (*workspace, error) {
	ws, _, err := r.register(root, kindFixed)
	return ws, err
}

// sessionStart rattache une session à la racine git de son cwd, workspace
// créé au besoin. Un cwd sous aucune racine git est ignoré : nil, sans
// erreur.
func (r *registry) sessionStart(s session, cwd string) (*workspace, error) {
	root := gitRoot(cwd)
	if root == "" {
		return nil, nil
	}
	ws, _, err := r.register(root, kindSession)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	if r.sessions[ws.id] == nil {
		r.sessions[ws.id] = make(map[string]session)
	}
	r.sessions[ws.id][s.ID] = s
	r.mu.Unlock()
	r.changed()
	return ws, nil
}

// sessionEnd retire une session, où qu'elle soit ; son workspace reste,
// inactif s'il n'a plus de session.
func (r *registry) sessionEnd(id string) {
	r.mu.Lock()
	found := false
	for _, byID := range r.sessions {
		if _, ok := byID[id]; ok {
			delete(byID, id)
			found = true
		}
	}
	r.mu.Unlock()
	if found {
		r.changed()
	}
}

// add enregistre un chemin passé à `mdview <chemin>` et rend le workspace
// qui le sert, avec l'URL du chemin. Un chemin sous la racine d'un workspace
// connu n'ajoute rien ; sinon le répertoire, ou celui d'un fichier, devient
// un workspace ajouté.
func (r *registry) add(path string) (*workspace, string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, "", err
	}
	if err := checkServedTarget(abs); err != nil {
		return nil, "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}
	ws, rel := r.forAbsolute(abs)
	if ws == nil {
		root := abs
		if !info.IsDir() {
			root = filepath.Dir(abs)
		}
		var added bool
		if ws, added, err = r.register(root, kindAdded); err != nil {
			return nil, "", err
		}
		if added {
			r.changed()
		}
		rel, _ = filepath.Rel(ws.realRoot, abs)
	}
	urlPath := ws.urlFor(filepath.Join(ws.root, rel))
	if urlPath == "" {
		return nil, "", fs.ErrNotExist
	}
	return ws, ws.url(urlPath), nil
}

// forget retire un workspace de session ou ajouté ; un workspace fixe reste.
func (r *registry) forget(id string) error {
	r.mu.Lock()
	ws := r.byID[id]
	switch {
	case ws == nil:
		r.mu.Unlock()
		return errUnknownWorkspace
	case ws.kind == kindFixed:
		r.mu.Unlock()
		return errFixedWorkspace
	}
	delete(r.byID, id)
	delete(r.sessions, id)
	for i, known := range r.list {
		if known == ws {
			r.list = append(r.list[:i], r.list[i+1:]...)
			break
		}
	}
	r.mu.Unlock()
	r.changed()
	return nil
}

// active dit si un workspace est actif : fixe, ajouté, ou de session avec au
// moins une session vivante.
func (r *registry) active(ws *workspace) bool {
	if ws.kind != kindSession {
		return true
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.sessions[ws.id]) > 0
}

// sessionsOf rend les sessions d'un workspace, par identifiant.
func (r *registry) sessionsOf(id string) []session {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]session, 0, len(r.sessions[id]))
	for _, s := range r.sessions[id] {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// reap retire les sessions dont le process est mort (alive faux).
func (r *registry) reap(alive func(session) bool) {
	r.mu.Lock()
	found := false
	for _, byID := range r.sessions {
		for id, s := range byID {
			if !alive(s) {
				delete(byID, id)
				found = true
			}
		}
	}
	r.mu.Unlock()
	if found {
		r.changed()
	}
}

// get rend le workspace d'un identifiant, nil s'il n'y en a pas.
func (r *registry) get(id string) *workspace {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.byID[id]
}

// all rend les workspaces dans leur ordre d'arrivée.
func (r *registry) all() []*workspace {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]*workspace(nil), r.list...)
}

// forAbsolute rend le workspace dont la racine, donnée ou réelle, est le plus
// long préfixe d'un chemin absolu nettoyé, et le chemin relatif sous elle ;
// nil si aucune racine ne le contient.
func (r *registry) forAbsolute(abs string) (*workspace, string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var best *workspace
	bestRel, bestLen := "", -1
	for _, ws := range r.list {
		for _, base := range []string{ws.root, ws.realRoot} {
			rel, err := filepath.Rel(base, abs)
			if err != nil || escapesRoot(rel) || len(base) <= bestLen {
				continue
			}
			best, bestRel, bestLen = ws, rel, len(base)
		}
	}
	return best, bestRel
}

// gitBranch rend la branche de HEAD du dépôt de racine root, worktree
// compris (.git fichier « gitdir: … »), sans lancer git : le nom de branche,
// le sha court d'un HEAD détaché, vide hors git ou sur HEAD illisible.
func gitBranch(root string) string {
	gitDir := filepath.Join(root, ".git")
	info, err := os.Stat(gitDir)
	if err != nil {
		return ""
	}
	if !info.IsDir() {
		data, err := os.ReadFile(gitDir)
		if err != nil {
			return ""
		}
		target, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir:")
		if !ok {
			return ""
		}
		gitDir = strings.TrimSpace(target)
		if !filepath.IsAbs(gitDir) {
			gitDir = filepath.Join(root, gitDir)
		}
	}
	data, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return ""
	}
	head := strings.TrimSpace(string(data))
	if ref, ok := strings.CutPrefix(head, "ref:"); ok {
		ref = strings.TrimSpace(ref)
		if branch, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
			return branch
		}
		return strings.TrimPrefix(ref, "refs/")
	}
	if len(head) >= 7 {
		return head[:7]
	}
	return ""
}

// splitWsPath sépare d'un chemin d'URL son premier segment, l'identifiant de
// workspace, et le reste, chemin sous la racine : /<ws>/a/b.md → <ws>,
// /a/b.md ; /<ws> → <ws>, /.
func splitWsPath(urlPath string) (id string, rest string) {
	trimmed := strings.TrimPrefix(urlPath, "/")
	id, after, _ := strings.Cut(trimmed, "/")
	return id, "/" + after
}

// fromReferer rend le workspace de la page qui a fait la requête, nil si
// elle ne vient pas d'une page d'un workspace de ce serveur.
func (r *registry) fromReferer(req *http.Request) *workspace {
	ref, err := url.Parse(req.Referer())
	if err != nil || ref.Host != req.Host {
		return nil
	}
	id, _ := splitWsPath(ref.Path)
	if id == "" {
		return nil
	}
	return r.get(id)
}
