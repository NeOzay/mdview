+++
id = "jetons-semantiques"
title = "Ajouter la couche sémantique des LSP déjà configurés, poussée quand elle est prête"
date = 2026-11-30
source = "discussion sur l'évolution de mdview, session du 2026-11-30"
+++

## À faire

Dans l'instance Nvim du moteur, attacher les seuls LSP déjà configurés dans
`~/.config/nvim/lsp/`, et ajouter aux spans Tree-sitter ceux des jetons sémantiques (extmarks).
Le serveur sert d'abord la coloration Tree-sitter, puis pousse la couche sémantique par WebSocket
quand le LSP a répondu (plusieurs secondes au premier fichier d'un projet). Racine LSP calculée par
projet ; LSP arrêtés après inactivité.

## Références

- Configurations LSP : `~/.config/nvim/lsp/`, `~/.config/nvim/lua/plugins/lspconfig.lua`.
- Rechargement en direct : `internal/server/hub.go`, `internal/server/server.go`.
- Dépend de `moteur-nvim-treesitter`.
