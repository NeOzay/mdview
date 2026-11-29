# mdview

`mdview` is a Go CLI that serves a directory to the browser as a read-only, IDE-like reader: a file
tree, tabs, name search and live reload. It renders Markdown, TOML front matter and source files,
and lists the Chantiers in progress of an implementation-tracker pipeline. It can also export a
Markdown file to standalone HTML.

## Features

- GitHub-styled Markdown with syntax highlighting and Mermaid diagrams.
- TOML front matter (`+++ … +++`) shown as a key/value table in file order, Marqueurs
  (`<À REMPLIR…>`, `<OPTIONNEL…>`) as badges; YAML or unreadable TOML shown as highlighted code.
- Text files (`.toml`, `.py`, `.json`, `.go`, files without extension…) rendered as highlighted
  code with line numbers instead of being downloaded; `?raw` serves the raw bytes as
  `text/plain`.
- Single page shell: file tree (left or right, resizable, collapsible), VS Code-like tabs,
  `Ctrl+P` search by file name, Chantier panel.
- Live reload per tab over WebSockets; the tree and the search list follow file creation and
  removal.
- Narrow screens (below 768 px): the tree becomes a drawer.
- Standalone HTML conversion with embedded CSS.

## Usage

```sh
mdview [path]            # a directory: the shell; a Markdown file: that page alone
mdview -p 8642 ~/.claude
MDVIEW_PORT=9091 mdview docs
mdview -c README.md
mdview -c README.md -o README.preview.html
mdview -v
```

| Flag | Description |
| --- | --- |
| `-H`, `--host` | Listen host. Defaults to `127.0.0.1`. |
| `-p`, `--port` | Server port. Defaults to `8080` unless `MDVIEW_PORT` is set. |
| `-c`, `--convert` | Convert a Markdown file to standalone HTML instead of starting the server. |
| `-o`, `--output` | Output file path for conversion mode. |
| `-v`, `--version` | Print the embedded version string. |

If the requested port is busy, mdview tries the next ones (up to 1000 attempts).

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

The active tab lives in the URL (`/#/<path>`); open tabs, layout and theme are kept in
`localStorage`, tab order included. A directory URL (`/x/`) redirects to `/#/x/`, which reveals
the directory: the tree (or the drawer on a narrow screen) opens, the directory unfolds and
flashes, and the URL returns to the active tab, so the same link works again.

A path written as inline `code`, or alone as a front matter value, becomes a link when it names a
file or directory served by mdview; fenced code blocks are left alone. It may be relative to the
page (`./`, `../`), absolute under the served root, or start with `~/`; `:line`, `:line:col` and
`#Lx-Ly` suffixes are ignored. A bare path is tried from the root, then from the page's project
(the directory holding `.claude/`), then from the page.

Search matches letters in order, not necessarily adjacent (`mdvbrf`); several words separated
by spaces match in any order (`brf mdv`). A match in the file name ranks above a match in the
directories. `.git`, `.venv` and `node_modules` are neither searched nor watched.

### Chantier panel

`/api/chantiers` reads `<root>/.claude/implementation/*.md` and
`<root>/*/.claude/implementation/*.md`, without `*.brief.md`, `*.audit.md` and `*.plan.md`. It keeps
the Suivis whose TOML front matter says `statut = "en-cours"` or `"bloqué"`, and links their Suivi,
`brief`, `plan` and latest `audit` report, resolved from the directory that holds `.claude/`. A
missing field or file shows a greyed link.

### Clickable paths on claude.ai

`extras/mdview-links.user.js` is a Tampermonkey userscript for `claude.ai`. An inline `code` that
names a file or directory served by mdview becomes clickable: a click opens it in the mdview tab,
reused from one click to the next; `Ctrl`+click or a middle click opens a new tab. Paths are
checked against `/api/files`; absolute paths under the served root, `~/` paths and `:line`
suffixes are handled. The instance address defaults to `http://localhost:8642` and can be changed
from the Tampermonkey menu.

## Security

mdview is meant to be read through an SSH tunnel to `127.0.0.1`.

- It listens on `127.0.0.1` by default.
- Every request goes through one guard: a `Host` header other than `localhost`, `127.0.0.1`,
  `[::1]` or the `-H` value is refused with `421`, whatever the port; any method other than
  `GET` and `HEAD` gets `405`. WebSocket handshakes need no `Origin` or an allowed one.
- `.credentials.json`, `.env*`, `*.key` and `*.pem` are never served, listed or searched, anywhere
  in a path, nor through a symbolic link; neither is a link whose target leaves the root. They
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
