package server

import (
	"net"
	"path/filepath"
	"testing"

	"github.com/jere-mie/mdview/internal/renderer"
)

func TestResolvePath(t *testing.T) {
	root := filepath.Clean(`C:\docs`)

	resolved, err := resolvePath(root, `/notes/readme.md`)
	if err != nil {
		t.Fatalf("resolvePath() error = %v", err)
	}

	want := filepath.Join(root, "notes", "readme.md")
	if resolved != want {
		t.Fatalf("resolvePath() = %q, want %q", resolved, want)
	}
}

func TestResolvePathRejectsTraversal(t *testing.T) {
	root := filepath.Clean(`C:\docs`)

	if _, err := resolvePath(root, `/../secret.txt`); err == nil {
		t.Fatalf("expected traversal path to fail")
	}
}

// Un port pris fait échouer le démarrage, sans repli sur un autre (S9).
func TestNewFailsOnBusyPort(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	port := busy.Addr().(*net.TCPAddr).Port

	s, err := New(Config{Paths: []string{t.TempDir()}, Port: port, Renderer: renderer.New()})
	if err == nil {
		_ = s.listener.Close()
		t.Fatalf("New sur le port pris %d : démarré sur %s, want échec", port, s.ListenAddr())
	}
}

// Le démon démarre sans répertoire fixe, sur 127.0.0.1 seulement.
func TestNewWithoutDirectories(t *testing.T) {
	s, err := New(Config{Renderer: renderer.New()})
	if err != nil {
		t.Fatalf("New sans répertoire : %v", err)
	}
	defer s.listener.Close()
	if host, _, _ := net.SplitHostPort(s.ListenAddr()); host != "127.0.0.1" || len(s.workspaces.all()) != 0 || s.port == 0 {
		t.Errorf("écoute = %s, %d workspaces, port %d", s.ListenAddr(), len(s.workspaces.all()), s.port)
	}
}
