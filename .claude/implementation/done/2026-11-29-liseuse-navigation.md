+++
gabarit = "suivi"
slug = "liseuse-navigation"
titre = "Porter les trois entrées de road-map : chemins cliquables, onglets réordonnables, révélation d'un répertoire"
branche = "liseuse-navigation"
base = "main"
statut = "terminé"
session = 2
lettre = "A"
"modèle" = "opus"
plan = ".claude/implementation/done/2026-11-29-liseuse-navigation.plan.md"
brief = ".claude/implementation/done/2026-11-29-liseuse-navigation.brief.md"
audit = ".claude/implementation/done/2026-11-29-liseuse-navigation.audit"
road-map = "chemins-cliquables"
skills = []
"créé" = 2026-11-29
maj = 2026-11-29
+++

## Objectif et périmètre

**Symptôme** : les chemins écrits dans une page affichée par mdview — par exemple
`internal/assets/app.js` dans `.claude/implementation/todo/road-map/reveler-repertoire.md` — ne
s'ouvrent pas d'un clic ; l'ordre des onglets ne se choisit pas ; un répertoire ouvert par l'ancre
se déplie dans l'arbre sans que rien ne le montre, et un second clic sur lui ne fait rien.

**But** : livrer en un seul Chantier les trois entrées de `road-map/` — `chemins-cliquables`,
`onglets-reordonnables`, `reveler-repertoire` — telles que leurs sections « À faire » les décrivent.

**Critères de réussite** :
- **C1** — `go test ./... && go vet ./... && test -z "$(gofmt -l .)"` et
  `node --test internal/assets/tests/` passent ; chaque entrée ajoute les tests de son
  comportement pur.
- **C2** — Dans `.claude/implementation/todo/road-map/reveler-repertoire.md` affiché,
  `internal/assets/app.js` est un lien : clic → onglet courant, `Ctrl`+clic → onglet définitif ;
  `internal/assets/` révèle le répertoire dans l'arbre ; un chemin inexistant ou refusé reste du
  texte.
- **C3** — Les formes relatif-page, absolu, `~/` et `:ligne` résolvent vers le bon fichier (tests
  de la fonction de résolution) ; un chemin dans un bloc clôturé n'est jamais relié.
- **C4** — Les valeurs `plan` et `brief` du front matter d'un Suivi sont des liens.
- **C5** — Un onglet glissé change de place ; l'ordre survit à un rechargement
  (`serializeTabs`/`restoreTabs` testés).
- **C6** — Ouvrir `/#/internal/assets/` avec l'arbre masqué, et sur écran étroit, montre l'arbre ou
  le tiroir, sélectionne et fait clignoter la ligne, puis l'ancre revient à l'onglet actif ; un
  second clic sur le même répertoire refait la révélation.

**Hors-périmètre** :
- Ouvrir le `README.md` d'un répertoire révélé, ou lui donner un onglet de liste : écartés par
  l'entrée `reveler-repertoire`.
- Rendre cliquable un chemin qui ne mène à aucun fichier ni répertoire réel.
- Détecter les chemins dans les blocs de code clôturés : seuls le code en ligne et les valeurs du
  front matter sont lus.

**Signaux de dérive** :
- **S1** — La détection des chemins touche les blocs de code clôturés, ou relie un chemin sans le
  vérifier contre les fichiers servis (dit).
- **S2** — Un chemin relié contourne `resolve` ou la liste de refus
  (dépôt: `internal/server/security.go`).
- **S3** — Un nouveau modèle d'ouverture apparaît à côté de celui des liens de page (`openPath`,
  onglet courant / `Ctrl`+clic) au lieu de le réutiliser (dépôt: `internal/assets/app.js`).
- **S4** — La révélation d'un répertoire ouvre un onglet ou un `README.md`
  (dépôt: `.claude/implementation/todo/road-map/reveler-repertoire.md`).
- **S5** — Une dépendance JS ou Go nouvelle entre au dépôt (`go.mod`, `go.sum`, `package.json`,
  `node_modules`) (dit, Plan D6).

**Élargissements** :
- 2026-11-29 — Le clic sur un lien de page (lien Markdown ou chemin cité) ouvre en aperçu : l'onglet d'aperçu passe au lien, ou s'ouvre à côté de l'onglet courant ; `Ctrl`+clic reste un onglet définitif. Le README suit à l'Étape 6.
- 2026-11-29 — Un fichier absent (lien vers un fichier supprimé, ancre vers un chemin inexistant) ouvre une page 404 lisible, « Ce fichier n'existe pas. », au lieu du 404 brut ; seul changement Go du Chantier (`notFoundPage`, `internal/server/server.go`). Réponse à R3 de l'audit 01.

## Étapes

- [x] 1. Révélation d'un répertoire — `internal/assets/logic.mjs`, `internal/assets/app.js`, `internal/assets/app.css`, `internal/assets/tests/logic.test.mjs` — vérif: `node --test internal/assets/tests/` puis contrôle à la main de C6 (Plan, Étape 1)
- [x] 2. Réordonner les onglets : logique — `internal/assets/logic.mjs`, `internal/assets/tests/tabs.test.mjs` — vérif: `node --test internal/assets/tests/`
- [x] 3. Réordonner les onglets : barre — `internal/assets/app.js`, `internal/assets/app.css` — vérif: `node --check internal/assets/app.js` puis contrôle à la main de C5 (Plan, Étape 3)
- [x] 4. Chemins cliquables : résolution — `internal/assets/logic.mjs`, `internal/assets/tests/paths.test.mjs` — vérif: `node --test internal/assets/tests/`
- [x] 5. Chemins cliquables : pages — `internal/assets/app.js`, `internal/assets/app.css` — vérif: `node --check internal/assets/app.js` puis contrôle à la main de C2 et C4 (Plan, Étape 5)
- [x] 6. Documentation et vérification d'ensemble — `README.md` — vérif: vérification d'ensemble du Plan

## État courant

**Prochaine action** : aucune — Chantier clos après l'audit 02 (FAVORABLE).

**Vérification** : `go test ./... && go vet ./... && test -z "$(gofmt -l .)" && node --test internal/assets/tests/`

**Dernier audit** : 7cd8c10 — FAVORABLE — 2026-11-29

**Notes** : à la Clôture, `onglets-reordonnables` et `reveler-repertoire` sortent aussi vers `road-map-fait/` par `list-dir move` : le champ `road-map` ne porte que `chemins-cliquables` (décision du Brief).

## Passation

**Écrite** : session 1, après AE0

**En cours** : rien — l'Étape 1 n'a pas commencé.

**À savoir** :
- Au démarrage, `start()` remet déjà l'ancre (par `sync()`, avant `revealPath`) ; c'est
  `onHashChange` → `openPath` d'un répertoire qui la laisse à `#/<répertoire>/`. Le retour
  d'iframe `/x/ → /#/x/` passe par `onFrameLoad` (`location.pathname === "/"`).
- Seul un front matter TOML lisible donne la table `.frontmatter td` ; un YAML sort en bloc
  coloré (`pre`), donc sans lien (D4 l'exclut de fait).
- Un appel Bash réécrit par le hook `rtk` peut être refusé une première fois par le classifieur
  du mode auto : le relancer avec l'entrée exacte que le refus cite.

## Dettes écartées

- R1 — C6 contrôlé à la main par l'utilisateur dans le navigateur, arbre masqué, second clic et écran étroit compris — 2026-11-29

## Journal de décisions

- **2026-11-29** — Détection des chemins côté navigateur, dans le shell, contre `/api/files` ; un chemin reconnu devient un `<a href>` que `onLink` traite. *Pourquoi* : la liste des fichiers servis et le modèle d'ouverture y sont déjà. *Rejeté* : la vérification côté serveur au rendu (Plan, D1–D2).
- **2026-11-29** — Repli « relatif au projet de la page » ajouté aux formes du Brief, ordre racine → projet → page ; aucune dépendance nouvelle, glisser-déposer en événements pointeur (S5). *Pourquoi* : décisions de l'utilisateur pendant le Plan (D3, D6). *Rejeté* : l'API HTML5 de glisser-déposer, absente sur Chrome Android.
- **2026-11-29** — Au doigt, glisser un onglet demande de le tenir 400 ms ; à la souris, le seuil de 5 px suffit. *Pourquoi* : la barre défile horizontalement au doigt, un glissement immédiat la ferait défiler. *Rejeté* : le seuil seul au doigt (D6), qui vole le défilement de la barre.
- **2026-11-29** — Un clic sur un lien de page ouvre en mode « preview » d'`openTab`, pour tous les liens (un seul modèle, S3). *Pourquoi* : demande de l'utilisateur au contrôle de l'Étape 5 ; un onglet définitif n'est plus écrasé par un lien suivi. *Rejeté* : le mode « current » ; un modèle propre aux chemins cités.
- **2026-11-29** — Un chemin absent sert une page 404 en HTML, côté serveur, pour toute ouverture. *Pourquoi* : R3 de l'audit 01, un lien resté vers un fichier supprimé ; la réponse vaut aussi pour une ancre ou un onglet restauré. *Rejeté* : retirer les liens morts au rebalayage, qui ne couvre ni l'ancre ni les onglets.
