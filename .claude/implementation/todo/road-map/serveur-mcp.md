+++
id = "serveur-mcp"
title = "Exposer un serveur MCP (open, show_diff, show_chantier)"
date = 2026-11-30
source = "discussion sur l'évolution de mdview, session du 2026-11-30"
+++

## À faire

mdview expose un serveur MCP en HTTP, déclaré dans la configuration de Claude Code, pour que
Claude montre activement un fichier, un diff ou un Chantier au lieu d'en citer le chemin :
`open(path, line)`, `show_diff(ref)`, `show_chantier`. L'ouverture passe par les onglets serveur et
atteint donc tous les navigateurs. Une skill « montrer dans mdview » peut l'accompagner, côté
`~/.claude`.

## Références

- Dépend de `onglets-serveur` et `diffs-git`.
- Déclaration MCP : `~/.claude.json` ou `.mcp.json`.
