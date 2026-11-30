+++
id = "diffs-git"
title = "Lister et afficher les diffs git (arbre de travail, commits, Chantier par rapport à sa Base)"
date = 2026-11-30
source = "discussion sur l'évolution de mdview, session du 2026-11-30"
+++

## À faire

Une vue « changements » : la liste des fichiers modifiés dans l'arbre, puis le diff d'un fichier,
côte à côte ou unifié, avec diff intra-ligne. Sources : arbre de travail et index contre `HEAD`, un
commit ou une plage, et la branche d'un Chantier contre sa Base, Étape par Étape grâce aux tags —
accessible depuis le panneau Chantier. Passer par la commande `git` (`diff --name-status`,
`diff -U`) plutôt que go-git. Colorer les deux versions entières du fichier par le moteur Nvim,
puis projeter les lignes du diff dessus : un hunk coloré seul perd son contexte syntaxique.
Consultation seule : aucune action accepter/rejeter.

## Références

- Équivalent Nvim : codediff.nvim et `~/.config/nvim/lua/plugins/codediff/explorer.lua`.
- Panneau Chantier : `internal/server/chantier.go`.
- Dépend de `moteur-nvim-treesitter` ; `journal-modifications-claude` réutilise la vue.
