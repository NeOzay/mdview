+++
gabarit = "suivi"
slug = "mdview-pipeline"
titre = "Intégrer la liseuse MD mdview à la configuration du pipeline de Claude"
branche = "mdview-pipeline"
base = "main"
statut = "terminé"
session = 3
lettre = "A"
"modèle" = "opus"
plan = ".claude/implementation/done/2026-11-29-mdview-pipeline.plan.md"
brief = ".claude/implementation/done/2026-11-29-mdview-pipeline.brief.md"
audit = ".claude/implementation/done/2026-11-29-mdview-pipeline.audit"
skills = []
"créé" = 2026-11-29
maj = 2026-11-29
+++

## Objectif et périmètre

**Symptôme** : mdview n'affiche pas correctement les front matters TOML ; certains fichiers, comme
les TOML, sont téléchargés au lieu d'être ouverts ; on ne peut pas rechercher un fichier dans
l'espace de travail ; l'explorateur n'est pas celui d'un IDE ; et rien ne permet d'afficher
rapidement les fichiers du Chantier en cours (Brief, Plan, Suivi).

**But** : faire de mdview, lu au navigateur par tunnel SSH, la surface de lecture du pipeline v1 :
un explorateur de type IDE (arbre à droite, onglets, recherche par nom) qui rend correctement les
fichiers de la configuration et ouvre d'un geste ceux du Chantier en cours.

**Critères de réussite** :
- **C1** — `go test ./...` passe ; chaque lot ajoute les tests de son comportement.
- **C2** — Un en-tête `Host` étranger est refusé : `curl -s -o /dev/null -w '%{http_code}' -H 'Host: evil.example' http://localhost:8642/` rend un code 4xx.
- **C3** — `.credentials.json`, `.env*`, `*.key` et `*.pem` ne sont jamais servis : un `curl` sur chacun rend un code 4xx, quel que soit le chemin.
- **C4** — Le front matter TOML d'un Brief ou d'un Suivi s'affiche en bloc structuré distinct, non comme du texte ou un `+++`.
- **C5** — Un `.toml`, `.py` ou `.json` s'ouvre dans le navigateur, coloré, sans téléchargement ; `?raw` rend le brut en `text/plain`.
- **C6** — Page unique : arbre à droite, onglets conservés au rechargement, rechargement à chaud par onglet.
- **C7** — Sur écran étroit (Chrome Android), l'arbre passe en tiroir et la lecture reste confortable ; vérifié par l'utilisateur.
- **C8** — `Ctrl+P` trouve un fichier de la racine par fragment de nom, sans `.git`, `.venv`, `node_modules`.
- **C9** — Le panneau Chantier liste les Suivis `en-cours` ou `bloqué`, avec leurs liens Suivi, Brief, Plan et audit ; vérifié sur ce Chantier-ci.
- **C10** — `readlink ~/.local/bin/mdview` pointe vers `<dépôt>/bin/mdview` ; `mdvue` démarre comme avant.

**Hors-périmètre** :
- L'édition des fichiers : mdview reste une liseuse.
- La recherche dans le contenu des fichiers ; seule la recherche par nom est dans le périmètre.
- Tout élément propre au pipeline v2 (chemins fixes, `impl-list --chemins`, état des Étapes lu
  dans git).
- Les liens mdview dans les messages de Claude : aucune citation en v1 ; en v2, c'est l'outillage
  qui indiquera à Claude que mdview est disponible.
- La compatibilité avec l'amont (`NeOzay/mdview`, `jere-mie/mdview`) : le fork en est détaché.
- Un démarrage automatique ou un service permanent : le serveur se lance à la main.
- Plusieurs racines servies par une même instance.

**Signaux de dérive** :
- **S1** — Le diff ajoute une route qui écrit sur le disque (`POST`, `PUT`, `DELETE`) : c'est de l'édition. (dit)
- **S2** — Le serveur lit le contenu des fichiers pour une recherche : c'est de la recherche dans le contenu. (dit)
- **S3** — Le code lit une convention de la v2 : chemins fixes au lieu des champs du Suivi, `impl-list --chemins`. (dit)
- **S4** — Le Go appelle une commande Python ou de `~/.claude/bin` pour le panneau Chantier. (dit)
- **S5** — Le serveur écoute par défaut ailleurs que sur `127.0.0.1`, ou une route échappe au contrôle du `Host` ou à la liste de refus. (dit)
- **S6** — Un service, un démarrage automatique ou un fichier hors du dépôt apparaît, hors le lien de `~/.local/bin` et la fonction `mdvue`. (dit)

**Élargissements** :
- 2026-11-29 — L'arbre se masque (bouton, `Ctrl+B`), passe à gauche ou à droite et se redimensionne à la souris ; la disposition se garde dans `localStorage` (demande de l'utilisateur au test de l'Étape 6).

## Étapes

- [x] 1. Garde de sécurité — `internal/server/security.go`, `internal/server/server.go`, `internal/server/security_test.go` — vérif: `go test ./...` puis `SRV` et `curl -H 'Host: evil.example'` → 421 (Plan, Étape 1)
- [x] 2. Front matter — `internal/renderer/frontmatter.go`, `internal/renderer/renderer.go`, `internal/assets/templates/page.html`, `go.mod` — vérif: `go test ./...` puis `curl` du Brief contient `class="frontmatter"` (Plan, Étape 2)
- [x] 3. Fichiers texte et `?raw` — `internal/renderer/code.go`, `internal/server/server.go` — vérif: `go test ./...` puis `curl -sI go.mod` en `text/html`, `?raw` en `text/plain` (Plan, Étape 3)
- [x] 4. Rechargement ciblé — `internal/server/hub.go`, `internal/watcher/watcher.go`, `internal/renderer/renderer.go`, `internal/server/server.go` — vérif: `go test ./...`
- [x] 5. API arbre et fichiers — `internal/server/api.go`, `internal/server/api_test.go` — vérif: `go test ./...` puis `/api/files` sur `~/.claude` sans `.credentials.json` (Plan, Étape 5, resserrée)
- [x] 6. Shell : arbre à droite et contenu — `internal/assets/app.{html,js,css}`, `internal/assets/logic.mjs`, `internal/assets/assets.go`, `internal/server/server.go` — vérif: `go test ./... && node --test internal/assets/tests/` puis `/` contient `id="tree"` ; test manuel Firefox
- [x] 7. Intégration des pages (barre masquée et thème propagé : faits à l'Étape 6) — `internal/server/server.go`, `internal/assets/templates/page.html`, `internal/assets/app.js` — vérif: `go test ./...`, `index.html` retiré, `/internal/` → 301 (Plan, Étape 7)
- [x] 8. Onglets — `internal/assets/logic.mjs`, `internal/assets/app.js`, `internal/assets/app.css`, `internal/assets/tests/tabs.test.mjs` — vérif: `go test ./... && node --test internal/assets/tests/` ; test manuel
- [x] 9. Écran étroit — `internal/assets/app.css`, `internal/assets/app.js` — vérif: `node --check internal/assets/app.js && node --test internal/assets/tests/` ; test manuel Chrome Android
- [x] 10. Recherche `Ctrl+P` — `internal/assets/logic.mjs`, `internal/assets/app.js`, `internal/assets/app.css`, `internal/assets/tests/search.test.mjs` — vérif: `node --test internal/assets/tests/` ; test manuel Firefox
- [x] 11. Panneau Chantier — `internal/server/chantier.go`, `internal/server/chantier_test.go`, `internal/assets/app.js`, `internal/assets/app.css` — vérif: `go test ./...` puis `/api/chantiers` contient `mdview-pipeline` ; test manuel
- [x] 12. Construction, lien et documentation — `.gitignore`, `version.txt`, `README.md`, lien `~/.local/bin/mdview` — vérif: `readlink ~/.local/bin/mdview` = `bin/mdview`, `mdview -v` = `0.2.0`, `zsh -ic 'mdvue . && mdstop'`

## État courant

**Prochaine action** : aplatissement sur `main` (Clôture) : audit 02 favorable, R3 et R4 versées au registre de dette.

**Vérification** : la vérification d'ensemble du Plan (`go test ./... && go vet ./... && node --test internal/assets/tests/`, puis les `curl` de C2 et C3)

**Dernier audit** : 116d075 — FAVORABLE — 2026-11-29

**Notes** : `package.json`, bundler ou `node_modules` dans le diff est traité comme un Signal de dérive (Plan, D5).
Le `STOP` du Plan (`pkill -f 'bin/mdview -p 8699'`) tue aussi le shell qui le lance : arrêter le
serveur par le PID que donne `ss -ltnp`. `bin/` n'est ignoré qu'à l'Étape 12 : le retirer avant
chaque commit. Audit intermédiaire refusé après AE3 (diff ~1 885 lignes) : ne le reproposer
que si le diff double.

## Passation

**Écrite** : session 2, après AE12

**En cours** : rien. Les 12 Étapes sont `[x]` ; reste l'audit de Clôture (Phase 5).

**À savoir** :
- Le hook `rtk` réécrit les appels Bash ; en mode auto, un appel réécrit est d'abord refusé, et
  passe quand on renvoie exactement la commande réécrite que cite le refus.
- Go local 1.27.4, `go.mod` en 1.26.2 ; `node` et `gofmt` sous `/home/linuxbrew/.linuxbrew/bin`.
- `~/.local/bin/mdview` est un lien vers `bin/mdview` ; l'ancien binaire 0.1.3 est supprimé, avec
  l'accord de l'utilisateur. `go build -o bin/mdview .` met à jour la commande.
- Aucun serveur ne tourne : la vérification de l'Étape 12 a fini par `mdstop`. Pour un test
  manuel, `mdvue ~/projects/mdview` (port 8642, tunnel de l'utilisateur).
- `essai.md`, à la racine, est un fichier de test de l'utilisateur, jamais commité : le laisser
  hors des commits.
- Le Plan diverge du réel en trois points, consignés au journal : la vérification de l'Étape 5
  (`.credentials.json`), le test de recherche (`mdvbrf`), le contrôle S1 (sans
  `mermaid.min.js`). L'audit doit lire le journal avant de juger ces écarts.
- L'Élargissement (arbre masquable, côté, largeur) et le modèle d'onglets à la VS Code sont des
  demandes de l'utilisateur pendant les tests manuels, non des dérives.
- Audit intermédiaire refusé après AE3 ; le diff de la branche compte environ 5 700 lignes changées.

## Dettes écartées

<OPTIONNEL motif: - R{n: int} — {justificatif} — {date: date}>

## Journal de décisions

- **2026-11-29** — La liste de refus s'applique à chaque segment du chemin, demandé comme cible : un répertoire `.env*` cache tout son contenu ; `mdview` refuse aussi de démarrer sur un tel chemin, tel quel ou après résolution des liens (R2 de l'audit 01, Retouche AE12.1). *Pourquoi* : C3 dit « quel que soit le chemin », et en mode fichier `mdview <racine>/.env` servait le fichier. *Rejeté* : le nom de base seul (D1), qui servait `.env.d/x.md` ; écarter R2.
- **2026-11-29** — Le garde refuse déjà toute méthode hors `GET` et `HEAD` (405), dès l'Étape 1. *Pourquoi* : D1 veut un seul garde, D7 lui confie cette règle. *Rejeté* : l'ajouter à l'Étape 5.
- **2026-11-29** — Hors texte, un fichier est servi sous le type de son extension (`application/octet-stream` à défaut), avec `nosniff`, et un SVG avec `Content-Security-Policy: sandbox`. *Pourquoi* : `http.ServeFile` devinait le type, et un SVG ouvert seul exécute ses scripts dans l'origine. *Rejeté* : garder `http.ServeFile` pour les images et PDF.
- **2026-11-29** — Une création, une suppression ou un renommage diffuse `change` pour le chemin, puis `tree`. *Pourquoi* : un éditeur qui enregistre par renommage ne produit pas d'écriture, et la page ouverte doit se recharger. *Rejeté* : `tree` seul sur ces événements (D4).
- **2026-11-29** — La vérification de l'Étape 5 cherche `.credentials.json`, non `credentials`. *Pourquoi* : `~/.claude/plugins/` porte deux fichiers légitimes dont le nom contient `credentials`. *Rejeté* : la vérification du Plan, qui échoue sans défaut du code.
- **2026-11-29** — L'arbre et `/api/files` taisent aussi les liens dont la cible sort de la racine. *Pourquoi* : `resolve` les rend en 404 ; les lister mènerait à un fichier absent. *Rejeté* : n'écarter que la liste de refus.
- **2026-11-29** — Barre de la page masquée en iframe et thème propagé, avancés de l'Étape 7 à l'Étape 6. *Pourquoi* : deux boutons de thème au test manuel. *Rejeté* : attendre l'Étape 7.
- **2026-11-29** — Élargissement : arbre masquable, côté au choix et largeur réglable (160 à 900 px), gardés sous `mdview-layout`. *Pourquoi* : demande de l'utilisateur. *Rejeté* : arbre fixé à droite (C6).
- **2026-11-29** — Onglets à la VS Code : clic dans l'arbre en aperçu (italique, remplacé au clic suivant), double-clic définitif ; lien de page dans l'onglet courant, `Ctrl`+clic en onglet définitif. *Pourquoi* : demande de l'utilisateur au test de l'Étape 8. *Rejeté* : un onglet par clic, et le clic du milieu sur les liens, que Firefox capte.
- **2026-11-29** — Recherche par sous-séquence dans l'ordre, plusieurs mots séparés par une espace en n'importe quel ordre ; le test du Plan devient `mdvbrf` et `brf mdv`. *Pourquoi* : dans `mdview-pipeline.brief.md`, `mdv` précède `brf`, et `brfmdv` ne peut correspondre à aucune sous-séquence. *Rejeté* : une correspondance sans ordre, qui noierait les résultats.
- **2026-11-29** — Le contrôle S1 de la vérification d'ensemble exclut `internal/assets/mermaid.min.js`. *Pourquoi* : la bibliothèque embarquée contient `.append(` et des chaînes de méthodes sans rapport avec une route. *Rejeté* : la commande du Plan telle quelle, qui ne peut pas rendre vide.
- **2026-11-29** — C7 vérifié par l'utilisateur sur Chrome Android : le tiroir est testé et fonctionne (R1 de l'audit 01). *Pourquoi* : la coche de l'Étape 9 n'en gardait aucune trace écrite. *Rejeté* : laisser C7 sans preuve.
- **2026-11-29** — R3 de l'audit 01 (`Ctrl+P` ignore les répertoires liés) part au registre de dette à la Clôture. *Pourquoi* : choix de l'utilisateur, aucun cas réel. *Rejeté* : la corriger dans ce Chantier.
