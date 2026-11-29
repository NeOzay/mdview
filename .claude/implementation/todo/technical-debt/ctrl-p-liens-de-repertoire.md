+++
id = "ctrl-p-liens-de-repertoire"
title = "Ctrl+P ne parcourt pas les répertoires reliés par lien symbolique"
date = 2026-11-29
severite = "note"
chantier = "mdview-pipeline"
reference = "R3"
pin = false
+++

## Constat

L'arbre de mdview affiche et laisse déplier un répertoire relié par lien symbolique interne à la
racine (`handleTree` suit la cible par `os.Stat`, `internal/server/api.go`), mais `/api/files` le
parcourt par `filepath.WalkDir`, qui ne suit pas ces liens (`handleFiles`, même fichier).

## Pourquoi c'est gênant

Un fichier visible dans l'arbre sous un tel répertoire est introuvable par `Ctrl+P`. Aucun cas
réel constaté dans `~/.claude` ni dans le dépôt.

## Pour solder

Faire suivre à `handleFiles` les liens de répertoire dont `resolve` admet la cible, avec une garde
contre les cycles (ensemble des cibles déjà parcourues) et un test dans
`internal/server/api_test.go` ; ou le documenter dans le README comme limite de la recherche.
