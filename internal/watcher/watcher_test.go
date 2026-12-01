package watcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// collect lance un watcher sur root et rend le canal de ses événements.
func collect(t *testing.T, root string) <-chan Event {
	t.Helper()
	events := make(chan Event, 64)
	w, err := New(root, func(e Event) { events <- e })
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return events
}

// waitFor attend un événement sur path qui satisfait match.
func waitFor(t *testing.T, events <-chan Event, path string, match func(Event) bool) {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case e := <-events:
			if e.Path == path && match(e) {
				return
			}
		case <-deadline:
			t.Fatalf("no matching event for %s", path)
		}
	}
}

func drain(events <-chan Event, d time.Duration) []Event {
	var got []Event
	timeout := time.After(d)
	for {
		select {
		case e := <-events:
			got = append(got, e)
		case <-timeout:
			return got
		}
	}
}

func TestWatcherReportsWriteAndTreeChanges(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "a.md")
	if err := os.WriteFile(file, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	events := collect(t, root)

	if err := os.WriteFile(file, []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, events, file, func(e Event) bool { return !e.Tree })

	created := filepath.Join(root, "b.md")
	if err := os.WriteFile(created, []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, events, created, func(e Event) bool { return e.Tree })

	if err := os.Remove(created); err != nil {
		t.Fatal(err)
	}
	waitFor(t, events, created, func(e Event) bool { return e.Tree })
}

func TestWatcherFollowsNewDirectories(t *testing.T) {
	root := t.TempDir()
	events := collect(t, root)

	dir := filepath.Join(root, "neuf")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	waitFor(t, events, dir, func(e Event) bool { return e.Tree })

	file := filepath.Join(dir, "c.md")
	if err := os.WriteFile(file, []byte("c"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, events, file, func(e Event) bool { return true })
}

func TestWatcherIgnoresGitVenvNodeModules(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{".git", ".venv/lib", "node_modules/x"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	events := collect(t, root)

	for _, f := range []string{".git/HEAD", ".venv/lib/a.py", "node_modules/x/i.js"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "sub", "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sub", "node_modules", "j.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, e := range drain(events, 300*time.Millisecond) {
		rel, _ := filepath.Rel(root, e.Path)
		if inIgnored(rel) {
			t.Errorf("unexpected event in ignored directory: %s", rel)
		}
	}
}

func inIgnored(rel string) bool {
	for _, seg := range splitPath(rel) {
		if IsIgnoredDir(seg) {
			return true
		}
	}
	return false
}

func splitPath(rel string) []string {
	var out []string
	for rel != "." && rel != "" && rel != string(filepath.Separator) {
		out = append(out, filepath.Base(rel))
		rel = filepath.Dir(rel)
	}
	return out
}

func TestWatcherCloseTwice(t *testing.T) {
	w, err := New(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("premier Close = %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("second Close = %v", err)
	}
}
