+++
id = "onglets-reordonnables"
title = "Réordonner les onglets à la souris"
date = 2026-11-29
source = "demande de l'utilisateur après la Clôture de mdview-pipeline"
+++

## À faire

Pouvoir déplacer un onglet par glisser-déposer dans la barre d'onglets, comme dans un IDE. Le
nouvel ordre se garde au rechargement, avec le reste de l'état des onglets.

## Fait le

2026-11-29, Chantier `liseuse-navigation` : `.claude/implementation/done/2026-11-29-liseuse-navigation.md`.

## Références

- État des onglets et ses opérations pures : `internal/assets/logic.mjs` (`emptyTabs`,
  `openTab`, `insertAfterActive`), testés dans `internal/assets/tests/tabs.test.mjs`.
- Rendu et événements de la barre : `internal/assets/app.js`, `internal/assets/app.css`.
- Chantier archivé : `.claude/implementation/done/2026-11-29-mdview-pipeline.md` (Étape 8,
  onglets à la VS Code).
