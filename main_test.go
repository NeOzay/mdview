package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/jere-mie/mdview/internal/renderer"
	"github.com/jere-mie/mdview/internal/server"
)

func TestResolveServerPortUsesFlagValue(t *testing.T) {
	t.Setenv(serverPortEnvVar, "9090")

	got, err := resolveServerPort(true, 7070)
	if err != nil {
		t.Fatalf("resolveServerPort() error = %v", err)
	}

	if got != 7070 {
		t.Fatalf("resolveServerPort() = %d, want %d", got, 7070)
	}
}

func TestResolveServerPortUsesEnvWhenFlagMissing(t *testing.T) {
	t.Setenv(serverPortEnvVar, "9091")

	got, err := resolveServerPort(false, defaultServerPort)
	if err != nil {
		t.Fatalf("resolveServerPort() error = %v", err)
	}

	if got != 9091 {
		t.Fatalf("resolveServerPort() = %d, want %d", got, 9091)
	}
}

func TestDefaultServerPortIs8642(t *testing.T) {
	t.Setenv(serverPortEnvVar, "")
	got, err := resolveServerPort(false, defaultServerPort)
	if err != nil || got != 8642 {
		t.Fatalf("port par défaut = %d, %v ; want 8642", got, err)
	}
}

// startDaemon lance un démon sur un port libre, servant dirs, et rend son
// port.
func startDaemon(t *testing.T, dirs ...string) int {
	t.Helper()
	app, err := server.New(server.Config{Paths: dirs, Version: "test", Renderer: renderer.New()})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	_, port, _ := net.SplitHostPort(app.ListenAddr())
	n, _ := strconv.Atoi(port)
	return n
}

func TestCLIWithoutDaemon(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	_ = l.Close()

	for _, args := range [][]string{{"-p", port, t.TempDir()}, {"status", "-p", port}, {"forget", "-p", port, "x"}} {
		err := run(args, strings.NewReader(""), io.Discard)
		if err == nil || !strings.Contains(err.Error(), "aucun démon mdview sur 127.0.0.1:"+port) {
			t.Errorf("%v : err = %v, want « aucun démon »", args, err)
		}
	}
	// Le hook, lui, ne gêne jamais : pas d'erreur, démon absent ou non.
	t.Setenv(serverPortEnvVar, port)
	if err := run([]string{"hook", "start"}, strings.NewReader(`{"session_id":"s","cwd":"/"}`), io.Discard); err != nil {
		t.Errorf("hook sans démon : err = %v", err)
	}
	if err := run([]string{"hook", "nimporte"}, strings.NewReader(`pas du json`), io.Discard); err != nil {
		t.Errorf("hook mal appelé : err = %v", err)
	}
}

func TestCLIWithDaemon(t *testing.T) {
	fixed := t.TempDir()
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "b.md"), []byte("# b"), 0o644); err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(startDaemon(t, fixed))

	var out bytes.Buffer
	if err := run([]string{"-p", port, filepath.Join(other, "b.md")}, nil, &out); err != nil {
		t.Fatalf("mdview <fichier> : %v", err)
	}
	url := strings.TrimSpace(out.String())
	if !strings.HasPrefix(url, "http://localhost:"+port+"/#/") || !strings.HasSuffix(url, "/b.md") {
		t.Fatalf("URL = %q", url)
	}

	out.Reset()
	if err := run([]string{"status", "-p", port}, nil, &out); err != nil {
		t.Fatalf("status : %v", err)
	}
	if got := out.String(); !strings.Contains(got, "127.0.0.1:"+port) || !strings.Contains(got, "ajouté") || !strings.Contains(got, "fixe") {
		t.Errorf("status = %q", got)
	}

	out.Reset()
	if err := run([]string{"forget", "-p", port, other}, nil, &out); err != nil {
		t.Fatalf("forget <dir> : %v", err)
	}
	out.Reset()
	_ = run([]string{"status", "-p", port}, nil, &out)
	if strings.Contains(out.String(), "ajouté") {
		t.Errorf("workspace oublié encore listé : %q", out.String())
	}
	if err := run([]string{"forget", "-p", port, fixed}, nil, io.Discard); err == nil {
		t.Error("forget d'un fixe : pas d'erreur")
	}
}

func TestServeFailsOnBusyPort(t *testing.T) {
	port := strconv.Itoa(startDaemon(t))
	if err := run([]string{"serve", "-p", port}, nil, io.Discard); err == nil {
		t.Fatal("serve sur un port pris : démarré")
	}
}
