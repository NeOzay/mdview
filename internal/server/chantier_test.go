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

	s := newTestServer(t, root, "")
	h := s.handler()
	p := func(x string) string { return wsPath(s, x) }
	rec := fetch(t, h, http.MethodGet, "/api/chantiers?ws="+testWS(s).id)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d", rec.Code)
	}
	got := decode[[]chantier](t, rec.Body.String())
	want := []chantier{
		{
			Slug: "actif", Titre: "Titre actif", Statut: "en-cours",
			Suivi: p("/.claude/implementation/actif.md"),
			Brief: p("/.claude/implementation/actif.brief.md"),
			Plan:  p("/.claude/plans/actif.md"),
			Audit: p("/.claude/implementation/actif.audit/2026-11-20-cloture.toml"),
		},
		{Slug: "bloque", Titre: "Titre bloque", Statut: "bloqué", Suivi: p("/.claude/implementation/bloque.md")},
		{Slug: "voisin", Titre: "Titre voisin", Statut: "en-cours", Projet: "projet", Suivi: p("/projet/.claude/implementation/voisin.md")},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("chantiers =\n%v\nwant\n%v", got, want)
	}
}

func TestChantiersReadOnly(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.md"), "x")
	s := newTestServer(t, root, "")
	if code := fetch(t, s.handler(), http.MethodPost, "/api/chantiers").Code; code != http.StatusMethodNotAllowed {
		t.Errorf("POST: code = %d, want 405", code)
	}
	if got := fetch(t, s.handler(), http.MethodGet, "/api/chantiers?ws="+testWS(s).id).Body.String(); got != "[]\n" {
		t.Errorf("empty root: body = %q, want []", got)
	}
	for _, target := range []string{"/api/chantiers", "/api/chantiers?ws=inconnu-abcdef"} {
		if code := fetch(t, s.handler(), http.MethodGet, target).Code; code != http.StatusNotFound {
			t.Errorf("%s: code = %d, want 404", target, code)
		}
	}
}
