+++
id = "serveur-de-test-recopie-new"
title = "Le serveur des tests recopie les initialisations de server.New"
date = 2026-12-01
severite = "note"
chantier = "demon-multi-workspace"
reference = "R6"
pin = false
+++

## Constat

`newTestServer` (`internal/server/security_test.go`) monte le `Server` à la main et recopie sept
initialisations de `server.New` : registre, hub, watchers, `procRoot`, `sessionsDir`, `onChange`,
upgrader. Le motif existait avant le Chantier `demon-multi-workspace`, qui l'a élargi.

## Pourquoi c'est gênant

Un champ ajouté à `New` et oublié dans les tests diverge sans bruit, et les tests serveur, dont
celui de C9 (démarrage sans `~/.claude/sessions/`), n'exercent pas le démarrage réel.

## Pour solder

Extraire de `New` un constructeur sans écoute (`newServer(cfg)`, tout sauf le listener), appelé
par `New` et par `newTestServer`, qui ne remplace ensuite que `procRoot`, `sessionsDir` et le
démarreur de watchers.
