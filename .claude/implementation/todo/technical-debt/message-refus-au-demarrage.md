+++
id = "message-refus-au-demarrage"
title = "Le message de refus au démarrage dit « file does not exist » d'un fichier présent"
date = 2026-11-29
severite = "note"
chantier = "mdview-pipeline"
reference = "R4"
pin = false
+++

## Constat

`checkServedTarget` (`internal/server/security.go`) enveloppe `errDenied`, qui enveloppe
`fs.ErrNotExist` pour qu'un chemin refusé se présente en HTTP comme absent. Au démarrage, le
message devient « refusing to serve …/.env: path denied: file does not exist » alors que le
fichier existe.

## Pourquoi c'est gênant

Le diagnostic se contredit et peut faire chercher un fichier manquant. Sans effet sur la
sécurité : la tête du message dit déjà le refus.

## Pour solder

Au démarrage, renvoyer une erreur propre, par exemple
`fmt.Errorf("refusing to serve %s: name in the deny list", path)`, sans envelopper `errDenied` ;
garder `errDenied` pour `resolve`.
