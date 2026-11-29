+++
id = "reveler-repertoire"
title = "Rendre visible la révélation d'un répertoire ouvert par l'ancre"
date = 2026-11-29
source = "discussion après le userscript des chemins cliquables sur claude.ai"
+++

## À faire

Un répertoire ouvert par l'ancre (`/#/internal/assets/`, par exemple depuis un chemin cliqué
dans claude.ai) se déplie dans l'arbre, sans onglet : garder ce geste et le rendre fiable.

- Montrer l'arbre s'il est masqué (`Ctrl+B`), ou ouvrir le tiroir sur écran étroit.
- Sélectionner la ligne du répertoire et la faire clignoter brièvement.
- Remettre ensuite l'ancre à l'onglet actif, comme pour un fichier : aujourd'hui elle reste à
  `#/<répertoire>/`, et un second clic sur le même répertoire ne déclenche aucun `hashchange`.

Écartés : ouvrir le `README.md` du répertoire (imprévisible sans README) ; un onglet de liste du
répertoire (double emploi avec l'arbre).

## Fait le

2026-11-29, Chantier `liseuse-navigation` : `.claude/implementation/done/2026-11-29-liseuse-navigation.md`.

## Références

- `revealPath` et `openPath` dans `internal/assets/app.js` ; démarrage sur une ancre de
  répertoire, et retour d'une iframe menée au shell par `/x/ → /#/x/`, même fichier.
- `ancestors`, `hashToPath`, `pathToHash` dans `internal/assets/logic.mjs`, testés sous
  `internal/assets/tests/`.
- Redirection d'un répertoire vers `/#/x/` : `handleRequest`, `internal/server/server.go`.
- Userscript : `extras/mdview-links.user.js`.
