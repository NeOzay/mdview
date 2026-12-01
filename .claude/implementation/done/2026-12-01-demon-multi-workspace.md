+++
gabarit = "suivi"
slug = "demon-multi-workspace"
titre = "Un mdview permanent qui sert un workspace par racine git des sessions Claude Code, sur un app.js découpé en modules"
branche = "demon-multi-workspace"
base = "main"
statut = "terminé"
session = 3
lettre = "A"
"modèle" = "opus"
plan = ".claude/implementation/done/2026-12-01-demon-multi-workspace.plan.md"
brief = ".claude/implementation/done/2026-12-01-demon-multi-workspace.brief.md"
audit = ".claude/implementation/done/2026-12-01-demon-multi-workspace.audit"
road-map = "multi-workspace"
skills = []
"créé" = 2026-11-30
maj = 2026-12-01
+++

## Objectif et périmètre

**Symptôme** : mdview sert une seule racine, fixée au lancement (`rootPath`/`realRoot`,
`internal/server/server.go`) ; changer de projet passe par `mdvue`, qui tue mdview
(`pkill -x mdview`) et le relance sur un autre répertoire. Le shell tient dans un `app.js` de
1275 lignes où chaque fonction nouvelle s'empile.

**But** : livrer en un seul Chantier les trois Éléments de `road-map/` — `decouper-app-js`,
`demon-et-hooks-session`, `multi-workspace` — tels que leurs sections « À faire » les décrivent :
un mdview permanent qui découvre les workspaces des sessions par hooks, les sert côte à côte sous
`/#/<ws>/<chemin>`, sur un shell découpé en modules ES.

**Critères de réussite** :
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

**Hors-périmètre** :
- Onglets côté serveur (`onglets-serveur`) : les onglets restent dans `localStorage`, avec une
  clé par workspace (dit).
- `moteur-nvim-treesitter`, `registres-et-lexique`, `diffs-git`, `journal-modifications-claude` :
  ni inclus ni empêchés (dit).
- Poser les liens dans `~/.claude` (unité systemd, hooks, `settings.json`, `OUTILLAGE.md`) : fait
  plus tard, dans une session de `~/.claude` (dit).
- Authentification du navigateur (dit).
- Persister les workspaces ajoutés à chaud au-delà d'un redémarrage du démon (dit).
- Le mode conversion `-c`/`-o` : supprimé, pas porté (dit).

**Signaux de dérive** :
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

**Élargissements** :
<OPTIONNEL motif: - {date: date} — {elargissement}>

## Étapes

- [x] 1. Découpage, socle — `internal/assets/{dom,state,theme,layout,tree}.js`, `internal/assets/app.js`, `internal/assets/assets.go` — vérif: `go test ./... && node --test internal/assets/tests/`, `node --check` par module, contrôle à la main
- [x] 2. Découpage, reste — `internal/assets/{tabs,tabdrag,page,palette,chantiers}.js`, `internal/assets/app.js`, `internal/assets/assets.go` — vérif: C1, `wc -l internal/assets/app.js` < 150, contrôle à la main (C2)
- [x] 3. Type workspace, à racine unique — `internal/server/{workspace.go,security.go,api.go,chantier.go,server.go}` — vérif: `go test ./...`
- [x] 4. Plusieurs workspaces fixes, URL préfixée — `internal/server/{workspaces.go,server.go,shell.go,security.go}`, `internal/renderer/renderer.go`, `main.go` — vérif: `go test ./...`
- [x] 5. Routes de lecture par workspace — `internal/server/{api.go,chantier.go,workspaces.go}` — vérif: `go test ./...`
- [x] 6. Shell multi-workspace — `internal/assets/{logic.mjs,app.js,tabs.js,tree.js,page.js,palette.js,chantiers.js,app.html}`, `internal/assets/tests/` — vérif: C1, contrôle à la main sur deux workspaces
- [x] 7. Hub par workspace, watchers paresseux — `internal/server/{hub.go,server.go}`, `internal/watcher/watcher.go`, `internal/assets/app.js` — vérif: `go test -race ./internal/...`, contrôle à la main
- [x] 8. Sessions — `internal/server/{sessions.go,workspaces.go,security.go,api.go}` — vérif: `go test -race ./...`
- [x] 9. CLI et démon — `main.go`, `main_test.go`, `internal/client/` — vérif: `go test ./...`, parcours C7 à la main
- [x] 10. Intégration — `extras/systemd/mdview.service`, `extras/claude-hooks/{mdview-hook.sh,settings.json}`, `extras/README.md` — vérif: `systemd-analyze --user verify extras/systemd/mdview.service`, hook sans démon → code 0
- [x] 11. Sélecteur complet — `internal/assets/{workspaces.js,app.css,app.html}`, `internal/server/workspaces.go` — vérif: C1, parcours C5 par `claude --settings extras/claude-hooks/settings.json`
- [x] 12. Chemins absolus — `extras/mdview-links.user.js`, `internal/assets/page.js` — vérif: C1, contrôle à la main (C6)
- [x] 13. Vérification d'ensemble et documentation — `README.md`, `~/.zshrc` — vérif: C1 à C11 rejoués, S1 et S4 contrôlés

## État courant

**Prochaine action** : audit de Clôture (`implementation-auditor`).

**Vérification** : `go test -race ./... && go vet ./... && test -z "$(gofmt -l .)" && node --test internal/assets/tests/`

**Dernier audit** : aac7604 — FAVORABLE — 2026-12-01

**Notes** : le Chantier vit dans le worktree `.claude/worktrees/demon-multi-workspace` ; la
copie principale reste sur `main`. Le shell est cassé aux Étapes 4 et 5, réparé à la 6.
`mdvue` et `mdstop` retirés de `~/.zshrc` à l'Étape 13, avec l'accord de l'utilisateur
(2026-12-01) ; hors du dépôt, ce retrait ne figure dans aucun commit.
`decouper-app-js` et `demon-et-hooks-session` sont à déplacer par `list-dir move` à la Clôture.
Contrôles à la main des Étapes 1, 2, 6, 7, 11 (C5) et 12 (C6, userscript 0.4.0) faits par l'utilisateur le 2026-12-01 :
conformes. `claude --settings <fichier>` charge bien les hooks (vérifié le 2026-12-01).
Référence de S4, relevée le 2026-12-01 : `git -C ~/.claude status --short` rend
`?? .claude/implementation/compaction-de-la-prose.brief.md`, et rien d'autre.

## Passation

**Écrite** : session 2, après AE9

**En cours** : rien.

**À savoir** :
- Tout se fait depuis le worktree `.claude/worktrees/demon-multi-workspace`. Dans la copie
  principale, `.claude/worktrees/` apparaît en non suivi ; n'y rien toucher dans ce Chantier.
- Contrôles à la main : l'utilisateur regarde par `localhost:8642` seulement. Un binaire de test
  (`mdview-e7`, construit dans le scratchpad de la session 2) y tourne encore à la place de son
  mdview habituel, arrêté avec son accord ; à arrêter (`kill $(pgrep -x mdview-e7)`) avant d'y
  lancer celui de l'Étape suivante. Le nouveau binaire se lance par `mdview serve -p 8642 <dir…>`.
- `pkill -f <motif>` tue aussi le shell de l'outil Bash (le motif figure dans sa ligne de
  commande) : arrêter un process par `pgrep -x <nom>`.
- `commit-chantier retouche` est refusé par le classifieur du mode auto : le tag de Retouche se
  déduit à la main (`git tag -l '<L>E<n>.*'`, et `<L>E<n+1>` absent).
- Le rapport d'audit `demon-multi-workspace.audit/01-285cc78.toml` (RÉSERVES : R1 critères non
  vérifiables, R2 note, R3 corrigée en AE4.1) reste non suivi jusqu'à l'aplatissement : chaque
  commit l'exclut par `git reset -q -- .claude/implementation/demon-multi-workspace.audit`.
- Étape 10 : le hook appelle `mdview hook start|end` (sort toujours en 0) ; `MDVIEW_PORT` choisit
  le port, défaut 8642. Que `claude --settings <fichier>` charge les hooks n'est pas vérifié :
  c'est le premier geste de la vérification de l'Étape 11.
- Étape 11 : `/api/workspaces` porte déjà `active` et `sessions` (nom, statut, tmux du bonus) ;
  l'ordre actifs puis inactifs, la branche et le Chantier en cours restent à faire. Le
  sélecteur minimal vit dans `app.js` (172 lignes) et passe dans `workspaces.js`. Les messages
  `{type:"workspaces"}` partent déjà à toutes les connexions ; le shell ne les écoute pas encore.
- Étape 12 : `wsForAbsolute` (`logic.mjs`) est prête et testée, encore inutilisée.

## Dettes écartées

<OPTIONNEL motif: - R{n: int} — {justificatif} — {date: date}>

## Journal de décisions

- **2026-11-30** — C2 et S2 ne portent que sur le découpage (Étapes 1 et 2) ; à l'Étape 6, les
  assertions de `hashToPath`/`pathToHash` suivent le format `/<ws>/<chemin>`. *Pourquoi* : le
  préfixe de workspace change le format d'URL qu'elles encodent. *Rejeté* : garder les anciennes
  fonctions à côté de nouvelles, du code mort.
- **2026-11-30** — C5 se vérifie par des sessions lancées avec
  `claude --settings extras/claude-hooks/settings.json`, et `mdview serve` à la main. *Pourquoi* :
  poser les hooks ou l'unité dans `~/.claude` est Hors-périmètre (S4). *Rejeté* : montage
  temporaire dans `~/.claude/settings.json` ; simulation seule.
- **2026-11-30** — Le Chantier se conduit dans un worktree. *Pourquoi* : la session tourne en
  arrière-plan et ne peut écrire dans la copie principale, où travaille une autre session.
  *Rejeté* : lever la garde d'isolement.
- **2026-12-01** — Jusqu'à leur Étape, les routes `/api` (5), le shell (6) et le watcher (7) ne
  servent que le premier workspace fixe, par `Server.primary()`. *Pourquoi* : l'Étape 4 ne porte
  que le routage des pages ; un watcher par workspace d'ici l'Étape 7 tomberait sous S8.
  *Rejeté* : un watcher permanent par workspace fixe.
- **2026-12-01** — Le shell garde la recherche et les chemins cités sous la racine du workspace :
  `palette.js` retire le préfixe des chemins de `/api/files`, `page.js` appelle `toServedPath`
  sur le chemin sans préfixe et préfixe le lien posé. *Pourquoi* : `toServedPath` et ses tests
  restent tels quels, et la recherche ne compte pas les lettres du workspace. *Rejeté* : passer
  le préfixe à `toServedPath`.
- **2026-12-01** — La lecture de `/proc/<pid>/stat` vit dans `internal/procfs`, partagée par le
  serveur (vie des sessions) et le client (pid de la session du hook). *Pourquoi* : une seule
  analyse du champ 2 et du champ 22. *Rejeté* : la dupliquer dans `internal/client`.
- **2026-12-01** — `settings.json` appelle `$HOME/.local/bin/mdview-hook.sh`, lien posé à côté du
  binaire. *Pourquoi* : un chemin hors de `~/.claude` sert à l'essai de l'Étape 11 sans toucher
  `~/.claude` (S4). *Rejeté* : `~/.claude/hooks/`, qui exigerait un lien dans `~/.claude`.
- **2026-12-01** — Le userscript essaie un chemin relatif sous la racine de chaque workspace actif,
  par `/api/resolve`, et relie au premier servi. *Pourquoi* : claude.ai ne dit pas le répertoire
  de la session. *Rejeté* : ne relier que les chemins absolus, qui perdrait les chemins relatifs.
