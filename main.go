package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jere-mie/mdview/internal/client"
	"github.com/jere-mie/mdview/internal/procfs"
	"github.com/jere-mie/mdview/internal/renderer"
	"github.com/jere-mie/mdview/internal/server"
)

//go:embed version.txt
var version string

const (
	// defaultServerPort est le port du démon, celui que la CLI et les hooks
	// joignent sans autre indication (D9).
	defaultServerPort = 8642
	serverPortEnvVar  = "MDVIEW_PORT"
	// hookTimeout borne l'attente d'un hook : un démon lent ou absent ne
	// retient jamais une session.
	hookTimeout   = time.Second
	clientTimeout = 5 * time.Second
)

const usage = `Usage:
  mdview serve [-p port] [dir...]   lance le démon ; chaque dir est un workspace fixe
  mdview [-p port] [chemin]         ouvre chemin (défaut .) dans le démon, affiche l'URL
  mdview status [-p port]           port, version et workspaces du démon
  mdview forget [-p port] <ws|dir>  retire un workspace de session ou ajouté
  mdview hook start|end             hook SessionStart/SessionEnd : JSON sur stdin, sort en 0
  mdview -v                         version

Le port vient de -p, sinon de %s, sinon %d. Le démon n'écoute que sur 127.0.0.1.
`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "mdview: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	command := ""
	if len(args) > 0 {
		switch args[0] {
		case "serve", "status", "forget", "hook":
			command, args = args[0], args[1:]
		}
	}
	if command == "hook" {
		// Un hook ne lit ni drapeau ni erreur : il sort toujours en 0.
		runHook(args, stdin)
		return nil
	}

	flags := flag.NewFlagSet("mdview", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	var port int
	var showVersion bool
	flags.IntVar(&port, "p", defaultServerPort, "port du démon")
	flags.IntVar(&port, "port", defaultServerPort, "port du démon")
	flags.BoolVar(&showVersion, "v", false, "affiche la version")
	flags.BoolVar(&showVersion, "version", false, "affiche la version")
	flags.Usage = func() { fmt.Fprintf(flags.Output(), usage, serverPortEnvVar, defaultServerPort) }
	if err := flags.Parse(args); err != nil {
		return err
	}
	buildVersion := strings.TrimSpace(version)
	if showVersion {
		fmt.Fprintln(stdout, buildVersion)
		return nil
	}
	portFlagProvided := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "p" || f.Name == "port" {
			portFlagProvided = true
		}
	})
	port, err := resolveServerPort(portFlagProvided, port)
	if err != nil {
		return err
	}

	switch command {
	case "serve":
		return serve(flags.Args(), port, buildVersion, stdout)
	case "status":
		return status(port, stdout)
	case "forget":
		if flags.NArg() != 1 {
			return errors.New("forget prend un workspace ou un répertoire")
		}
		return forget(flags.Arg(0), port, stdout)
	default:
		if flags.NArg() > 1 {
			return errors.New("un seul chemin à la fois")
		}
		target := "."
		if flags.NArg() == 1 {
			target = flags.Arg(0)
		}
		return open(target, port, stdout)
	}
}

// noDaemon est le message d'une commande qui ne trouve pas le démon.
func noDaemon(port int) error {
	return fmt.Errorf("aucun démon mdview sur 127.0.0.1:%d", port)
}

func serve(dirs []string, port int, buildVersion string, stdout io.Writer) error {
	paths := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return fmt.Errorf("resolve path: %w", err)
		}
		paths = append(paths, abs)
	}
	app, err := server.New(server.Config{Paths: paths, Port: port, Version: buildVersion, Renderer: renderer.New()})
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Fprintf(stdout, "mdview %s listening on http://%s\n", buildVersion, app.ListenAddr())
	return app.Run(ctx)
}

// shellURL est l'adresse du shell ouvert sur une URL de workspace.
func shellURL(port int, url string) string {
	return fmt.Sprintf("http://localhost:%d/#%s", port, url)
}

func open(target string, port int, stdout io.Writer) error {
	abs, err := filepath.Abs(target)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}
	if _, err := os.Stat(abs); err != nil {
		return err
	}
	reply, err := client.New(port, clientTimeout).Add(abs)
	switch {
	case errors.Is(err, client.ErrNoDaemon):
		return noDaemon(port)
	case errors.Is(err, client.ErrNotFound):
		return fmt.Errorf("%s : refusé ou introuvable", target)
	case err != nil:
		return err
	}
	fmt.Fprintln(stdout, shellURL(port, reply.URL))
	return nil
}

func status(port int, stdout io.Writer) error {
	st, err := client.New(port, clientTimeout).Status()
	if err != nil {
		return noDaemon(port)
	}
	fmt.Fprintf(stdout, "mdview %s sur 127.0.0.1:%d\n", st.Version, st.Port)
	for _, ws := range st.Workspaces {
		state := "actif"
		if !ws.Active {
			state = "inactif"
		}
		fmt.Fprintf(stdout, "  %-32s %-8s %-8s %d session(s)  %s\n", ws.ID, ws.Kind, state, len(ws.Sessions), ws.Root)
	}
	return nil
}

// forget retire un workspace, nommé par son identifiant ou par sa racine.
func forget(target string, port int, stdout io.Writer) error {
	c := client.New(port, clientTimeout)
	st, err := c.Status()
	if err != nil {
		return noDaemon(port)
	}
	id := target
	if abs, err := filepath.Abs(target); err == nil {
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			abs = real
		}
		for _, ws := range st.Workspaces {
			root := ws.Root
			if real, err := filepath.EvalSymlinks(root); err == nil {
				root = real
			}
			if root == abs {
				id = ws.ID
			}
		}
	}
	switch err := c.Forget(id); {
	case errors.Is(err, client.ErrNotFound):
		return fmt.Errorf("aucun workspace %s", target)
	case err != nil:
		return err
	}
	fmt.Fprintf(stdout, "%s oublié\n", id)
	return nil
}

// hookInput est ce que Claude Code passe à un hook de session sur stdin.
type hookInput struct {
	SessionID string `json:"session_id"`
	CWD       string `json:"cwd"`
}

// runHook annonce le début ou la fin d'une session au démon du port de
// MDVIEW_PORT (ou du défaut). Tout échec est tu : un démon absent ne gêne
// jamais une session.
func runHook(args []string, stdin io.Reader) {
	if len(args) != 1 || (args[0] != "start" && args[0] != "end") {
		return
	}
	var in hookInput
	if json.NewDecoder(io.LimitReader(stdin, 1<<20)).Decode(&in) != nil || in.SessionID == "" {
		return
	}
	port, err := resolveServerPort(false, defaultServerPort)
	if err != nil {
		return
	}
	c := client.New(port, hookTimeout)
	if args[0] == "end" {
		_ = c.SessionEnd(in.SessionID)
		return
	}
	pid, start, err := client.SessionProcess(procfs.Root, os.Getppid())
	if err != nil || in.CWD == "" {
		return
	}
	_, _ = c.SessionStart(in.SessionID, in.CWD, pid, start)
}

func resolveServerPort(flagProvided bool, port int) (int, error) {
	if flagProvided {
		return validateServerPort(port)
	}

	rawValue := strings.TrimSpace(os.Getenv(serverPortEnvVar))
	if rawValue == "" {
		return validateServerPort(port)
	}

	envPort, err := strconv.Atoi(rawValue)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer between 1 and 65535", serverPortEnvVar)
	}

	return validateServerPort(envPort)
}

func validateServerPort(port int) (int, error) {
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("server port must be between 1 and 65535")
	}
	return port, nil
}
