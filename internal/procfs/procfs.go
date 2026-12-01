// Package procfs lit, dans /proc/<pid>/stat, ce dont mdview a besoin : le nom
// du process, son parent et sa date de départ.
package procfs

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Root est la racine du système de fichiers /proc.
const Root = "/proc"

// Stat est une ligne de /proc/<pid>/stat, réduite à trois champs.
type Stat struct {
	Comm  string // champ 2, sans parenthèses
	PPID  int    // champ 4
	Start string // champ 22 : date de départ, en tops d'horloge depuis le boot
}

var errMalformed = errors.New("malformed stat line")

// Read lit <root>/<pid>/stat. Le nom (champ 2) peut porter des espaces et des
// parenthèses : les champs suivants se comptent après la dernière « ) ».
func Read(root string, pid int) (Stat, error) {
	data, err := os.ReadFile(filepath.Join(root, strconv.Itoa(pid), "stat"))
	if err != nil {
		return Stat{}, err
	}
	line := string(data)
	open, end := strings.IndexByte(line, '('), strings.LastIndexByte(line, ')')
	if open < 0 || end < open {
		return Stat{}, errMalformed
	}
	// Après « pid (nom) » viennent les champs 3 et suivants.
	fields := strings.Fields(line[end+1:])
	if len(fields) < 20 {
		return Stat{}, errMalformed
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil {
		return Stat{}, errMalformed
	}
	return Stat{Comm: line[open+1 : end], PPID: ppid, Start: fields[19]}, nil
}
