+++
id = "onglets-serveur"
title = "Garder les onglets côté serveur par workspace et les synchroniser entre navigateurs"
date = 2026-11-30
source = "discussion sur l'évolution de mdview, session du 2026-11-30"
+++

## À faire

Les onglets gardés (liste, ordre) passent du `localStorage` au serveur, un état par workspace,
persisté dans `$XDG_STATE_HOME/mdview/workspaces/<ws>.json` (jamais dans le projet). Le serveur fait
autorité : le client envoie des opérations (ouvrir, fermer, déplacer, garder), le serveur les
applique, versionne et diffuse par le hub WebSocket ; la dernière écriture gagne.

Restent locaux au navigateur : l'onglet d'aperçu, l'onglet actif (hash de l'URL), le défilement.
Restent locaux à l'appareil (`localStorage`) : disposition de l'arbre, thème, panneau Chantier.

## Références

- `serializeTabs`/`restoreTabs` : `internal/assets/logic.mjs` ; usages de `localStorage` dans
  `internal/assets/app.js`. Tests : `internal/assets/tests/tabs.test.mjs`.
- Hub WebSocket : `internal/server/hub.go`.
- Dépend de `multi-workspace`.
