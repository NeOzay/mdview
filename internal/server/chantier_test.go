package server

import (
	"fmt"
	"net/http"
	"path/filepath"
	"testing"
)

func suivi(slug, statut, extra string) string {
	return fmt.Sprintf("+++\ngabarit = \"suivi\"\nslug = %q\ntitre = \"Titre %s\"\nstatut = %q\n%s+++\n\n## Étapes\n", slug, slug, statut, extra)
}

func TestChantiersListsOpenSuivis(t *testing.T) {
	root := t.TempDir()
	impl := filepath.Join(root, ".claude", "implementation")
	writeFile(t, filepath.Join(impl, "actif.md"), suivi("actif", "en-cours",
		"plan = \".claude/plans/actif.md\"\nbrief = \".claude/implementation/actif.brief.md\"\naudit = \".claude/implementation/actif.audit\"\n"))
	writeFile(t, filepath.Join(impl, "actif.brief.md"), suivi("pas-un-suivi", "en-cours", ""))
	writeFile(t, filepath.Join(impl, "actif.plan.md"), suivi("pas-un-suivi", "en-cours", ""))
	writeFile(t, filepath.Join(impl, "vieux.audit.md"), suivi("pas-un-suivi", "en-cours", ""))
	writeFile(t, filepath.Join(root, ".claude", "plans", "actif.md"), "# Plan")
	writeFile(t, filepath.Join(impl, "actif.audit", "2026-11-01-intermediaire.toml"), "a = 1")
	writeFile(t, filepath.Join(impl, "actif.audit", "2026-11-20-cloture.toml"), "a = 2")
	writeFile(t, filepath.Join(impl, "bloque.md"), suivi("bloque", "bloqué", "plan = \"<À REMPLIR chemin>\"\nbrief = \"../dehors.md\"\n"))
	writeFile(t, filepath.Join(impl, "fini.md"), suivi("fini", "terminé", ""))
	writeFile(t, filepath.Join(impl, "sans-front.md"), "# Pas de front matter\n")
	writeFile(t, filepath.Join(impl, "done", "archive.md"), suivi("archive", "en-cours", ""))

	// Un niveau de sous-répertoire est lu, deux ne le sont pas.
	writeFile(t, filepath.Join(root, "projet", ".claude", "implementation", "voisin.md"), suivi("voisin", "en-cours", "plan = \"absent.md\"\n"))
	writeFile(t, filepath.Join(root, "a", "b", ".claude", "implementation", "profond.md"), suivi("profond", "en-cours", ""))
	writeFile(t, filepath.Join(root, "node_modules", ".claude", "implementation", "ignore.md"), suivi("ignore", "en-cours", ""))

	h := newTestServer(t, root, "").handler()
	rec := fetch(t, h, http.MethodGet, "/api/chantiers")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d", rec.Code)
	}
	got := decode[[]chantier](t, rec.Body.String())
	want := []chantier{
		{
			Slug: "actif", Titre: "Titre actif", Statut: "en-cours",
			Suivi: "/.claude/implementation/actif.md",
			Brief: "/.claude/implementation/actif.brief.md",
			Plan:  "/.claude/plans/actif.md",
			Audit: "/.claude/implementation/actif.audit/2026-11-20-cloture.toml",
		},
		{Slug: "bloque", Titre: "Titre bloque", Statut: "bloqué", Suivi: "/.claude/implementation/bloque.md"},
		{Slug: "voisin", Titre: "Titre voisin", Statut: "en-cours", Projet: "projet", Suivi: "/projet/.claude/implementation/voisin.md"},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("chantiers =\n%v\nwant\n%v", got, want)
	}
}

func TestChantiersHiddenInFileModeAndReadOnly(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.md"), "x")
	s := newTestServer(t, root, "")
	if code := fetch(t, s.handler(), http.MethodPost, "/api/chantiers").Code; code != http.StatusMethodNotAllowed {
		t.Errorf("POST: code = %d, want 405", code)
	}
	if got := fetch(t, s.handler(), http.MethodGet, "/api/chantiers").Body.String(); got != "[]\n" {
		t.Errorf("empty root: body = %q, want []", got)
	}
	s.fileMode = true
	s.targetFile = filepath.Join(root, "a.md")
	if code := fetch(t, s.handler(), http.MethodGet, "/api/chantiers").Code; code != http.StatusNotFound {
		t.Errorf("file mode: code = %d, want 404", code)
	}
}
