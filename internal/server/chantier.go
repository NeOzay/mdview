package server

import (
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jere-mie/mdview/internal/renderer"
	"github.com/jere-mie/mdview/internal/watcher"
)

// suiviAnnexes sont les suffixes des fichiers de Chantier qui ne sont pas des
// Suivis : le filtre d'impl-list, réécrit ici sans l'appeler.
var suiviAnnexes = []string{".brief.md", ".audit.md", ".plan.md"}

// openStatuses sont les statuts d'un Chantier en cours.
var openStatuses = map[string]bool{"en-cours": true, "bloqué": true}

// chantier est un Suivi en cours, tel que le panneau l'affiche. Un lien vide
// dit un champ absent ou un fichier introuvable.
type chantier struct {
	Slug   string `json:"slug"`
	Titre  string `json:"titre"`
	Statut string `json:"statut"`
	Projet string `json:"projet"` // répertoire qui porte .claude/, relatif à la racine ; vide pour la racine
	Suivi  string `json:"suivi"`
	Brief  string `json:"brief"`
	Plan   string `json:"plan"`
	Audit  string `json:"audit"`
}

func isSuivi(name string) bool {
	if !strings.HasSuffix(name, ".md") {
		return false
	}
	for _, suffix := range suiviAnnexes {
		if strings.HasSuffix(name, suffix) {
			return false
		}
	}
	return true
}

// projectDirs rend la racine et ses sous-répertoires directs : là où le
// panneau cherche un .claude/implementation/.
func (s *Server) projectDirs() []string {
	dirs := []string{s.rootPath}
	entries, err := os.ReadDir(s.rootPath)
	if err != nil {
		return dirs
	}
	for _, entry := range entries {
		name := entry.Name()
		if watcher.IsIgnoredDir(name) || isDeniedName(name) {
			continue
		}
		path := filepath.Join(s.rootPath, name)
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			dirs = append(dirs, path)
		}
	}
	return dirs
}

// urlFor rend le chemin d'URL d'un fichier sous la racine, s'il passe resolve
// et existe ; vide sinon.
func (s *Server) urlFor(path string) string {
	rel, err := filepath.Rel(s.rootPath, path)
	if err != nil || escapesRoot(rel) {
		return ""
	}
	urlPath := "/" + filepath.ToSlash(rel)
	resolved, err := s.resolve(urlPath)
	if err != nil {
		return ""
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return ""
	}
	if info.IsDir() {
		return urlPath + "/"
	}
	return urlPath
}

// fieldLink résout un champ du Suivi depuis le répertoire qui porte .claude/.
// Un champ absent, vide ou resté au Marqueur ne mène nulle part.
func (s *Server) fieldLink(projectDir string, data map[string]any, key string) string {
	value, ok := data[key].(string)
	if !ok || strings.TrimSpace(value) == "" || renderer.IsMarker(value) {
		return ""
	}
	return s.urlFor(filepath.Join(projectDir, filepath.FromSlash(value)))
}

// latestReport rend le dernier rapport d'un répertoire d'audit par ordre de
// nom ; un champ audit qui désigne un fichier le rend tel quel.
func (s *Server) latestReport(link string) string {
	if link == "" || !strings.HasSuffix(link, "/") {
		return link
	}
	dir, err := s.resolve(link)
	if err != nil {
		return ""
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for i := len(names) - 1; i >= 0; i-- {
		if report := s.urlFor(filepath.Join(dir, names[i])); report != "" {
			return report
		}
	}
	return ""
}

// listChantiers lit les Suivis de la racine et des répertoires du premier
// niveau, et retient ceux en cours ou bloqués.
func (s *Server) listChantiers() []chantier {
	found := []chantier{}
	for _, projectDir := range s.projectDirs() {
		implDir := filepath.Join(projectDir, ".claude", "implementation")
		entries, err := os.ReadDir(implDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !isSuivi(entry.Name()) {
				continue
			}
			suiviPath := filepath.Join(implDir, entry.Name())
			suiviURL := s.urlFor(suiviPath)
			if suiviURL == "" {
				continue
			}
			content, err := os.ReadFile(suiviPath)
			if err != nil {
				continue
			}
			fm, _, ok := renderer.SplitFrontMatter(content)
			if !ok || fm.Format != renderer.FormatTOML || fm.Err != nil {
				continue
			}
			statut, _ := fm.Data["statut"].(string)
			if !openStatuses[statut] {
				continue
			}

			slug, _ := fm.Data["slug"].(string)
			if slug == "" {
				slug = strings.TrimSuffix(entry.Name(), ".md")
			}
			titre, _ := fm.Data["titre"].(string)
			projet, _ := filepath.Rel(s.rootPath, projectDir)
			if projet == "." {
				projet = ""
			}
			found = append(found, chantier{
				Slug:   slug,
				Titre:  titre,
				Statut: statut,
				Projet: filepath.ToSlash(projet),
				Suivi:  suiviURL,
				Brief:  s.fieldLink(projectDir, fm.Data, "brief"),
				Plan:   s.fieldLink(projectDir, fm.Data, "plan"),
				Audit:  s.latestReport(s.fieldLink(projectDir, fm.Data, "audit")),
			})
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].Projet != found[j].Projet {
			return found[i].Projet < found[j].Projet
		}
		return found[i].Slug < found[j].Slug
	})
	return found
}

// handleChantiers rend les Chantiers en cours (D9).
func (s *Server) handleChantiers(w http.ResponseWriter, r *http.Request) {
	if s.fileMode {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, s.listChantiers())
}
