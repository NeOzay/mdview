+++
id = "demon-et-hooks-session"
title = "Faire tourner mdview en service systemd --user et enregistrer les sessions Claude Code par hooks"
date = 2026-11-30
source = "discussion sur l'évolution de mdview, session du 2026-11-30"
+++

## À faire

Un seul mdview permanent, lancé par un service `systemd --user`, écoute sur `127.0.0.1` (accès PC
et téléphone par tunnel SSH, pas d'authentification du navigateur). Les hooks `SessionStart` et
`SessionEnd` de Claude Code lui envoient `cwd` et `session_id` par `POST /api/workspaces`, avec un
en-tête maison exigé (contre une requête venue d'une page web) en plus du contrôle de `Host`. Le
serveur vérifie lui-même qu'une session vit (pid), `SessionEnd` ne partant pas sur un plantage.
`~/.claude/sessions/<pid>.json` (nom, statut busy/idle, tmux) peut enrichir l'affichage, en bonus :
format interne non documenté, son absence ne doit rien casser.

La couche d'intégration (unité systemd, hooks) vit dans `~/.claude`, pas dans ce dépôt ; mdview y
devient une dépendance déclarée dans `~/.claude/OUTILLAGE.md`.

## Fait le

2026-12-01, Chantier `demon-multi-workspace` : `.claude/implementation/done/2026-12-01-demon-multi-workspace.md`.

## Références

- Contrôle de `Host` : `internal/server/security.go` (`allowedHostSet`).
- Démarrage et port : `main.go`, `internal/server/server.go`.
- Hooks Claude Code : `~/.claude/settings.json`, `~/.claude/hooks/`.
- Préalable à `multi-workspace` et `journal-modifications-claude`.
