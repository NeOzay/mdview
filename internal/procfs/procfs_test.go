package procfs

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Fake écrit <root>/<pid>/stat pour un process de nom comm, de parent ppid
// et de départ start.
func Fake(t *testing.T, root string, pid int, comm string, ppid int, start string) {
	t.Helper()
	fields := []string{"S", strconv.Itoa(ppid)}
	for len(fields) < 19 {
		fields = append(fields, "0")
	}
	fields = append(fields, start, "0", "0")
	dir := filepath.Join(root, strconv.Itoa(pid))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	line := strconv.Itoa(pid) + " (" + comm + ") " + strings.Join(fields, " ") + "\n"
	if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRead(t *testing.T) {
	root := t.TempDir()
	Fake(t, root, 7, "claude (code) x", 3, "123456")
	got, err := Read(root, 7)
	if err != nil || got != (Stat{Comm: "claude (code) x", PPID: 3, Start: "123456"}) {
		t.Fatalf("Read = %+v, %v", got, err)
	}
	if _, err := Read(root, 8); err == nil {
		t.Error("pid absent : pas d'erreur")
	}
	if _, err := os.Stat("/proc/self/stat"); err == nil {
		self, err := Read(Root, os.Getpid())
		if err != nil || self.Start == "" || self.PPID != os.Getppid() {
			t.Errorf("/proc réel : %+v, %v", self, err)
		}
	}
}
