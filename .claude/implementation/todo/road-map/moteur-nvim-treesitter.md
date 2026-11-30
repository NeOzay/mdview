+++
id = "moteur-nvim-treesitter"
title = "Colorer le code par une instance Nvim headless (Tree-sitter, thème de l'utilisateur), avec repli chroma"
date = 2026-11-30
source = "discussion sur l'évolution de mdview, session du 2026-11-30"
+++

## À faire

Une instance `nvim --headless --listen <socket>` persistante, pilotée en msgpack-RPC depuis Go
(`github.com/neovim/go-client`), chargée par un `init` minimal dédié (`mdview.lua` : parsers,
thème de l'utilisateur, rien d'interactif) et non par la configuration complète. Une fonction Lua
rend les spans (`ligne, col_début, col_fin, groupe`) des captures Tree-sitter ; le CSS des groupes
est tiré une fois de `nvim_get_hl`, pour afficher le thème de Nvim. Cache par chemin, mtime et
hash ; file d'attente ou petit pool contre l'accès concurrent. chroma reste le repli : Nvim absent,
fichier trop gros, délai dépassé. Les blocs de code du Markdown passent par le même moteur.

Essai du 2026-11-30 : `TOhtml` headless sur `internal/server/server.go`, parsers de
`~/.local/share/nvim/site`, 386 spans en 0,48 s à froid.

## Références

- Rendu actuel du code : `internal/renderer/code.go` (chroma) ; blocs de code Markdown :
  `internal/renderer/renderer.go` (goldmark-highlighting).
- Configuration Nvim : `~/.config/nvim/` (thème, parsers, `lsp/`).
- Préalable à `diffs-git` et `jetons-semantiques`.
