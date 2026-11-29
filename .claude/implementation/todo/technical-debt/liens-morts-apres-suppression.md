+++
id = "liens-morts-apres-suppression"
title = "Un chemin cité reste relié après la suppression de son fichier"
date = 2026-11-29
severite = "note"
chantier = "liseuse-navigation"
reference = "R3"
pin = false
reviewed = "<OPTIONNEL date>"
category = "<OPTIONNEL>"
+++

## Constat

`linkPaths` (`internal/assets/app.js`) ne fait qu'ajouter des liens : quand `loadFiles` rend une
liste neuve, `relinkFrames` relie les chemins apparus mais laisse reliés ceux dont le fichier a
disparu, jusqu'au rechargement de la page.

## Pourquoi c'est gênant

Un soulignement pointillé promet un fichier absent. Le clic mène à la page 404 lisible
(`notFoundPage`, « Ce fichier n'existe pas. ») : transitoire, sans perte.

## Pour solder

Au rebalayage, défaire les `a.mdview-path` dont la cible n'est plus servie, en rendant le code ou
le texte d'origine.

## Assumé

Le Journal de décisions de `liseuse-navigation` (2026-11-29) a préféré la page 404 lisible, qui
couvre aussi une ancre ou un onglet restauré vers un chemin absent.
