# mdview

`mdview` is a Go daemon that serves directories to the browser as a read-only, IDE-like reader: a
file tree, tabs, name search and live reload. It renders Markdown, TOML front matter and source
files, and lists the Chantiers in progress of an implementation-tracker pipeline. One permanent
daemon serves several workspaces side by side, one per git root of the running Claude Code
sessions, found through session hooks.

## Features

- GitHub-styled Markdown with syntax highlighting and Mermaid diagrams.
- TOML front matter (`+++ … +++`) shown as a key/value table in file order, Marqueurs
  (`<À REMPLIR…>`, `<OPTIONNEL…>`) as badges; YAML or unreadable TOML shown as highlighted code.
- Text files (`.toml`, `.py`, `.json`, `.go`, files without extension…) rendered as highlighted
  code with line numbers instead of being downloaded; `?raw` serves the raw bytes as
  `text/plain`.
- Single page shell: workspace selector, file tree (left or right, resizable, collapsible), VS
  Code-like tabs, `Ctrl+P` search by file name, Chantier panel.
- Workspaces: one per git root of a Claude Code session (a worktree gets its own), plus the
  directories given to `serve` or added with `mdview <path>`.
- Live reload per tab over WebSockets; the tree and the search list follow file creation and
  removal. A workspace is watched only while a browser looks at it.
- Narrow screens (below 768 px): the tree becomes a drawer.

## Usage

```sh
mdview serve [-p port] [dir...]   # the daemon; each dir is a fixed workspace
mdview [path]                     # add path (default .) to the daemon, print its URL
mdview status                     # port, version and workspaces of the daemon
mdview forget <ws|dir>            # remove a session or added workspace
mdview hook start|end             # SessionStart/SessionEnd hook: JSON on stdin, always exits 0
mdview -v
```

The port comes from `-p`, else `MDVIEW_PORT`, else `8642`, for the daemon and the client alike.
The daemon listens on `127.0.0.1` only and fails if the port is busy: the client and the hooks
look for it there. Without a daemon, `mdview <path>` prints a message and exits with `1`.

### Workspaces

A workspace is a served root, named by its directory and a short hash of its real path, the
same across restarts: `/#/<ws>/<path>`.

| Kind | Comes from | Inactive when | Forgettable |
| --- | --- | --- | --- |
| fixed | a `serve` argument | never | no |
| session | a `SessionStart` hook, at the git root of the session's directory | no session alive | yes |
| added | `mdview <path>`, when no workspace holds the path yet | never | yes |

Sessions of one repository share its workspace; a worktree gets its own. A session ends on its
`SessionEnd` hook, or when its process dies (`kill -9` included): the daemon checks every 10 s.
An inactive workspace is greyed at the end of the selector, where it can be forgotten. Added
and session workspaces do not survive a restart of the daemon.

`extras/` holds the `systemd --user` unit and the session hooks; see `extras/README.md`.

## Interface

| Action | Gesture |
| --- | --- |
| Open a file as a preview tab (italic, replaced by the next preview) | click in the tree |
| Keep a tab | double-click in the tree or on the tab |
| Follow a link as a preview / in a new kept tab | click / `Ctrl`+click |
| Open a path written in a page | click / `Ctrl`+click on the dotted-underlined path |
| Reorder tabs | drag a tab; on touch, hold it first |
| Close a tab | `×` or middle click on the tab |
| Search a file by name | `Ctrl+P` or the magnifier button; `Enter` previews, `Ctrl+Enter` keeps |
| Hide or show the tree | `Ctrl+B` or the panel button |
| Move the tree to the other side | the arrows button |
| Resize the tree | drag its inner edge; double-click resets it |

The workspace selector, at the head of the tree, lists each workspace with its branch, sessions
and Chantier in progress. The active tab lives in the URL (`/#/<ws>/<path>`); open tabs are kept
in `localStorage` per workspace, tab order included, layout and theme for all. A directory URL
(`/<ws>/x/`) redirects to `/#/<ws>/x/`, which reveals
the directory: the tree (or the drawer on a narrow screen) opens, the directory unfolds and
flashes, and the URL returns to the active tab, so the same link works again.

A path written as inline `code`, or alone as a front matter value, becomes a link when it names a
file or directory served by mdview; fenced code blocks are left alone. It may be relative to the
page (`./`, `../`), absolute, or start with `~/`; `:line`, `:line:col` and `#Lx-Ly` suffixes are
ignored. An absolute path goes to the workspace whose root is its longest prefix, after
`/api/resolve` confirms it is served. A bare path is tried from the root, then from the page's
project (the directory holding `.claude/`), then from the page.

Search matches letters in order, not necessarily adjacent (`mdvbrf`); several words separated
by spaces match in any order (`brf mdv`). A match in the file name ranks above a match in the
directories. `.git`, `.venv` and `node_modules` are neither searched nor watched.

### Chantier panel

`/api/chantiers?ws=<ws>` reads `<root>/.claude/implementation/*.md` and
`<root>/*/.claude/implementation/*.md`, without `*.brief.md`, `*.audit.md` and `*.plan.md`. It keeps
the Suivis whose TOML front matter says `statut = "en-cours"` or `"bloqué"`, and links their Suivi,
`brief`, `plan` and latest `audit` report, resolved from the directory that holds `.claude/`. A
missing field or file shows a greyed link.

### Clickable paths on claude.ai

`extras/mdview-links.user.js` is a Tampermonkey userscript for `claude.ai`. An inline `code` that
names a file or directory served by mdview becomes clickable: a click opens it in the mdview tab,
reused from one click to the next; `Ctrl`+click or a middle click opens a new tab. Paths are
checked with `/api/resolve`: an absolute or `~/` path as is, a relative one under the root of
each active workspace in turn, the first served winning; `:line` suffixes are ignored. The
instance address defaults to `http://localhost:8642` and can be changed from the Tampermonkey
menu.

## Security

mdview is meant to be read through an SSH tunnel to `127.0.0.1`.

- It listens on `127.0.0.1` only.
- Every request goes through one guard: a `Host` header other than `localhost`, `127.0.0.1` or
  `[::1]` is refused with `421`, whatever the port. The only write is `POST /api/workspaces`, and
  it needs the `X-Mdview` header, which a page of another origin cannot send without a CORS
  preflight that nothing grants; without it, `403`. Any other method gets `405`. WebSocket
  handshakes need no `Origin` or an allowed one.
- No browser authentication: any local user can read what the daemon serves.
- `.credentials.json`, `.env*`, `*.key` and `*.pem` are never served, listed or searched, anywhere
  in a path, nor through a symbolic link; neither is a link whose target leaves its workspace's
  root. They
  answer `404`, like a missing file.
- Nothing served runs in mdview's origin: text files are rendered as escaped code, `?raw` is
  `text/plain` with `nosniff`, other files get their extension's type with `nosniff`, and SVG
  files are sandboxed.

## Build and install

```sh
go build -o bin/mdview .
ln -sfn "$PWD/bin/mdview" ~/.local/bin/mdview
```

`bin/` is ignored by git; rebuilding updates the linked command.

## Development

```sh
go test ./... && go vet ./... && test -z "$(gofmt -l .)"
node --test internal/assets/tests/
```

The shell is plain HTML, CSS and JavaScript embedded with `go:embed`, without framework or build
chain. Its pure logic (tabs, search, links, layout) lives in `internal/assets/logic.mjs`, tested by
`node --test` without `package.json`.

## Third-party notices

`internal/assets/github-markdown.css` is derived from `github-markdown-css` v5.5.1, and `internal/assets/mermaid.min.js` is bundled from `mermaid` v11.12.0. Both are MIT licensed. See `THIRD_PARTY_NOTICES.txt` for the bundled attribution summary.
