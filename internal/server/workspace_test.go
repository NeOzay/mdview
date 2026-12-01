package server

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var idPattern = regexp.MustCompile(`^[a-z0-9._-]+-[0-9a-f]{6}$`)

func mustWorkspace(t *testing.T, root string) *workspace {
	t.Helper()
	ws, err := newWorkspace(root)
	if err != nil {
		t.Fatalf("newWorkspace(%s) = %v", root, err)
	}
	return ws
}

func TestWorkspaceIDStable(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Mon Projet")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	first := mustWorkspace(t, root)
	if !idPattern.MatchString(first.id) {
		t.Errorf("id = %q, want <nom>-<6 hex>", first.id)
	}
	if again := mustWorkspace(t, root); again.id != first.id {
		t.Errorf("id au second démarrage = %q, want %q", again.id, first.id)
	}

	// Un lien vers la racine désigne la même racine réelle, donc le même id.
	link := filepath.Join(t.TempDir(), "lien")
	mustSymlink(t, root, link)
	if linked := mustWorkspace(t, link); linked.id != first.id {
		t.Errorf("id par un lien = %q, want %q", linked.id, first.id)
	}
}

func TestWorkspaceIDDistinctRoots(t *testing.T) {
	parent := t.TempDir()
	a := filepath.Join(parent, "a", "projet")
	b := filepath.Join(parent, "b", "projet")
	for _, dir := range []string{a, b} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	idA, idB := mustWorkspace(t, a).id, mustWorkspace(t, b).id
	if idA == idB {
		t.Errorf("deux racines de même nom : même id %q", idA)
	}
}

func TestIDName(t *testing.T) {
	cases := map[string]string{
		"mdview":            "mdview",
		"Mon Projet":        "mon-projet",
		"démon_multi.v2":    "d-mon_multi.v2",
		"--a  b--":          "a-b",
		".claude":           "claude",
		"éé":                "ws",
		"demon-multi-ws":    "demon-multi-ws",
		"UPPER.case_Name-1": "upper.case_name-1",
	}
	for in, want := range cases {
		if got := idName(in); got != want {
			t.Errorf("idName(%q) = %q, want %q", in, got, want)
		}
	}
}
