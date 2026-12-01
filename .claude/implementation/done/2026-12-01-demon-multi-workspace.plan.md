# Plan — demon-multi-workspace

Brief : `.claude/implementation/demon-multi-workspace.brief.md` (validé).

## Relecture

```
VERDICT : NON CONFORME
CRITÈRES :
C1 — go test/vet/gofmt et node --test passent → Étapes 2, 6, 10, 11, 12 et Vérification d'ensemble
C2 — app.js point d'entrée de modules ES embarqués, tests JS sans assertion changée, comportement identique → Étapes 1, 2 (voir Q1)
C3 — POST /api/workspaces : sans en-tête refusé, Host étranger 421, avec en-tête enregistre → Étape 7 (guard et routes posés par D5)
C4 — deux sessions d'un dépôt = un workspace, un worktree = un second, ws stable après redémarrage → Étapes 3 (D3, stabilité) et 7
C5 — session tuée par kill -9 → workspace inactif, grisé, en fin de liste ; « oublier » le retire → Étapes 7 (tests) et 10 (interface ; vérification en cause, voir HORS-PÉRIMÈTRE)
C6 — /#/<ws>/<chemin> ouvre le fichier, chemin absolu → plus long préfixe, hors racine refusé → Étapes 4, 6, 11
C7 — mdview <chemin> avec démon / démon arrêté → message et code non nul ; commandes de pilotage → Étape 8
C8 — watcher actif seulement pour un workspace regardé → Étape 5
C9 — démarre et enregistre sans ~/.claude/sessions/ (HOME vide) → Étape 7
C10 — extras/ contient l'unité systemd --user (127.0.0.1:8642) et les scripts de hooks → Étape 9 (8642 par défaut via Étape 8, D9)
C11 — onglets du localStorage sous une clé par workspace → Étape 6 (D12)
HORS-PÉRIMÈTRE : ENTAMÉ — la vérification de l'Étape 10 (« deux sessions Claude Code avec les hooks posés à la main ») et le parcours C5 de la Vérification d'ensemble exigent de poser les hooks dans ~/.claude (settings.json), ce que le Brief reporte à une session de ~/.claude. Le reste est respecté : ~/.zshrc (Étape 12) est une décision du Brief.
DÉRIVE : aucun déclenché par le texte du plan ; S4 approché par le montage des hooks de l'Étape 10 (même constat que ci-dessus)
INCERTITUDES : « Comment mdview <chemin> et les commandes de pilotage trouvent le démon » → tranchée par D9 (port fixe 8642, -p ou MDVIEW_PORT, sans fichier d'état), réalisée à l'Étape 8
MODÈLE : opus → SOUTENU — 12 Étapes au seuil, une part d'interface vérifiée à la main, nombreux points délicats (sécurité, /proc, watchers) ; « au moindre doute, Opus »
QUALITÉ :
Q1 — L'Étape 6 rend hashToPath/pathToHash « préfixés ». Ces deux fonctions sont testées dans internal/assets/tests/logic.test.mjs, dont les assertions changeront donc. S2 ne vise que les Étapes de découpage, mais C2 dit sans restriction « les tests JS existants passent sans que leurs assertions changent ». À faire trancher par l'utilisateur : soit C2 ne porte que sur le découpage, soit les assertions existantes restent intactes.
Q2 — L'Étape 12 vérifie S4 par `git diff --name-only <L>E0 | grep -c '^\.\./'`. git diff ne liste jamais de chemin hors du dépôt : cette commande rend toujours 0 et ne prouve rien.
Q3 — L'Étape 4 cumule registre de fixes, routage /<ws>/, redirection par Referer, routes en lecture, /api/resolve, retrait du mode fichier unique et renderer.go, sur huit fichiers. Elle risque de ne pas tenir en un seul tour d'exécution.
Q4 — De la fin de l'Étape 4 à l'Étape 6, le shell ne suit plus (« Le shell ne suit qu'à l'Étape 6 ») : l'Étape 5 n'a aucune vérification à la main possible, et l'application est cassée sur deux Étapes.
Q5 — L'Étape 4 retire le mode fichier unique : TestFileModeRootStillRendersFile (shell_test.go) disparaît ou change. Le plan ne le dit pas ; c'est cohérent avec D10, mais pas écrit.
Q6 — Le port par défaut passe de 8080 (main.go:24, defaultServerPort) à 8642. D9 le décide, mais l'Étape 8 ne nomme pas ce changement ni ne le vérifie explicitement.
Q7 — extras/README.md et extras/systemd/, extras/claude-hooks/ n'existent pas encore. L'Étape 9 ne les marque pas « (nouveau) », contrairement à internal/client/ et workspaces.js : seulement une imprécision.
```

Corrigés sans arbitrage, défauts de rédaction :

- **Q2** : la vérification de S4 à l'Étape 12 se fait sur `~/.claude` lui-même
  (`git -C ~/.claude status --short` identique avant et après le Chantier).
- **Q5** : l'Étape 4 dit que `TestFileModeRootStillRendersFile` est retiré avec le mode fichier
  unique.
- **Q6** : l'Étape 8 nomme le passage de `defaultServerPort` de 8080 à 8642 et le vérifie.
- **Q7** : les fichiers et répertoires nouveaux de l'Étape 9 sont marqués « (nouveau) ».

HORS-PÉRIMÈTRE — Réponse de l'utilisateur (2026-11-30) : les sessions de test se lancent par
`claude --settings extras/claude-hooks/settings.json` ; rien n'est écrit dans `~/.claude`. Si
l'option ne charge pas les hooks, l'Étape s'arrête et le dit. Étape 11 et Vérification
d'ensemble corrigées ; l'unité systemd n'y est plus liée non plus, `mdview serve` est lancé à la
main.

Q1 — Réponse de l'utilisateur (2026-11-30) : C2 et S2 ne portent que sur le découpage (Étapes 1
et 2) ; à l'Étape 6, les assertions de `hashToPath`/`pathToHash` suivent le nouveau format d'URL.

Q3, Q4 — Réponse de l'utilisateur (2026-11-30) : découper et rapprocher. L'ancienne Étape 4 se
partage en 4 (routage) et 5 (routes de lecture) ; le shell suit en 6, le hub passe en 7. Le shell
n'est cassé qu'aux Étapes 4 et 5. Treize Étapes ; les numéros cités ci-dessus par la relecture sont
ceux de l'ancien découpage.

## Contexte

Trois Éléments de `road-map/` en un Chantier : `decouper-app-js`, `multi-workspace`,
`demon-et-hooks-session` (ordre décidé au Brief : découpage, registre, démon). Aujourd'hui une
racine unique (`rootPath`/`realRoot`, `internal/server/server.go`) que `resolve`
(`internal/server/security.go`), `chantier.go`, le hub et le watcher supposent ; un watcher
récursif posé au démarrage sur tout l'arbre ; un `app.js` de 1275 lignes en douze blocs dont seuls
`tabs` et `currentPath` sont partagés.

Rappels du Brief : C1 à C11 ; signaux S1 à S9 ; hors-périmètre — onglets côté serveur, liens dans
`~/.claude`, authentification, persistance des workspaces ajoutés, mode `-c`/`-o`, les Éléments
`moteur-nvim-treesitter`, `registres-et-lexique`, `diffs-git`, `journal-modifications-claude`.
Champ `road-map` du Suivi : `multi-workspace` ; `decouper-app-js` et `demon-et-hooks-session` sont
déplacés par `list-dir move` à la Clôture.

## Modèle

**Opus** — treize Étapes, une incertitude du Brief tranchée ici seulement (D9), et une part
d'interface vérifiée à la main (sélecteur, découpage) où « au moindre doute, Opus » s'applique.

## Décisions

- **D1 — Modules à plat, liste d'embarquement explicite.** Les modules vont dans
  `internal/assets/` à côté d'`app.js` ; `//go:embed` les nomme un à un (un motif `*.js`
  embarquerait `mermaid.min.js`). `handleShellFile` (`internal/server/shell.go`), qui refuse tout
  nom avec `/`, ne change pas. Aucun effet de bord au niveau module : chaque module exporte un
  `init*()`, `app.js` les appelle dans l'ordre actuel du chargement, puis la garde
  `window.self === window.top` avant `start()`. `app.js` garde un import de `./logic.mjs`
  (`shell_test.go:44`). La logique pure reste dans `logic.mjs`, seule testée par `node --test`.
- **D2 — Découpage** (cartographie de l'Étape 0) : `dom.js` (éléments, `icons`, `setIcon`,
  `isShortcut`), `state.js` (`state.tabs`, `state.currentPath`, `frames`), `theme.js`,
  `layout.js` (`layout` et `drawerOpen` privés ; `showTreeForReveal()` remplace l'écriture de
  `revealDir` dans la disposition), `tree.js`, `tabs.js`, `tabdrag.js`, `page.js` (`servedFiles`
  privés derrière `setServedFiles`), `palette.js`, `chantiers.js` ; `app.js` garde le `keydown`
  global, `hashchange`, `connect` et `start`.
- **D3 — Identifiant de workspace** : `<nom>-<h>`, `<nom>` le nom du répertoire racine réduit à
  `[a-z0-9._-]`, `<h>` les 6 premiers hex du SHA-256 de la racine réelle (`EvalSymlinks`). Stable
  d'un démarrage à l'autre, sans état sur disque (S5).
- **D4 — Une URL serveur par workspace : `/<ws>/<chemin>`**, l'ancre en miroir `/#/<ws>/<chemin>`.
  Le client traite le préfixe comme un premier segment : arbre enraciné en `/<ws>/`, onglets,
  liens et messages du hub portent le chemin complet. `api`, `ws`, `_mdview` ne peuvent être un
  `ws` (D3 impose `-<h>`). Un premier segment inconnu dont le `Referer` est sous `/<ws>/` est
  redirigé vers `/<ws>/<chemin>` : un lien ou une image `/x.png` absolus-racine d'une page
  restent justes. Un chemin passe toujours par `workspace.resolve` (S7).
- **D5 — Routes.** `GET /api/workspaces` (version, port, liste) ; `GET /api/tree?path=/<ws>/…` ;
  `GET /api/files?ws=<ws>` (chemins préfixés) ; `GET /api/chantiers?ws=<ws>` ;
  `GET /api/resolve?path=<absolu>` → `{ws, url}` du workspace de plus long préfixe, 404 sinon ;
  `POST /api/workspaces` avec `action` ∈ `session-start`, `session-end`, `add`, `forget`.
  `guard` n'admet une méthode autre que GET/HEAD que pour `POST /api/workspaces` portant
  `X-Mdview: 1`, après le contrôle de `Host` (S3). Un `fetch` du shell pose l'en-tête lui-même ;
  une page d'une autre origine ne le peut pas sans préflight CORS, que rien n'accorde.
- **D6 — Registre** (`internal/server/workspaces.go`) : trois sortes — `fixe` (argument de
  `serve`, jamais inactif, sans « oublier »), `session`, `ajouté` (`add`, actif jusqu'à « oublier »
  ou au redémarrage). Un `session-start` dont le `cwd` n'est sous aucune racine git est ignoré
  (décision utilisateur, 2026-11-30). Racine git : premier ancêtre du `cwd` qui porte `.git`,
  répertoire ou fichier — un worktree a donc la sienne ; sans appel à `git`. Un `add` sous la
  racine d'un workspace connu n'ajoute rien et rend l'URL dans celui-ci (décision utilisateur,
  2026-11-30). Tout changement diffuse `{type:"workspaces"}` à toutes les connexions.
- **D7 — Vie d'une session.** Le hook envoie `session_id`, `cwd`, le pid de la session et son
  `starttime` (`/proc/<pid>/stat`, champ 22). Le pid est le premier ancêtre du hook qui n'est pas
  un shell (`sh`, `bash`, `zsh`, `dash`, `fish`). Toutes les 10 s, le registre tient une session
  pour morte si `/proc/<pid>` manque ou si son `starttime` diffère (pid réutilisé) ; sans session
  vivante, un workspace `session` devient inactif, grisé et en fin de liste. `session-end` retire
  la session tout de suite.
- **D8 — Bonus `~/.claude/sessions/<pid>.json`** : lu à l'affichage seulement, champs `name`,
  `status`, `tmux` ; fichier absent, illisible ou de forme inattendue → champs vides, rien
  d'autre (S6). Aucun autre fichier de ce répertoire n'est lu (il contient des `.key`).
- **D9 — La CLI trouve le démon par son port** (incertitude du Brief) : 8642 par défaut, `-p` ou
  `MDVIEW_PORT`, pour le démon comme pour le client, sur `127.0.0.1`. Pas de fichier d'état.
  Le démon échoue si le port est pris : `listenWithFallback` disparaît (S9). Le client
  s'assure que la réponse vient de mdview (`GET /api/workspaces`, champ `version`).
- **D10 — CLI.** `mdview serve [-p port] [dir…]` : le démon, répertoires fixes. `mdview [chemin]`
  (défaut `.`) : `add` au démon, affiche l'URL ; sans démon, message « aucun démon mdview sur
  127.0.0.1:<port> » et code 1 (Brief). Un fichier s'ouvre dans le workspace de son répertoire.
  `mdview status` : port et workspaces. `mdview forget <ws|chemin>`.
  `mdview hook start|end` : lit le JSON du hook sur stdin, poste au démon, délai 1 s, **sort
  toujours en 0** — un démon absent ne gêne jamais une session. `-c`, `-o` supprimés ; `-H`
  aussi (le démon n'écoute que sur `127.0.0.1`, S3).
- **D11 — Watchers paresseux.** Le hub range chaque connexion sous le `ws` de `/ws?ws=<ws>`
  (shell comme pages en iframe : `ReloadEndpoint` porte le `ws`). Première connexion d'un
  workspace → son watcher démarre ; dernière fermée → il s'arrête après 30 s de grâce (un
  rechargement ne le relance pas). `change`/`tree` ne partent qu'aux connexions de leur
  workspace (S8).
- **D12 — Client.** Le workspace courant est le premier segment de l'ancre ; `/` sans ancre →
  dernier workspace vu (`localStorage`), sinon le premier actif. Onglets : clé
  `mdview-tabs:<ws>` (C11) ; changer de workspace recharge l'arbre, les onglets, la liste des
  fichiers, le panneau Chantier et la connexion WebSocket. Disposition, thème et panneau restent
  globaux.

## Étapes

0. **Cartographie** — faite pendant le Plan (blocs, état partagé, ordre de chargement) ; elle
   fonde D1 et D2. Pas d'Étape au Suivi.
1. **Découpage, socle** — `internal/assets/{dom,state,theme,layout,tree}.js`, `app.js`,
   `assets.go`.
   - Blocs A à D sortis selon D2 ; `app.js` les importe et appelle leurs `init*()`.
   - Relevé de `git -C ~/.claude status --short`, noté au Suivi (référence de S4).
   - vérif : `go test ./... && node --test internal/assets/tests/` ; `node --check` sur chaque
     module ; à la main : thème, `Ctrl+B`, tiroir étroit, poignée, arbre, révélation d'un
     répertoire.
2. **Découpage, reste** — `internal/assets/{tabs,tabdrag,page,palette,chantiers}.js`, `app.js`,
   `assets.go`.
   - Blocs E à J sortis ; `app.js` ne garde que D2. Aucune assertion de test modifiée (S2).
   - vérif : C1 ; `wc -l internal/assets/app.js` < 150 ; à la main (C2) : onglets (aperçu,
     définitif, glisser, rechargement), `Ctrl+P`, chemins cliquables, panneau Chantier,
     rechargement à chaud.
3. **Type `workspace`, à racine unique** — `internal/server/{workspace.go,security.go,api.go,
   chantier.go,server.go}`.
   - `resolve`, `urlFor`, `projectDirs`, la liste des fichiers passent en méthodes d'un
     `workspace{id, root, realRoot}` ; le serveur en tient un seul. Comportement constant.
   - Tests : identifiant (D3) stable, nom réduit, deux racines → deux `ws`.
   - vérif : `go test ./...` (tests existants inchangés).
4. **Plusieurs workspaces fixes, URL préfixée** — `internal/server/{workspaces.go (nouveau),
   server.go,shell.go,security.go}`, `internal/renderer/renderer.go`, `main.go`.
   - Registre de fixes (D6), routage `/<ws>/<chemin>` et redirection par `Referer` (D4),
     `ReloadEndpoint`/`ReloadPath` préfixés ; mode fichier unique retiré, et avec lui
     `TestFileModeRootStillRendersFile` (`internal/server/shell_test.go`). `main.go` accepte
     plusieurs répertoires.
   - Tests : chemin hors de son workspace refusé, lien symbolique vers un autre workspace refusé,
     redirection `Referer`, `ws` inconnu → 404.
   - vérif : `go test ./...`. Le shell est cassé jusqu'à l'Étape 6 (décision utilisateur,
     2026-11-30).
5. **Routes de lecture par workspace** — `internal/server/{api.go,chantier.go,workspaces.go}`.
   - `GET /api/workspaces`, `/api/tree` sur un chemin préfixé, `/api/files?ws=` (chemins
     préfixés), `/api/chantiers?ws=`, `GET /api/resolve?path=` (D5).
   - Tests : plus long préfixe (racines imbriquées), chemin absolu hors de tout workspace → 404,
     `/api/files?ws=` préfixé, `ws` absent ou inconnu → 404.
   - vérif : `go test ./...`.
6. **Shell multi-workspace** — `internal/assets/{logic.mjs,app.js,tabs.js,tree.js,page.js,
   palette.js,chantiers.js}`, `internal/assets/tests/`, `app.html`.
   - D12 ; sélecteur minimal (liste de `/api/workspaces`, choix → `/#/<ws>/`).
   - Pures, testées : `splitWsPath`, `wsRoot`, `tabsKey(ws)`, `hashToPath`/`pathToHash`
     préfixés, `wsForAbsolute(roots, abs)` (plus long préfixe). Les assertions de
     `hashToPath`/`pathToHash` suivent le nouveau format d'URL : C2 et S2 ne portent que sur les
     Étapes 1 et 2 (décision utilisateur, 2026-11-30), à noter au Suivi.
   - vérif : C1 ; à la main : `mdview serve` sur deux répertoires, passer de l'un à l'autre,
     onglets distincts, recharger → même workspace, même onglets.
7. **Hub par workspace, watchers paresseux** — `internal/server/hub.go`,
   `internal/watcher/watcher.go`, `server.go`, `internal/assets/app.js`.
   - D11 ; `Close` d'un watcher idempotent ; le shell ouvre `/ws?ws=<ws>` et se reconnecte au
     changement de workspace.
   - Tests (C8) : aucun watcher sans connexion ; une connexion le démarre ; fermée, il s'arrête
     après la grâce (grâce réduite en test) ; un `change` ne va qu'aux connexions de son `ws`.
   - vérif : `go test -race ./internal/...` ; à la main : un fichier modifié recharge sa page
     dans son workspace, pas dans l'autre.
8. **Sessions** — `internal/server/{workspaces.go,security.go,api.go}`,
   `internal/server/sessions.go`.
   - `POST /api/workspaces` (D5, D6), racine git, hors git ignoré, vie par pid (D7, `/proc`
     injectable en test), bonus D8.
   - Tests (C3, C4, C5, C9) : sans `X-Mdview` → 403 ; `Host` étranger → 421 ; deux sessions d'un
     dépôt → un `ws` ; un worktree → un second ; pid mort ou `starttime` changé → inactif ;
     `forget` ; `session-start` avec `HOME` vide et sans `sessions/`.
   - vérif : `go test -race ./...`.
9. **CLI et démon** — `main.go`, `main_test.go`, `internal/client/` (nouveau), `version.txt`.
   - D9, D10 ; `listenWithFallback` retiré ; `defaultServerPort` passe de 8080 à 8642 ;
     recherche du pid de session par `/proc`, testée sur un faux arbre.
   - vérif : `go test ./...` (dont un test du port par défaut 8642) ; à la main (C7) : `mdview serve` puis `mdview docs/`,
     `mdview status`, `mdview forget <ws>` ; démon arrêté → message et `echo $?` = 1 ;
     `mdview serve` sur un port pris → échec.
10. **Intégration** — `extras/systemd/mdview.service` (nouveau),
   `extras/claude-hooks/mdview-hook.sh` (nouveau), `extras/claude-hooks/settings.json` (nouveau,
   extrait à fusionner), `extras/README.md` (nouveau).
   - Unité `systemd --user` : `ExecStart=%h/.local/bin/mdview serve`, `127.0.0.1:8642`,
     `Restart=on-failure`. Script : `exec mdview hook "$1"`, jamais bloquant. Le README dit les
     liens à poser depuis `~/.claude` ; rien n'y est écrit (S4).
   - vérif : `systemd-analyze --user verify extras/systemd/mdview.service` ;
     `echo '{"session_id":"x","cwd":"'$PWD'"}' | extras/claude-hooks/mdview-hook.sh start`
     sans démon → code 0 (C10).
11. **Sélecteur complet** — `internal/assets/{workspaces.js (nouveau),app.css,app.html}`,
    `internal/server/workspaces.go`.
    - Par workspace : nom, sessions (nom et statut si bonus), branche (lue dans `HEAD`, worktree
      compris), Chantier en cours (premier Suivi ouvert, via `chantier.go`) ; inactifs grisés en
      fin de liste avec « oublier » (POST, `X-Mdview`) ; mise à jour sur `{type:"workspaces"}`.
    - Tests Go : branche d'un dépôt et d'un worktree ; ordre actifs puis inactifs.
    - vérif : C1 ; à la main (C5) : `mdview serve` lancé à la main ; deux sessions de test
      lancées par `claude --settings extras/claude-hooks/settings.json`, qui ne pose les hooks que
      pour elles, rien dans `~/.claude` (décision utilisateur, 2026-11-30) ; si l'option ne charge
      pas les hooks, l'Étape s'arrête et le dit ; `kill -9` de l'une → grisé en ≤ 10 s ;
      « oublier » → retiré.
12. **Chemins absolus** — `extras/mdview-links.user.js`, `internal/assets/page.js`.
    - Userscript : `/api/resolve` (résultats mis en cache), plus de lecture de `.side-name`.
      Pages : un chemin absolu d'un autre workspace se relie après `/api/resolve`, jamais sans
      (C6).
    - vérif : C1 ; à la main : un chemin absolu cité sur claude.ai et dans une page s'ouvre dans
      le bon workspace.
13. **Vérification d'ensemble et documentation** — `README.md`, `~/.zshrc`.
    - README : démon, CLI, URL ; `mdvue` et `mdstop` retirés de `~/.zshrc` (Brief), après accord
      de l'utilisateur au moment de l'Étape.
    - vérif : C1 à C11 rejoués ; S1 : `git diff --stat <L>E0 -- '*package.json'` vide ;
      S4 : `git -C ~/.claude status --short` identique à son relevé de l'Étape 1.

## Vérification d'ensemble

`go test -race ./... && go vet ./... && test -z "$(gofmt -l .)" && node --test
internal/assets/tests/` ; puis, `mdview serve` lancé à la main (l'unité n'est liée que plus tard,
depuis `~/.claude`) et sessions de test par `claude --settings extras/claude-hooks/settings.json`,
le parcours C3 à C7 et C11 dans un navigateur au travers du tunnel.
