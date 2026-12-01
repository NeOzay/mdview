+++
id = "sous-commande-apres-drapeau"
title = "Un drapeau placé avant la sous-commande la fait prendre pour un chemin"
date = 2026-12-01
severite = "note"
chantier = "demon-multi-workspace"
reference = "R5"
pin = false
+++

## Constat

La sous-commande n'est reconnue qu'en premier argument (`main.go`) : `mdview -p 18649 status`
prend `status` pour un chemin et répond « stat …/status: no such file or directory », code 1.
L'usage documente `mdview status [-p port]`.

## Pourquoi c'est gênant

L'erreur n'oriente pas vers la bonne forme : on cherche un fichier `status` au lieu de déplacer
le drapeau.

## Pour solder

Chercher la sous-commande après les drapeaux (`flags.Parse` puis `flags.Arg(0)`), ou refuser un
drapeau placé avant une sous-commande connue avec un message qui renvoie à l'usage.
