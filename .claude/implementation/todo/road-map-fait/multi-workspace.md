+++
id = "multi-workspace"
title = "Servir un workspace par racine git des sessions, avec sélecteur et URL /#/<ws>/<chemin>"
date = 2026-11-30
source = "discussion sur l'évolution de mdview, session du 2026-11-30"
+++

## À faire

Remplacer la racine unique par un registre de workspaces : un workspace = la racine git du `cwd`
d'une session (plusieurs sessions d'un même dépôt partagent le workspace ; un worktree en est un
distinct), plus les répertoires passés en ligne de commande, fixes. `resolvePath` confine chaque
requête à la racine de son workspace. Watchers fsnotify paresseux : actifs seulement quand un client
regarde le workspace.

URL `/#/<ws>/<chemin>`, `ws` stable (nom du répertoire + hash court) pour que les liens survivent
au redémarrage ; un chemin absolu (userscript claude.ai) va au workspace dont la racine est le plus
long préfixe. Sélecteur : sessions, statut, branche, Chantier en cours. Les workspaces dont plus
aucune session ne vit sont gardés, grisés et en fin de liste ; un bouton « oublier » les retire.

## Fait le

2026-12-01, Chantier `demon-multi-workspace` : `.claude/implementation/done/2026-12-01-demon-multi-workspace.md`.

## Références

- Racine unique aujourd'hui : `rootPath`/`realRoot` et `resolvePath` dans
  `internal/server/server.go` ; `resolve` dans `internal/server/security.go`.
- Watcher : `internal/watcher/watcher.go`. Panneau Chantier, à rendre par workspace :
  `internal/server/chantier.go`.
- Userscript : `extras/mdview-links.user.js`.
- Dépend de `demon-et-hooks-session` et `decouper-app-js`.
