package client

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeDaemon sert handler sur 127.0.0.1 et rend un client de son port.
func fakeDaemon(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(ts.URL, "http://"))
	n, _ := strconv.Atoi(port)
	return New(n, time.Second)
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	return port
}

func TestStatusNeedsMdview(t *testing.T) {
	if _, err := New(freePort(t), time.Second).Status(); !errors.Is(err, ErrNoDaemon) {
		t.Errorf("rien n'écoute : err = %v, want ErrNoDaemon", err)
	}
	other := fakeDaemon(t, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"autre": 1}`)) })
	if _, err := other.Status(); !errors.Is(err, ErrNoDaemon) {
		t.Errorf("un autre serveur : err = %v, want ErrNoDaemon", err)
	}
	ok := fakeDaemon(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"1.0","port":8642,"workspaces":[{"id":"a-123456","kind":"fixe","active":true}]}`))
	})
	if status, err := ok.Status(); err != nil || status.Port != 8642 || len(status.Workspaces) != 1 {
		t.Errorf("mdview : %+v, %v", status, err)
	}
}

func TestPostCarriesHeaderAndAction(t *testing.T) {
	var got map[string]any
	var header string
	c := fakeDaemon(t, func(w http.ResponseWriter, r *http.Request) {
		header = r.Header.Get("X-Mdview")
		_ = json.NewDecoder(r.Body).Decode(&got)
		if got["action"] == "forget" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"ws":"a-123456","url":"/a-123456/x.md"}`))
	})
	reply, err := c.Add("/tmp/x.md")
	if err != nil || reply.URL != "/a-123456/x.md" || header != "1" || got["action"] != "add" || got["path"] != "/tmp/x.md" {
		t.Errorf("Add : %+v, %v, en-tête %q, corps %v", reply, err, header, got)
	}
	if _, err := c.SessionStart("s1", "/tmp", 42, "99"); err != nil || got["pid"] != float64(42) || got["starttime"] != "99" {
		t.Errorf("SessionStart : %v, corps %v", err, got)
	}
	if err := c.Forget("inconnu"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Forget inconnu : err = %v, want ErrNotFound", err)
	}
}

// fakeProc écrit un faux /proc/<pid>/stat.
func fakeProc(t *testing.T, root string, pid int, comm string, ppid int, start string) {
	t.Helper()
	fields := []string{"S", strconv.Itoa(ppid)}
	for len(fields) < 19 {
		fields = append(fields, "0")
	}
	fields = append(fields, start, "0")
	dir := filepath.Join(root, strconv.Itoa(pid))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	line := strconv.Itoa(pid) + " (" + comm + ") " + strings.Join(fields, " ") + "\n"
	if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSessionProcessSkipsShells(t *testing.T) {
	root := t.TempDir()
	// claude (ou sa version en arrière-plan) → zsh → sh → hook
	fakeProc(t, root, 100, "2.1.332", 1, "5000")
	fakeProc(t, root, 200, "zsh", 100, "6000")
	fakeProc(t, root, 300, "sh", 200, "7000")
	pid, start, err := SessionProcess(root, 300)
	if err != nil || pid != 100 || start != "5000" {
		t.Fatalf("SessionProcess = %d, %q, %v ; want 100, 5000", pid, start, err)
	}
	if pid, _, _ := SessionProcess(root, 100); pid != 100 {
		t.Errorf("depuis la session elle-même : %d", pid)
	}
	if _, _, err := SessionProcess(root, 999); err == nil {
		t.Error("pid absent : pas d'erreur")
	}
}
