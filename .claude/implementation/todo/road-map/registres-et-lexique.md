+++
id = "registres-et-lexique"
title = "Ajouter un panneau Registres, et les définitions du Lexique au survol"
date = 2026-11-30
source = "discussion sur l'évolution de mdview, session du 2026-11-30"
+++

## À faire

Porter les intégrations Nvim : un panneau des Registres (road-map, dette ; pins de la dette en
tête), et les termes du lexique (majuscule initiale) soulignés dans les pages, avec leur
définition au survol. Comme dans Nvim, mdview ne lit ni lexique ni liste : tout vient des commandes
`list-dir`, `lexique` et `impl-list`.

Préalable, dans `~/.claude` et pas ici : une sortie `--json` pour `list-dir list`,
`lexique definitions` et `impl-list`, à noter dans la road-map de ce dépôt-là.

## Références

- Équivalents Nvim : `~/.config/nvim/lua/registres.lua`, `~/.config/nvim/lua/lexique.lua`.
- Lecture du front matter en double aujourd'hui : `internal/renderer/frontmatter.go`,
  `internal/server/chantier.go`.
- Dépend de `decouper-app-js` et `multi-workspace`.
