+++
id = "chemins-cliquables"
title = "Rendre cliquables les chemins écrits dans les pages"
date = 2026-11-29
source = "demande de l'utilisateur après la Clôture de mdview-pipeline"
+++

## À faire

Un chemin de fichier écrit dans une page (code en ligne comme `internal/assets/app.js`, valeur
d'un champ du front matter comme `plan` ou `brief`) devient un lien qui ouvre le fichier dans
mdview, s'il existe sous la racine et passe la liste de refus. Il suit le même modèle d'onglets
que les liens de page : onglet courant au clic, `Ctrl`+clic en onglet définitif.

## Fait le

2026-11-29, Chantier `liseuse-navigation` : `.claude/implementation/done/2026-11-29-liseuse-navigation.md`.

## Références

- Rendu du front matter : `internal/renderer/frontmatter.go` (`renderFrontMatter`,
  `renderValue`) ; rendu Markdown : `internal/renderer/renderer.go`.
- Interception des liens de page et ouverture en onglet : `internal/assets/app.js`
  (`resolveLink`, gestion de `a[href]`).
- Contrôle d'un chemin servi : `resolve` dans `internal/server/security.go`.
- Chantier archivé : `.claude/implementation/done/2026-11-29-mdview-pipeline.md`.
