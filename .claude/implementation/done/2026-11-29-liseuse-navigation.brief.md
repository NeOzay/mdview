+++
gabarit = "brief"
slug = "liseuse-navigation"
titre = "Porter les trois entrées de road-map : chemins cliquables, onglets réordonnables, révélation d'un répertoire"
statut = "validé"
"créé" = 2026-11-29
+++

## Intention

**Symptôme** : les chemins écrits dans une page affichée par mdview — par exemple
`internal/assets/app.js` dans `.claude/implementation/todo/road-map/reveler-repertoire.md` — ne
s'ouvrent pas d'un clic ; l'ordre des onglets ne se choisit pas ; un répertoire ouvert par l'ancre
se déplie dans l'arbre sans que rien ne le montre, et un second clic sur lui ne fait rien.

**But** : livrer en un seul Chantier les trois entrées de `road-map/` — `chemins-cliquables`,
`onglets-reordonnables`, `reveler-repertoire` — telles que leurs sections « À faire » les décrivent.

## Critères de réussite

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

## Hors-périmètre

- Ouvrir le `README.md` d'un répertoire révélé, ou lui donner un onglet de liste : écartés par
  l'entrée `reveler-repertoire`.
- Rendre cliquable un chemin qui ne mène à aucun fichier ni répertoire réel.
- Détecter les chemins dans les blocs de code clôturés : seuls le code en ligne et les valeurs du
  front matter sont lus.

## Signaux de dérive

- **S1** — La détection des chemins touche les blocs de code clôturés, ou relie un chemin sans le
  vérifier contre les fichiers servis (dit).
- **S2** — Un chemin relié contourne `resolve` ou la liste de refus
  (dépôt: `internal/server/security.go`).
- **S3** — Un nouveau modèle d'ouverture apparaît à côté de celui des liens de page (`openPath`,
  onglet courant / `Ctrl`+clic) au lieu de le réutiliser (dépôt: `internal/assets/app.js`).
- **S4** — La révélation d'un répertoire ouvre un onglet ou un `README.md`
  (dépôt: `.claude/implementation/todo/road-map/reveler-repertoire.md`).

## Contraintes connues de l'utilisateur

- **Décision** : un seul Chantier porte les trois entrées de road-map (dit).
- **Décision** : seuls les chemins menant à un fichier réel deviennent cliquables (dit) ; un
  répertoire réel l'est aussi, et son clic le révèle dans l'arbre comme le fait l'ancre (dit).
- **Décision** : formes reconnues — relatif à la racine, relatif à la page affichée, absolu ou en
  `~/` sous la racine servie ; un suffixe `:ligne` ou `:ligne:colonne` est ignoré (dit).
- **Décision** : le champ `road-map` porte `chemins-cliquables` ; `onglets-reordonnables` et
  `reveler-repertoire` sont nommées au Suivi et déplacées par `list-dir move` à la Clôture (dit).
- **Existant** : les chemins se citent en code en ligne et en valeur de champ du front matter
  (`plan`, `brief`) ; un lien suit le modèle d'onglets des liens de page — onglet courant au clic,
  `Ctrl`+clic en onglet définitif — et le chemin passe la liste de refus
  (dépôt: `.claude/implementation/todo/road-map/chemins-cliquables.md`).
- **Existant** : le nouvel ordre des onglets se garde au rechargement avec le reste de leur état
  (dépôt: `.claude/implementation/todo/road-map/onglets-reordonnables.md`).
- **Existant** : la révélation montre l'arbre masqué ou ouvre le tiroir sur écran étroit,
  sélectionne et fait clignoter la ligne, puis remet l'ancre à l'onglet actif
  (dépôt: `.claude/implementation/todo/road-map/reveler-repertoire.md`).
- **Existant** : le champ `road-map` du Suivi ne porte qu'une `id` (`type = "slug"`) ; c'est lui
  seul qui fait sortir une entrée vers `road-map-fait/` à la Clôture
  (dépôt: `~/.claude/skills/gabarit` semence `suivi`, `implementation-tracker/references/road-map.md`).
- **Réutiliser** : le userscript détecte déjà les chemins en code en ligne contre `/api/files`,
  avec `~/`, chemins absolus et suffixe `:ligne` (dépôt: `extras/mdview-links.user.js`).

## Incertitudes à lever en plan

- Détection des chemins côté navigateur (sur le modèle du userscript) ou côté serveur
  (`internal/renderer`) — non tranché.
- Une dépendance JS ou Go nouvelle (bibliothèque de glisser-déposer, etc.) est-elle admise ? Si
  non, c'est un Signal de dérive à reprendre au Suivi — décision laissée au Plan (dit).
