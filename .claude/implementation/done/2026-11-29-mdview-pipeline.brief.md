+++
gabarit = "brief"
slug = "mdview-pipeline"
titre = "Intégrer la liseuse MD mdview à la configuration du pipeline de Claude"
statut = "validé"
"créé" = 2026-11-28
+++

## Intention

**Symptôme** : mdview n'affiche pas correctement les front matters TOML ; certains fichiers, comme
les TOML, sont téléchargés au lieu d'être ouverts ; on ne peut pas rechercher un fichier dans
l'espace de travail ; l'explorateur n'est pas celui d'un IDE ; et rien ne permet d'afficher
rapidement les fichiers du Chantier en cours (Brief, Plan, Suivi).

**But** : faire de mdview, lu au navigateur par tunnel SSH, la surface de lecture du pipeline v1 :
un explorateur de type IDE (arbre à droite, onglets, recherche par nom) qui rend correctement les
fichiers de la configuration et ouvre d'un geste ceux du Chantier en cours.

## Critères de réussite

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

## Hors-périmètre

- L'édition des fichiers : mdview reste une liseuse.
- La recherche dans le contenu des fichiers ; seule la recherche par nom est dans le périmètre.
- Tout élément propre au pipeline v2 (chemins fixes, `impl-list --chemins`, état des Étapes lu
  dans git).
- Les liens mdview dans les messages de Claude : aucune citation en v1 ; en v2, c'est l'outillage
  qui indiquera à Claude que mdview est disponible.
- La compatibilité avec l'amont (`NeOzay/mdview`, `jere-mie/mdview`) : le fork en est détaché.
- Un démarrage automatique ou un service permanent : le serveur se lance à la main.
- Plusieurs racines servies par une même instance.

## Signaux de dérive

- **S1** — Le diff ajoute une route qui écrit sur le disque (`POST`, `PUT`, `DELETE`) : c'est de l'édition. (dit)
- **S2** — Le serveur lit le contenu des fichiers pour une recherche : c'est de la recherche dans le contenu. (dit)
- **S3** — Le code lit une convention de la v2 : chemins fixes au lieu des champs du Suivi, `impl-list --chemins`. (dit)
- **S4** — Le Go appelle une commande Python ou de `~/.claude/bin` pour le panneau Chantier. (dit)
- **S5** — Le serveur écoute par défaut ailleurs que sur `127.0.0.1`, ou une route échappe au contrôle du `Host` ou à la liste de refus. (dit)
- **S6** — Un service, un démarrage automatique ou un fichier hors du dépôt apparaît, hors le lien de `~/.local/bin` et la fonction `mdvue`. (dit)

## Contraintes connues de l'utilisateur

- **Existant** : l'utilisateur n'a aucune connaissance de Go ; le code doit rester lisible et
  maintenable par Claude, sans que l'utilisateur ait à le lire. (dit)
- **Existant** : lecture au navigateur par tunnel SSH, Firefox sur PC et Chrome sur Android (tunnel
  par Termux), port 8642. (dit, dépôt: `~/.zshrc`, fonction `mdvue`)
- **Existant** : le serveur se lance à la main par la fonction `mdvue`, dans l'espace de travail.
  (dit)
- **Existant** : mdview sert tout fichier, dont `~/.claude/.credentials.json`, et ne vérifie pas
  l'en-tête `Host`. (dépôt: `~/.zshrc`, commentaire de `mdvue` ; `internal/server/server.go`)
- **Décision** : le pipeline ciblé est la v1 ; la v2 est en discussion, seuls ses éléments
  compatibles avec la v1 sont en cours d'implémentation. (dit)
- **Décision** : le panneau Chantier lit le front matter TOML du Suivi v1 (`statut`, `brief`,
  `plan`, `audit`) ; pas de commande Python intermédiaire. (dit)
- **Décision** : projet personnel, détaché de l'amont ; le code existant se réécrit librement.
  (dit)
- **Décision** : `~/.local/bin/mdview` deviendra un lien symbolique vers le binaire construit.
  (dit)
- **Existant** : le watcher surveille récursivement toute la racine servie. (dépôt:
  `internal/watcher/watcher.go`, `addRecursive`)
- **Décision** : une seule racine, le répertoire où l'on lance `mdvue` ; pas de multi-racines.
  (dit)
- **Décision** : le binaire se construit dans `bin/` du dépôt, ignoré par git ; Claude le
  reconstruit. (dit)
- **Décision** : mdview refuse de servir `.credentials.json`, `.env*`, `*.key` et `*.pem`, quelle
  que soit la racine. (dit)

## Incertitudes à lever en plan

- Le panneau Chantier lit-il seulement `<racine>/.claude/implementation/`, ou aussi ceux des
  sous-répertoires quand la racine contient plusieurs projets ?
- Un framework front ou une chaîne de build JavaScript (`package.json`, bundler) doit-il devenir un
  Signal de dérive ? Le plan juge de sa pertinence au regard de la contrainte « maintenable sans
  que l'utilisateur lise le code ». (dit)
