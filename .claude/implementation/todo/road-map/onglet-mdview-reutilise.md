+++
id = "onglet-mdview-reutilise"
title = "Ouvrir un chemin cité sur claude.ai dans un onglet mdview déjà ouvert, de préférence du même workspace"
date = 2026-12-01
source = "chantier demon-multi-workspace, contrôle de l'Étape 12, 2026-12-01"
+++

## À faire

Le userscript ouvre un chemin par `window.open(url, "mdview")` : il ne retrouve que l'onglet qu'il
a ouvert lui-même, et en ouvre un nouveau sinon. Une page de claude.ai ne voit pas les autres
onglets ; le choix passe donc par le démon. Le userscript poste « ouvrir ce chemin » au démon
(action de `POST /api/workspaces`, en-tête `X-Mdview`, Host contrôlé : la seule route
d'écriture). Le démon l'envoie par WebSocket à un seul shell connecté : un shell du workspace du
chemin s'il y en a, sinon un autre ; ce shell ouvre le chemin. Sans shell connecté, le userscript
ouvre un nouvel onglet, comme aujourd'hui.

Limite connue : le shell qui reçoit le chemin ne peut pas passer de lui-même au premier plan. À
voir : un signal visible (titre de l'onglet, notification), ou préférer le dernier shell
qui a eu le focus.

## Références

- Userscript : `extras/mdview-links.user.js` (`open`, `/api/resolve`).
- Hub par workspace : `internal/server/hub.go` (connexions rangées par `ws`).
- Garde d'écriture : `internal/server/security.go` (`writeRoute`, `writeHeader`).
- Shell : `internal/assets/app.js` (`connect`, messages du serveur), `internal/assets/tabs.js`
  (`openPath`).
- Dépend de `multi-workspace`.
