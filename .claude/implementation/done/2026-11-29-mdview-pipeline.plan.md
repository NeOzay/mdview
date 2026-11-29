# Plan — mdview-pipeline

Brief : `.claude/implementation/mdview-pipeline.brief.md` (validé).

## Relecture

```
VERDICT : NON CONFORME
CRITÈRES :
C1 « go test ./... passe ; chaque lot ajoute les tests de son comportement » → Étapes 1 à 6 et 10, vérification d'ensemble ; NON SERVI en partie : les Étapes 7, 8, 9 n'ajoutent aucun test (node --check et tests manuels seulement)
C2 « Un en-tête Host étranger est refusé » → Étape 1, vérification d'ensemble
C3 « .credentials.json, .env*, *.key et *.pem ne sont jamais servis […] quel que soit le chemin » → Étapes 1 et 5 ; servi en partie : D1 réduit .env* à « .env et .env.* » (.envrc, .env_local restent servis)
C4 « Le front matter TOML d'un Brief ou d'un Suivi s'affiche en bloc structuré distinct » → Étape 2
C5 « Un .toml, .py ou .json s'ouvre dans le navigateur, coloré, sans téléchargement ; ?raw rend le brut en text/plain » → Étape 3
C6 « Page unique : arbre à droite, onglets conservés au rechargement, rechargement à chaud par onglet » → Étapes 4, 6, 7
C7 « Sur écran étroit (Chrome Android), l'arbre passe en tiroir […] vérifié par l'utilisateur » → Étape 8
C8 « Ctrl+P trouve un fichier de la racine par fragment de nom, sans .git, .venv, node_modules » → Étapes 5, 9
C9 « Le panneau Chantier liste les Suivis en-cours ou bloqué, avec leurs liens Suivi, Brief, Plan et audit ; vérifié sur ce Chantier-ci » → Étape 10
C10 « readlink ~/.local/bin/mdview pointe vers <dépôt>/bin/mdview ; mdvue démarre comme avant » → Étape 11 ; aucune vérification de « mdvue démarre comme avant » (voir Q4)
HORS-PÉRIMÈTRE : RESPECTÉ
DÉRIVE : aucun
INCERTITUDES :
Portée du panneau Chantier → D9, Étape 10 (racine + un niveau, décision utilisateur 2026-11-29)
Framework front / chaîne de build JS comme Signal de dérive → D5 (oui, traité comme signal pendant le Chantier)
MODÈLE : opus → SOUTENU — onze Étapes dont cinq d'interface JavaScript vérifiées à la main, plus une garde de sécurité transverse ; le doute penche vers Opus
QUALITÉ :
Q1 — D1 contredit la décision du Brief sur la liste de refus : « .env et .env.* » au lieu de « .env* ». La vérification d'ensemble ne teste aucun nom comme .envrc.
Q2 — C1 : les Étapes 7 et 9 (onglets, palette/score de recherche) n'ont que node --check (syntaxe) et des tests manuels ; aucun test de comportement automatisé. L'Étape 8 se défend par C7 (vérifié par l'utilisateur).
Q3 — D7 dit « aucune autre méthode [que GET] n'est admise », mais la vérification de l'Étape 3 utilise curl -sI (HEAD). Si le garde n'admet que GET strictement, la vérif de l'Étape 3 échoue.
Q4 — C10 « mdvue démarre comme avant » : la vérification de l'Étape 11 n'exécute pas mdvue ; seule la mention des tests manuels « par mdvue » le couvre, implicitement.
Q5 — SRV attend 1 s fixe ; le commentaire de mdvue dit que mdview « est lent sur un gros répertoire » (jusqu'à 5 s). L'Étape 5 lance SRV sur ~/.claude avec watcher récursif : la vérif risque d'échouer par délai. En outre listenWithFallback (server.go l.355) bascule silencieusement sur un autre port si 8699 est pris, et les curl visent alors une autre instance ou rien.
Q6 — Le relevé de référence « 4 tests serveur, renderer et main_test.go » est inexact ou ambigu : le dépôt compte 4 tests serveur, 6 renderer et 2 dans main_test.go (12).
Q7 — Le contrôle DÉRIVE-D5 (`git diff --name-only main`) ne voit pas les fichiers non suivis ; un node_modules ou package.json non ajouté passerait inaperçu.
Q8 — L'Étape 6 est la plus chargée (shell, arbre paresseux, iframe, redirection des répertoires, barre masquée, propagation du thème, retrait d'index.html) : risque de dépasser un tour d'exécution.
Q9 — La vérification de l'Étape 10 (grep mdview-pipeline sur /api/chantiers) suppose qu'un Suivi .claude/implementation/mdview-pipeline.md existe en statut en-cours ; il n'existe pas encore dans le dépôt (vraisemblablement créé au démarrage du Chantier).
Q10 — D1 n'admet un Host qu'au port réel d'écoute ; si le tunnel Termux/PC redirige un port local différent de 8642, le garde rend 421. Cohérent avec la contrainte « port 8642 » du Brief, mais fragile.
```

Corrigés sans arbitrage, défauts de rédaction :

- **Q3** : D7 admet `GET` et `HEAD`.
- **Q4** : l'Étape 12 lance `mdvue` et `mdstop` dans un zsh interactif.
- **Q5** : `SRV` attend jusqu'à 5 s que le port 8699 écoute, et échoue si ce port était déjà
  pris (`ss` avant le lancement).
- **Q6** : la référence est de 12 tests (4 serveur, 6 renderer, 2 `main_test.go`).
- **Q7** : le contrôle D5 lit aussi les fichiers non suivis (`git status --porcelain -uall`).
- **Q9** : le Suivi `.claude/implementation/mdview-pipeline.md` est posé, au statut `en-cours`, à
  la création du Chantier, avant l'Étape 1 ; la vérification de l'Étape 11 le trouve.

Q1 — Réponse de l'utilisateur (2026-11-29) : aligner sur le Brief. Tout nom qui commence par
`.env` est refusé, `.envrc` compris ; la vérification d'ensemble teste `.envrc`. Écrit en D1.

Q2 — Réponse de l'utilisateur (2026-11-29) : tests `node:test`. La logique pure du shell
(score de recherche, liste d'onglets, résolution des liens) vit dans un module testé par
`node --test`, sans dépendance ni `package.json` ; l'affichage reste vérifié à la main. Écrit en
D5 et aux Étapes 8 et 10.

Q8 — Réponse de l'utilisateur (2026-11-29) : découper l'Étape 6 en deux (Étapes 6 et 7). Douze
Étapes en tout.

Q10 — Réponse de l'utilisateur (2026-11-29) : le garde vérifie le nom seul, quel que soit le
port. Écrit en D1.

## Contexte

mdview sert un répertoire au navigateur, par tunnel SSH sur le port 8642, lancé à la main par
`mdvue`. Le front matter TOML s'y affiche comme du texte, les `.toml` sont téléchargés
(`http.ServeFile`, `internal/server/server.go`), chaque répertoire est une page à part
(`renderDirectoryIndex`), et rien ne trouve un fichier par son nom ni n'ouvre les fichiers du
Chantier en cours. Le serveur sert aussi `~/.claude/.credentials.json` et ne vérifie pas l'en-tête
`Host` ; le WebSocket accepte toute origine (`CheckOrigin` rend `true`).

Ce Chantier en fait une liseuse de type IDE pour le pipeline v1 : sécurité d'abord, puis rendu des
fichiers, puis une page unique (onglets, arbre à droite, recherche par nom, panneau Chantier).

Rappel du Brief :

- **Critères** : C1 `go test ./...` ; C2 `Host` étranger refusé ; C3 fichiers secrets jamais
  servis ; C4 front matter TOML en bloc structuré ; C5 fichiers texte ouverts, `?raw` en
  `text/plain` ; C6 page unique, arbre à droite, onglets conservés, rechargement par onglet ; C7
  tiroir sur écran étroit, vérifié par l'utilisateur ; C8 `Ctrl+P` par fragment de nom ; C9
  panneau Chantier ; C10 lien `~/.local/bin/mdview` vers `bin/mdview`.
- **Hors-périmètre** : édition ; recherche dans le contenu ; v2 ; liens mdview dans les messages
  de Claude ; compatibilité amont ; service permanent ; plusieurs racines.
- **Signaux** : S1 route qui écrit ; S2 lecture du contenu pour une recherche ; S3 convention v2 ;
  S4 appel Python ou `~/.claude/bin` ; S5 écoute hors `127.0.0.1` ou route qui échappe aux
  contrôles ; S6 service ou fichier hors dépôt.
- **Incertitudes** : (1) portée du panneau Chantier — tranchée, D9 ; (2) framework front comme
  Signal de dérive — tranchée, D5.

Référence avant travaux, à relever au début de l'Étape 1 : `go test ./...` → 12 tests (4
serveur, 6 renderer, 2 `main_test.go`).

## Décisions

**D1 — Un seul garde, en tête du routeur.** `internal/server/security.go` enveloppe le `mux` :
toute requête, WebSocket compris, passe par lui, et aucune route ne s'enregistre hors de lui (S5).
- `Host` admis : `localhost`, `127.0.0.1`, `[::1]`, et la valeur de `-H`, quel que soit le port
  (Q10) : la défense contre le DNS rebinding porte sur le nom. Sinon `421 Misdirected Request`.
- WebSocket : `CheckOrigin` exige une origine absente, ou dont le nom est un `Host` admis.
- Liste de refus, sur le nom de base : `.credentials.json`, `.env*` (tout nom qui commence par
  `.env`, `.envrc` compris, Q1), `*.key`, `*.pem`.
  Un chemin refusé rend `404`, comme un fichier absent, et n'apparaît ni dans l'arbre, ni dans la
  recherche, ni dans le panneau.
- Liens symboliques : le chemin est résolu (`filepath.EvalSymlinks`) ; une cible hors de la racine
  rend `404`, et la liste de refus s'applique aussi au nom de la cible. Les liens internes de
  `~/.claude/bin` vers `skills/` restent servis.
- Une seule fonction, `s.resolve(urlPath) (string, error)`, porte `resolvePath`, la résolution des
  liens et la liste de refus ; tous les handlers et toutes les API passent par elle.

**D2 — Front matter.** `internal/renderer/frontmatter.go` détache, en tête de fichier, un bloc
`+++ … +++` (TOML) ou `--- … ---` (YAML, archives antérieures aux semences). Le TOML se décode
par `github.com/BurntSushi/toml` et s'affiche en tableau `clé | valeur`, dans l'ordre du fichier
(`toml.MetaData.Keys()`), au-dessus du corps, repliable (`<details open>`). Une valeur qui est un
Marqueur (`<À REMPLIR…>`, `<OPTIONNEL…>`) s'affiche en badge. Un TOML illisible, et tout YAML,
s'affichent en bloc de code coloré par chroma, sans décodage. La même fonction de décodage sert
au panneau Chantier (D9). `-c` (conversion) en profite aussi.

**D3 — Fichiers texte.** Un fichier non Markdown est texte si son extension est connue de chroma
(`lexers.Match`) ou si ses 8 premiers Ko sont de l'UTF-8 valide sans octet nul. Il se rend dans la
même page que le Markdown, en bloc de code coloré (lexer par nom de fichier, repli `plaintext`),
jusqu'à 2 Mo ; au-delà, un lien vers le brut. `?raw` sert le fichier en
`text/plain; charset=utf-8`, avec `X-Content-Type-Options: nosniff`, y compris les `.html` : rien
de servi ne s'exécute dans l'origine de mdview. Images et PDF restent servis par
`http.ServeFile`.

**D4 — Rechargement ciblé.** Le watcher passe déjà le chemin modifié (`onChange(eventPath)`). Le
hub diffuse désormais du JSON : `{"type":"change","path":"/<chemin relatif>"}`, et
`{"type":"tree"}` sur une création, une suppression ou un renommage. Une page ne se recharge que
si `path` est le sien ; le shell rafraîchit l'arbre et la liste de recherche sur `tree`. Le
watcher ignore `.git`, `.venv` et `node_modules`, qu'il ne surveille plus.

**D5 — Pas de framework ni de chaîne de build JavaScript.** Le shell est en HTML, CSS et
JavaScript sans dépendance, embarqués par `go:embed` comme `page.html` aujourd'hui, et servis sous
le préfixe réservé `/_mdview/`. La logique pure — score de recherche, liste d'onglets et sa
persistance, résolution d'un lien relatif — vit dans `internal/assets/logic.mjs`, module ES sans
accès au DOM, importé par `app.js` et testé par `node --test internal/assets/tests/` (Q2), sans
`package.json`. Un
`package.json`, un bundler ou un `node_modules` dans le diff est traité comme un Signal de dérive
pendant ce Chantier, au même titre que S1 à S6 : il rendrait le code dépendant d'un outillage que
l'utilisateur ne maintient pas.

**D6 — Page unique, un `<iframe>` par onglet.** `GET /` rend le shell (`internal/assets/app.html`,
`app.js`, `app.css`). Chaque onglet est un `<iframe>` qui charge la page existante du fichier
(`/<chemin>`) : liens relatifs, images, Mermaid et rechargement marchent sans réécriture. Une page
chargée dans une iframe masque sa barre d'outils ; le thème se règle dans le shell et se propage
aux iframes (même origine). L'onglet actif se lit dans l'URL (`/#/<chemin>`) ; la liste des
onglets se garde dans `localStorage`. Un clic sur un lien interne d'une page ouvre le fichier dans
l'onglet courant ; `Ctrl`+clic ou clic du milieu, dans un nouvel onglet. Une URL de répertoire
(`/x/`) renvoie vers `/#/x/`, qui déplie l'arbre ; `index.html` et `renderDirectoryIndex`
disparaissent. Le mode fichier (`mdview fichier.md`) garde sa page seule.

**D7 — API en lecture seule.** Toutes en `GET`, toutes derrière D1 ; le garde n'admet que `GET`
et `HEAD`, `405` sinon (S1) :
- `/api/tree?path=/x/` — les entrées d'un répertoire, dossiers d'abord ; l'arbre se charge
  répertoire par répertoire, au dépliage.
- `/api/files` — la liste plate des chemins de fichiers de la racine, sans `.git`, `.venv`,
  `node_modules` ni fichiers refusés, plafonnée à 50 000 ; elle ne lit que des noms (S2).
- `/api/chantiers` — D9.

**D8 — Recherche par nom, côté navigateur.** Le shell charge `/api/files` au démarrage et à chaque
`tree`. `Ctrl+P`, ou un bouton loupe sur téléphone, ouvre une palette : correspondance par
sous-séquence sur le chemin, meilleur score au nom de fichier, 50 résultats, flèches et Entrée.

**D9 — Panneau Chantier, Suivi v1 seulement.** `/api/chantiers` cherche
`<racine>/.claude/implementation/*.md` et `<racine>/*/.claude/implementation/*.md` (décision de
l'utilisateur, 2026-11-29), sans `*.brief.md`, `*.audit.md`, `*.plan.md` — le même filtre
qu'`impl-list`, réécrit en Go, sans l'appeler (S4). Il décode le front matter (D2) et retient les
Suivis dont `statut` vaut `en-cours` ou `bloqué`. Il rend `slug`, `titre`, `statut` et quatre
liens : le Suivi, puis `brief`, `plan`, `audit`, lus dans le front matter et résolus depuis le
répertoire qui porte `.claude/` (S3 : aucun chemin deviné). `audit` désigne un répertoire : le
lien ouvre son dernier rapport par ordre de nom. Un champ absent ou un fichier introuvable rend un
lien grisé. Le panneau se tient en haut de la colonne de droite, au-dessus de l'arbre, repliable.

**D10 — Construction et lien.** `go build -o bin/mdview .` ; `/bin/` entre au `.gitignore`.
`~/.local/bin/mdview`, aujourd'hui un binaire de 21 Mo du 2026-09-29, devient
`ln -sfn <dépôt>/bin/mdview ~/.local/bin/mdview`. On remplace l'ancien binaire seulement après
accord de l'utilisateur à l'Étape 12. `mdvue` ne change pas. `version.txt` passe à `0.2.0`.

**D11 — Écran étroit.** En dessous de 768 px, la colonne de droite devient un tiroir ouvert par un
bouton de la barre d'onglets et refermé à l'ouverture d'un fichier ; la barre d'onglets défile
horizontalement.

## Fichiers critiques

| Fichier | Rôle |
|---|---|
| `internal/server/server.go` | routes, `resolvePath`, handlers ; reçoit D1, D3, D6 |
| `internal/server/security.go` | neuf : garde `Host`, origine, liste de refus, `resolve` (D1) |
| `internal/server/api.go` | neuf : `/api/tree`, `/api/files` (D7) |
| `internal/server/chantier.go` | neuf : `/api/chantiers` (D9) |
| `internal/server/hub.go` | messages JSON (D4) |
| `internal/watcher/watcher.go` | exclusions de répertoires (D4) |
| `internal/renderer/renderer.go` | `Render`, script de rechargement (D4) |
| `internal/renderer/frontmatter.go` | neuf : détacher, décoder, rendre (D2) |
| `internal/renderer/code.go` | neuf : rendu des fichiers texte (D3) |
| `internal/assets/templates/page.html` | barre masquée en iframe, bloc front matter (D2, D6) |
| `internal/assets/app.{html,js,css}`, `assets.go` | neufs : shell (D6, D8, D9, D11) |
| `internal/assets/logic.mjs`, `internal/assets/tests/*.test.mjs` | neufs : logique pure du shell et ses tests (D5) |
| `go.mod`, `.gitignore`, `version.txt`, `README.md` | dépendance TOML, `/bin/`, version, usage |

## Étapes

Chaque Étape : code et tests Go dans le même tour, `gofmt -l .` vide, `go vet ./...` propre.
`GT` = `go test ./...`. `SRV` lance le binaire sur une racine de test :

```bash
SRV() {
  ss -ltn | grep -q ':8699 ' && { echo "port 8699 déjà pris" >&2; return 1; }
  go build -o bin/mdview . && (bin/mdview -p 8699 "${1:-.}" >/dev/null 2>&1 &)
  for i in {1..50}; do ss -ltn | grep -q ':8699 ' && return 0; sleep 0.1; done; return 1
}
STOP() { pkill -f 'bin/mdview -p 8699'; }
```

1. **Garde de sécurité** (D1 ; C2, C3) — `security.go`, `server.go` ; `security_test.go` par
   `httptest` : `Host` étranger → 421 ; `localhost:<port>` → 200 ; origine WebSocket étrangère
   refusée ; chaque nom refusé → 404, à la racine et en sous-répertoire ; lien vers une cible hors
   racine → 404 ; lien interne servi. — vérif : `GT && SRV && test "$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: evil.example' http://localhost:8699/)" = 421; STOP`
2. **Front matter** (D2 ; C4) — `frontmatter.go`, `renderer.go`, `page.html`, `go.mod` ;
   `frontmatter_test.go` : TOML rendu en tableau dans l'ordre du fichier, Marqueur en badge, TOML
   invalide en bloc de code, YAML en bloc de code, fichier sans front matter inchangé, aucun `+++`
   dans le HTML rendu. — vérif : `GT && SRV && curl -s localhost:8699/.claude/implementation/mdview-pipeline.brief.md | grep -q 'class="frontmatter"'; STOP`
3. **Fichiers texte et `?raw`** (D3 ; C5) — `code.go`, `server.go` ; tests : `.toml`, `.py`,
   `.json` rendus en `text/html` avec classes chroma ; extension inconnue en UTF-8 rendue en
   texte ; binaire servi tel quel ; `?raw` en `text/plain` avec `nosniff`, `.html` compris ;
   plafond de 2 Mo. — vérif : `GT && SRV && curl -sI localhost:8699/go.mod | grep -qi 'text/html' && curl -sI 'localhost:8699/go.mod?raw' | grep -qi 'text/plain'; STOP`
4. **Rechargement ciblé** (D4) — `hub.go`, `watcher.go`, `renderer.go`, `server.go` ; tests :
   message `change` porte le chemin relatif, `tree` sur création et suppression, `.git` non
   surveillé ; le script ne recharge que sur son chemin (test du HTML produit). — vérif : `GT`
5. **API arbre et fichiers** (D7) — `api.go` ; tests : `/api/tree` ordonné, sans fichiers
   refusés ; `/api/files` sans `.git`, `.venv`, `node_modules` ni refusés, plafond respecté ;
   `POST` → 405 sur toutes les routes, `HEAD` admis. — vérif : `GT && SRV ~/.claude && curl -s localhost:8699/api/files | grep -c credentials | grep -qx 0; STOP`
6. **Shell : arbre à droite et contenu** (D6) — `app.html`, `app.js`, `app.css`, `logic.mjs`,
   `assets.go`, `server.go` ; `/` rend le shell ; `/_mdview/` sert ses fichiers ; arbre paresseux
   à droite ; un fichier s'ouvre dans une iframe ; `/#/<chemin>` au chargement. Tests Go : `/`
   contient le shell, `/_mdview/app.js` servi en JavaScript ; `logic.test.mjs` : résolution d'un
   lien relatif depuis un chemin de page. — vérif : `GT && node --test internal/assets/tests/ && SRV && curl -s localhost:8699/ | grep -q 'id="tree"'; STOP` ; test manuel sur Firefox.
7. **Intégration des pages** (D6) — `server.go`, `page.html`, `app.js` : répertoires redirigés,
   `index.html` et `renderDirectoryIndex` retirés, barre masquée en iframe, thème propagé.
   Tests : `/x/` → 301 vers `/#/x/` ; le mode fichier garde sa page seule. — vérif : `GT && test -z "$(git ls-files internal/assets/templates/index.html)" && SRV && test "$(curl -s -o /dev/null -w '%{http_code}' localhost:8699/internal/)" = 301; STOP`
8. **Onglets** (D6 ; C6) — `logic.mjs`, `app.js`, `app.css` : barre d'onglets, fermeture,
   persistance `localStorage`, onglet actif dans l'URL, liens internes interceptés (courant,
   `Ctrl`+clic, clic du milieu), rechargement par onglet. `tabs.test.mjs` : ouvrir un onglet déjà
   ouvert l'active sans doublon ; fermer l'actif active le voisin ; sérialisation et restauration.
   — vérif : `GT && node --test internal/assets/tests/` ; test manuel : trois onglets ouverts,
   rechargement de la page, onglets restaurés ; modifier un fichier ouvert ne recharge que son
   onglet.
9. **Écran étroit** (D11 ; C7) — `app.css`, `app.js` : tiroir, bouton, barre défilante. — vérif :
   `node --check internal/assets/app.js && node --test internal/assets/tests/` ; test manuel de
   l'utilisateur sur Chrome Android.
10. **Recherche `Ctrl+P`** (D8 ; C8) — `logic.mjs`, `app.js`, `app.css` : palette, score, clavier,
    bouton loupe, rafraîchie sur `tree`. `search.test.mjs` : `brfmdv` trouve
    `.claude/implementation/mdview-pipeline.brief.md` ; le nom de fichier l'emporte sur le
    chemin ; 50 résultats au plus ; requête vide → aucun résultat. — vérif : `node --test internal/assets/tests/` ;
    test manuel : `Ctrl+P` sur Firefox.
11. **Panneau Chantier** (D9 ; C9) — `chantier.go`, `app.js`, `app.css` ; `chantier_test.go` sur
    une arborescence temporaire : Suivi `en-cours` et `bloqué` retenus, `terminé` écarté, annexes
    ignorées, un niveau de sous-répertoire trouvé, deux exclus, liens résolus, dernier rapport
    d'audit, champ absent → lien vide. — vérif : `GT && SRV && curl -s localhost:8699/api/chantiers | grep -q mdview-pipeline; STOP` ; test manuel : le panneau ouvre le Suivi, le Brief et le Plan de ce Chantier.
12. **Construction, lien et documentation** (D10 ; C10) — `.gitignore`, `version.txt`,
    `README.md` (usage, interface, sécurité, construction) ; après accord de l'utilisateur,
    `ln -sfn "$PWD/bin/mdview" ~/.local/bin/mdview`. — vérif : `go build -o bin/mdview . && test "$(readlink ~/.local/bin/mdview)" = "$PWD/bin/mdview" && git check-ignore -q bin/mdview && mdview -v | grep -qx 0.2.0 && zsh -ic 'mdvue . && mdstop'`

## Vérification d'ensemble

```bash
cd ~/projects/mdview
go test ./... && go vet ./... && test -z "$(gofmt -l .)" && node --test internal/assets/tests/   # C1
{ git diff --name-only main; git status --porcelain -uall; } | grep -E 'package\.json|node_modules' && echo DÉRIVE-D5
grep -rnE 'Methods?\(|"(POST|PUT|DELETE)"|os\.(WriteFile|Create|Remove)' internal | grep -v _test   # S1 : rien hors conversion
grep -rn 'exec\.Command' internal && echo DÉRIVE-S4                                # S4
T=$(mktemp -d); touch "$T/.credentials.json" "$T/.env" "$T/.env.local" "$T/.envrc" "$T/a.key" "$T/b.pem"
mkdir "$T/sub" && cp "$T/.env" "$T/sub/"; ln -s /etc/hostname "$T/dehors"
go build -o bin/mdview . && (bin/mdview -p 8699 "$T" >/dev/null 2>&1 &) && sleep 2
for f in .credentials.json .env .env.local .envrc a.key b.pem sub/.env dehors; do              # C3, D1
  c=$(curl -s -o /dev/null -w '%{http_code}' "localhost:8699/$f?raw"); [ "$c" = 404 ] || echo "SERVI $f $c"
done
curl -s -o /dev/null -w '%{http_code}\n' -H 'Host: evil.example' localhost:8699/        # C2 : 421
pkill -f 'bin/mdview -p 8699'
readlink ~/.local/bin/mdview                                                       # C10
```

Tests manuels de l'utilisateur, par `mdvue` et le tunnel : C4 et C5 sur un Brief et un
`contract.toml` ; C6 et C9 sur Firefox ; C7 sur Chrome Android ; C8 sur les deux.

## Modèle

**opus** — douze Étapes dont cinq d'interface JavaScript en partie vérifiées à la main, dans un langage que
l'utilisateur ne relit pas, et une garde de sécurité qui doit tenir sur toutes les routes : une
erreur y passe inaperçue, et dans le doute, Opus.
