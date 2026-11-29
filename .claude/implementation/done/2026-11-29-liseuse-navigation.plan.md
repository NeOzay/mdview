# Plan — liseuse-navigation

Brief : `.claude/implementation/liseuse-navigation.brief.md` (validé).

## Relecture

```
VERDICT : RÉSERVES
CRITÈRES :
C1 → Étapes 1 (`revealLayout`), 2 (`moveTab`, `dropIndex`), 4 (`toServedPath`, `servedDirs`), 6 (vérification d'ensemble)
C2 → Étapes 5 (D2, D4, contrôle à la main), 1 (révélation)
C3 → Étape 4 (tests), Étape 5 (`code` hors `pre`, contrôle sur un bloc ```)
C4 → Étape 5 (cellules `.frontmatter td`), vérification d'ensemble (seconde instance)
C5 → Étapes 2 et 3
C6 → Étape 1
HORS-PÉRIMÈTRE : RESPECTÉ
DÉRIVE : aucun
INCERTITUDES :
Détection côté navigateur ou côté serveur → D1, appliquée aux Étapes 4 et 5 (navigateur, aucun changement Go)
Dépendance JS ou Go nouvelle admise ? → D6 (aucune dépendance ; elle devient le signal S5 au Suivi, contrôlé par la vérification d'ensemble)
MODÈLE : opus → SOUTENU — trois Étapes d'interface vérifiées seulement à la main, un glisser-déposer à concilier avec clic, double-clic et clic du milieu ; « au moindre doute, Opus » s'applique
QUALITÉ :
Q1 — À l'étape 4 de D3, le repli « relatif au projet de la page » est absent des formes du Brief ; la mention « décision utilisateur, repli projet ajouté » ne dit pas clairement si l'utilisateur l'a validé.
Q2 — L'ordre de l'étape 4 de D3 (racine, puis projet, puis page) décide quel fichier gagne quand un chemin nu existe à plusieurs endroits ; aucun test de l'Étape 4 ne couvre ce cas.
Q3 — `~/` se déduit de la racine (`/home/<u>` ou `/root`) : sous une racine hors du répertoire personnel, un chemin en `~/` ne résout jamais ; limite non écrite.
Q4 — Le plan ne rappelle pas la décision du Brief sur le champ `road-map` (deux entrées déplacées par `list-dir move` à la Clôture).
Q5 — `git status … | grep … && echo "S5"` finit en code 1 quand tout va bien.
Q6 — Les Étapes 1, 3 et 5 ne se vérifient pour leur comportement que par `node --check` et un contrôle à la main.
```

Corrigés sans arbitrage, défauts de rédaction :

- **Q1** : le repli projet et l'ordre de l'étape 4 de D3 ont été validés par l'utilisateur le
  2026-11-29 (réponse « Oui, repli projet », qui énonçait cet ordre) ; D3 le dit.
- **Q3** : la limite de `~/` est écrite en D3 et testée à l'Étape 4.
- **Q4** : rappel du champ `road-map` ajouté (section « Clôture »).
- **Q5** : la commande S5 de la vérification d'ensemble rend 0 quand rien n'est trouvé.

Q2 — Réponse de l'utilisateur (2026-11-29) : tester l'ambiguïté. Un test de l'Étape 4 fixe que
la racine gagne, puis le projet, puis la page.

Q6 — Réponse de l'utilisateur (2026-11-29) : accepté. La logique pure est testée, l'affichage
vérifié à la main par l'utilisateur, comme au Chantier précédent.

## Contexte

Trois entrées de `road-map/` portées par un seul Chantier : `reveler-repertoire`,
`onglets-reordonnables`, `chemins-cliquables`. Elles touchent toutes le shell
(`internal/assets/app.js`) ; leur logique pure va dans `internal/assets/logic.mjs`, testée par
`node --test internal/assets/tests/`. L'ordre des Étapes va du plus petit au plus large : la
révélation d'un répertoire est réutilisée par les chemins cliquables (un répertoire cliqué se
révèle).

Rappels du Brief : C1 à C6 ; hors-périmètre — pas de `README.md` ni d'onglet de liste pour un
répertoire, pas de lien vers un chemin inexistant, pas de détection dans les blocs clôturés ;
signaux S1 à S4.

## Décisions

- **D1 — Détection côté navigateur, dans le shell.** Levée de l'incertitude du Brief. Le shell
  a déjà la liste des fichiers servis (`loadFiles` → `/api/files`, qui écarte les noms refusés et
  les répertoires ignorés) et le modèle d'ouverture (`wireFrame` → `onLink` → `openPath`). Côté
  serveur, il faudrait vérifier l'existence de chaque candidat au rendu, et refaire le modèle
  d'onglets. La normalisation reprend celle de `toUrlPath` dans `extras/mdview-links.user.js`.
- **D2 — Un chemin reconnu devient un `<a href>`** autour du `code` (ou du texte de la cellule du
  front matter), avec un `href` absolu encodé (`encodePath`). Le clic passe alors par `onLink`
  tel quel : onglet courant au clic, `Ctrl`+clic en onglet définitif, répertoire → `openPath` →
  révélation. Aucun second modèle d'ouverture (S3). Le clic du milieu reste au navigateur, comme
  pour un lien de page.
- **D3 — Ordre de résolution** (décision utilisateur, 2026-11-29 : les formes du Brief, plus
  le repli projet et l'ordre de l'étape 4, validés ensemble) :
  1. texte nettoyé : guillemets retirés ; refus d'un texte avec espace, `{}*?<>|` ou `://` ;
     suffixe `:ligne`, `:ligne:colonne` ou `#Lx-Ly` retiré ;
  2. `~/` → répertoire personnel déduit de la racine (`/home/<u>` ou `/root`) ; absolu → ramené
     à la racine servie, rejeté s'il en sort. Limite : sous une racine hors du répertoire
     personnel (`/srv/…`), un chemin en `~/` ne résout jamais ;
  3. commence par `./` ou `../` → relatif à la page ;
  4. sinon, dans l'ordre, le premier qui existe : relatif à la racine, relatif au projet de la
     page (préfixe avant `/.claude/` dans le chemin de la page, comme `fieldLink` dans
     `internal/server/chantier.go`), relatif à la page ;
  5. retenu seulement s'il est dans la liste des fichiers, ou dans les répertoires qui en
     dérivent (ancêtres des fichiers). Aucun chemin n'est relié sans cette vérification (S1).
  La racine absolue vient de l'attribut `title` de `.side-name` (`internal/assets/app.html`).
- **D4 — Portée de la détection** : `code` hors `pre` et hors `a` ; cellules de valeur
  `.frontmatter td` dont le texte entier est un candidat (les valeurs chaîne n'y sont pas en
  `code`, voir `renderValue` dans `internal/renderer/frontmatter.go`) et `code` des valeurs liste.
  Aucun changement Go.
- **D5 — Liste tronquée ou pas encore chargée** : un chemin absent de la liste reste du texte.
  Chaque page se rebalaie quand `loadFiles` rend une liste neuve (démarrage, changement
  d'arborescence).
- **D6 — Réordonner en événements pointeur**, sur le modèle de la poignée de l'arbre
  (`resizer`, `setPointerCapture`) : souris et tactile, sans l'API HTML5 de glisser-déposer
  (absente sur Chrome Android). Le glissement ne démarre qu'au-delà de 5 px, pour laisser intacts
  clic, double-clic et clic du milieu. Aucune dépendance nouvelle (décision utilisateur,
  2026-11-29) : elle devient le signal S5 au Suivi.
- **D7 — Révélation** : `revealDir(path)` montre l'arbre (`layout.hidden = false`, gardé comme
  `Ctrl+B`) ou ouvre le tiroir sur écran étroit, déplie, sélectionne la ligne (`aria-selected`,
  focus) et la fait clignoter (classe CSS retirée à `animationend`), puis remet l'ancre à l'onglet
  actif. Les trois entrées — `openPath` d'un répertoire, ancre au démarrage, retour d'iframe
  `/x/ → /#/x/` — passent par elle. L'ancre remise, un second clic sur le même répertoire
  redéclenche `hashchange`.

## Étapes

1. **Révélation d'un répertoire** — `internal/assets/logic.mjs`, `internal/assets/app.js`,
   `internal/assets/app.css`, `internal/assets/tests/logic.test.mjs`.
   - Pure : `revealLayout(layout, narrow)` rend `{ hidden, drawerOpen }` à appliquer (arbre
     montré, ou tiroir ouvert sur écran étroit) ; testée.
   - Shell : `revealDir` selon D7 ; `openPath`, `onFrameLoad` et `start` l'appellent pour un
     chemin en `/` ; `syncHash()` extrait de `sync()` et appelé après la révélation.
   - CSS : `.tree-row.flash` (animation ≈ 1 s), respecte `prefers-reduced-motion`.
   - vérif : `node --test internal/assets/tests/` ; puis à la main (C6) : arbre masqué par
     `Ctrl+B`, ouvrir `/#/internal/assets/` → arbre visible, ligne sélectionnée qui clignote,
     ancre revenue à l'onglet actif ; même geste une seconde fois → nouvelle révélation ; idem
     fenêtre < 768 px → tiroir ouvert.
2. **Réordonner les onglets : logique** — `internal/assets/logic.mjs`,
   `internal/assets/tests/tabs.test.mjs`.
   - `moveTab(state, id, index)` : nouvel état, onglet déplacé, actif et aperçu inchangés ; index
     borné ; id inconnu → état rendu tel quel.
   - `dropIndex(centers, x)` : place d'insertion d'après les milieux des onglets.
   - Test : `restoreTabs(serializeTabs(moveTab(...)))` garde le nouvel ordre (C5).
   - vérif : `node --test internal/assets/tests/`.
3. **Réordonner les onglets : barre** — `internal/assets/app.js`, `internal/assets/app.css`.
   - Selon D6 : `pointerdown` sur `.tab` (hors `×`, bouton 0), seuil 5 px, onglet suivi par
     `transform`, marque d'insertion, `setTabs(moveTab(...))` au relâchement ; un clic sans
     glissement reste un clic. `renderTabBar` réordonne déjà les éléments gardés par `tabItems`.
   - vérif : `node --check internal/assets/app.js` ; puis à la main (C5) : glisser un onglet en
     tête, recharger → ordre gardé ; clic, double-clic, clic du milieu et `×` toujours actifs.
4. **Chemins cliquables : résolution** — `internal/assets/logic.mjs`,
   `internal/assets/tests/paths.test.mjs` (nouveau).
   - `servedDirs(files)` : ensemble des répertoires ancêtres, `/` exclu.
   - `toServedPath(text, { pagePath, root, home, files, dirs })` selon D3 ; rend le chemin
     d'URL (`/` final pour un répertoire) ou `null`.
   - Tests (C3) : relatif racine, relatif page (`../`), projet de la page, absolu sous la racine
     et hors racine, `~/` (et `~/` sous une racine `/srv/x` → `null`), `:12`, `:12:3`, `#L4-L9`, répertoire avec et sans `/` final, chemin
     absent → `null`, texte avec espace ou `*` → `null`, remontée hors racine → `null` ; chemin nu présent depuis la racine, le projet et la page →
     racine, puis projet sans la racine, puis page sans les deux (Q2).
   - vérif : `node --test internal/assets/tests/`.
5. **Chemins cliquables : pages** — `internal/assets/app.js`, `internal/assets/app.css`.
   - `linkPaths(doc, pagePath)` selon D4 et D2, appelé dans `wireFrame` ; `loadFiles` rebalaie
     les iframes ouvertes (D5) ; un élément déjà relié ne l'est pas deux fois.
   - CSS de la page (`.mdview-path` : soulignement discret), injecté par le shell dans le document
     de l'iframe, sans toucher au gabarit `page.html`.
   - vérif : `node --check internal/assets/app.js` ; puis à la main (C2, C4) :
     `.claude/implementation/todo/road-map/reveler-repertoire.md` → `internal/assets/app.js` relié
     (clic : onglet courant ; `Ctrl`+clic : onglet définitif), `internal/assets/` révèle ;
     `extras/inexistant.js` reste du texte ; un chemin dans un bloc ``` reste du texte ; le Suivi
     de ce Chantier → `plan` et `brief` reliés ; un `.env` cité reste du texte.
6. **Documentation et vérification d'ensemble** — `README.md`.
   - Tableau des gestes : chemins cliquables, glisser un onglet, révélation d'un répertoire.
   - vérif : vérification d'ensemble ci-dessous.

## Vérification d'ensemble

```bash
go test ./... && go vet ./... && test -z "$(gofmt -l .)"
node --test internal/assets/tests/
! git status --porcelain -uall | grep -E 'package\.json|node_modules|go\.(mod|sum)'
test -z "$(git diff --name-only main -- go.mod go.sum)"
```

Puis, sur une instance lancée depuis le dépôt (`go run . .`), les vérifications manuelles des
Étapes 1, 3 et 5 ; et une seconde instance servant le répertoire parent du dépôt, pour le repli
projet de D3 (le Suivi relie encore `plan` et `brief`).

## Clôture

Le champ `road-map` du Suivi porte `chemins-cliquables`. À la Clôture, `onglets-reordonnables` et
`reveler-repertoire` sortent aussi vers `road-map-fait/` par `list-dir move` (décision du Brief).

## Modèle

**Opus** — six Étapes de code vérifiable, incertitudes tranchées, mais trois Étapes d'interface
vérifiées à la main seulement, dont un glisser-déposer à concilier avec clic, double-clic et clic
du milieu : au moindre doute, Opus.

## Shadow-skills

Aucun : `shadow-skill tags` n'offre que `tests` (mini.test pour Neovim, hors sujet).
