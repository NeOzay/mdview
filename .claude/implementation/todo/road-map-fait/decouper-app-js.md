+++
id = "decouper-app-js"
title = "Découper app.js en modules ES, sans étape de build"
date = 2026-11-30
source = "discussion sur l'évolution de mdview, session du 2026-11-30"
+++

## À faire

`internal/assets/app.js` (1275 lignes) porte toute la logique du shell : arbre, onglets,
recherche, panneau Chantier, liens, rechargement. Le découper en modules ES servis tels quels
(pas de bundler), avant d'y ajouter le sélecteur de workspaces, la vue des diffs et les panneaux à
venir. Le comportement ne change pas ; les tests `internal/assets/tests/` restent verts.

## Fait le

2026-12-01, Chantier `demon-multi-workspace` : `.claude/implementation/done/2026-12-01-demon-multi-workspace.md`.

## Références

- `internal/assets/app.js`, `internal/assets/logic.mjs` (logique déjà extraite et testée).
- Embarquement des assets : `internal/assets/assets.go`.
- Préalable à `multi-workspace`, `onglets-serveur`, `diffs-git`, `registres-et-lexique`.
