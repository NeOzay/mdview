+++
gabarit = "brief"
slug = "demon-multi-workspace"
titre = "Un mdview permanent qui sert un workspace par racine git des sessions Claude Code, sur un app.js découpé en modules"
statut = "validé"
"créé" = 2026-11-30
+++

## Intention

**Symptôme** : mdview sert une seule racine, fixée au lancement (`rootPath`/`realRoot`,
`internal/server/server.go`) ; changer de projet passe par `mdvue`, qui tue mdview
(`pkill -x mdview`) et le relance sur un autre répertoire. Le shell tient dans un `app.js` de
1275 lignes où chaque fonction nouvelle s'empile.

**But** : livrer en un seul Chantier les trois Éléments de `road-map/` — `decouper-app-js`,
`demon-et-hooks-session`, `multi-workspace` — tels que leurs sections « À faire » les décrivent :
un mdview permanent qui découvre les workspaces des sessions par hooks, les sert côte à côte sous
`/#/<ws>/<chemin>`, sur un shell découpé en modules ES.

## Critères de réussite

- **C1** — `go test ./... && go vet ./... && test -z "$(gofmt -l .)"` et
  `node --test internal/assets/tests/` passent.
- **C2** — `app.js` n'est plus qu'un point d'entrée qui importe des modules ES, embarqués par
  `assets.go` et servis sans build ; les tests JS existants passent sans que leurs assertions
  changent ; arbre, onglets, recherche, panneau Chantier, liens et rechargement se comportent
  comme avant.
- **C3** — `POST /api/workspaces` sans l'en-tête maison est refusé, avec un `Host` étranger rend
  421, avec l'en-tête enregistre le workspace (tests Go).
- **C4** — Deux sessions d'un même dépôt donnent un seul workspace, un worktree en donne un
  second ; le `ws` d'une racine est identique après redémarrage (tests).
- **C5** — Une session tuée par `kill -9`, sans `SessionEnd`, rend son workspace inactif (grisé,
  en fin de liste) ; « oublier » le retire.
- **C6** — `/#/<ws>/<chemin>` ouvre le fichier ; un chemin absolu va au workspace de plus long
  préfixe ; un chemin hors de la racine de son workspace est refusé (tests de `resolve`).
- **C7** — `mdview <chemin>` avec le démon actif ajoute le workspace et affiche l'URL ; démon
  arrêté, il échoue avec un message et un code non nul ; les commandes de pilotage donnent le port
  et les workspaces, et en retirent un.
- **C8** — Un watcher fsnotify n'est actif que pour un workspace qu'un client regarde (test).
- **C9** — Le démon démarre et enregistre les sessions sans `~/.claude/sessions/` (test avec un
  `HOME` vide).
- **C10** — `extras/` contient l'unité `systemd --user` (démon sur `127.0.0.1:8642`) et les
  scripts des hooks `SessionStart`/`SessionEnd`.
- **C11** — Les onglets du `localStorage` sont rangés sous une clé par workspace.

## Hors-périmètre

- Onglets côté serveur (`onglets-serveur`) : les onglets restent dans `localStorage`, avec une
  clé par workspace (dit).
- `moteur-nvim-treesitter`, `registres-et-lexique`, `diffs-git`, `journal-modifications-claude` :
  ni inclus ni empêchés (dit).
- Poser les liens dans `~/.claude` (unité systemd, hooks, `settings.json`, `OUTILLAGE.md`) : fait
  plus tard, dans une session de `~/.claude` (dit).
- Authentification du navigateur (dit).
- Persister les workspaces ajoutés à chaud au-delà d'un redémarrage du démon (dit).
- Le mode conversion `-c`/`-o` : supprimé, pas porté (dit).

## Signaux de dérive

- **S1** — Un bundler, un `package.json` de build ou une étape de génération des assets apparaît
  (dit).
- **S2** — Une Étape de découpage change un comportement ou une assertion de test (dit).
- **S3** — Une route d'écriture admet une requête sans l'en-tête maison ou sans le contrôle de
  `Host`, ou le démon écoute ailleurs que sur `127.0.0.1` (dit).
- **S4** — Le Chantier écrit dans `~/.claude` (dit).
- **S5** — Les onglets, ou les workspaces ajoutés à chaud, sont persistés côté serveur (dit).
- **S6** — Une fonction dépend de la présence ou du format de `~/.claude/sessions/*.json` (dit).
- **S7** — Un chemin est servi sans passer par `resolve` confiné à la racine de son workspace
  (dépôt: `internal/server/security.go`).
- **S8** — Les watchers tournent en permanence sur tous les workspaces
  (dépôt: `.claude/implementation/todo/road-map/multi-workspace.md`).
- **S9** — Le démon démarre sur un autre port que celui demandé sans échouer, comme le fait
  `listenWithFallback` : les hooks posteraient au mauvais port
  (dépôt: `internal/server/server.go`).

## Contraintes connues de l'utilisateur

- **Décision** : un seul mdview permanent, service `systemd --user`, qui n'écoute que sur
  `127.0.0.1` ; accès PC et téléphone par tunnel SSH (dit).
- **Décision** : les sessions s'enregistrent par les hooks `SessionStart`/`SessionEnd`
  (`POST /api/workspaces`, `cwd` et `session_id`), avec un en-tête maison exigé en plus du contrôle
  de `Host` ; le serveur vérifie lui-même qu'une session vit (dit).
- **Décision** : `~/.claude/sessions/*.json` n'est qu'un bonus ; son absence ne casse rien (dit).
- **Décision** : un workspace = la racine git du `cwd` d'une session ; un worktree est un
  workspace distinct ; les répertoires passés au lancement du démon sont fixes (dit).
- **Décision** : un workspace inactif reste, grisé, en fin de liste, avec un bouton « oublier »
  (dit).
- **Décision** : URL `/#/<ws>/<chemin>`, `ws` stable ; un chemin absolu va au workspace dont la
  racine est le plus long préfixe (dit).
- **Décision** : `app.js` découpé en modules ES servis tels quels, sans bundler, à comportement
  constant (dit).
- **Décision** : l'unité systemd et les scripts de hooks sont livrés dans `extras/` de mdview ;
  `~/.claude` n'y fera que des liens (dit).
- **Décision** : `mdview <chemin>` ajoute `<chemin>` au démon comme workspace ajouté à la main ;
  celui-ci vit jusqu'à « oublier » ou au redémarrage du démon (dit).
- **Décision** : des commandes interrogent et pilotent le démon : port, workspaces ajoutés,
  retrait d'un workspace (dit).
- **Décision** : `-c` est supprimé ; `-p` fixe le port au lancement du serveur (dit).
- **Décision** : `mdvue` et `mdstop` sont retirés de `~/.zshrc` (dit).
- **Décision** : le démon écoute par défaut sur 8642, le port de `mdvue` (dit).
- **Décision** : sans démon joignable, `mdview <chemin>` échoue en le disant ; il ne démarre pas
  de serveur (dit).
- **Décision** : ordre interne — découpage d'`app.js` à comportement constant, puis registre de
  workspaces avec les workspaces fixes, puis API d'enregistrement, hooks, unité systemd, commandes
  de pilotage et sélecteur des sessions (dit).
- **Décision** : le champ `road-map` du Suivi porte `multi-workspace` ; `decouper-app-js` et
  `demon-et-hooks-session` sont nommés au Suivi et déplacés par `list-dir move` à la Clôture
  (dit).
- **Existant** : `guard` refuse toute méthode autre que GET/HEAD ; `POST /api/workspaces` est la
  première route d'écriture (dépôt: `internal/server/security.go`).
- **Existant** : `listenWithFallback` prend en silence le port suivant quand le demandé est occupé
  (dépôt: `internal/server/server.go`).
- **Existant** : les assets du shell sont embarqués nommément (`//go:embed app.js app.css
  logic.mjs`) ; chaque module nouveau doit y entrer (dépôt: `internal/assets/assets.go`).

## Incertitudes à lever en plan

- Comment `mdview <chemin>` et les commandes de pilotage trouvent le démon (port fixe, fichier
  d'état, variable) — à concevoir au Plan.
