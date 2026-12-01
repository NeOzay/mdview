+++
id = "historique-onglets"
title = "Revenir en arrière dans le navigateur sur un changement d'onglet ou de workspace"
date = 2026-12-01
source = "chantier demon-multi-workspace, contrôle de l'Étape 12, 2026-12-01"
+++

## À faire

Activer un onglet par la barre, ou changer de workspace, ne crée aucune entrée d'historique :
`syncHash` réécrit l'ancre par `history.replaceState`. « Retour » ne ramène donc ni l'onglet ni
le workspace précédents. Le clic dans l'arbre semble marcher, mais par accident : il fait
naviguer l'iframe de l'onglet d'aperçu, et « retour » ramène cette iframe, même cachée.

À faire : `pushState` sur les gestes de l'utilisateur (onglet cliqué, workspace choisi),
`replaceState` pour les mises à jour internes (fermeture, restauration au démarrage) ; au
retour (`popstate`/`hashchange`), réactiver l'onglet existant du chemin plutôt que de le rouvrir
en aperçu, et entrer dans son workspace s'il diffère. Démêler l'historique des iframes de celui
du shell, qui se mêlent dans l'historique de la fenêtre.

## Références

- `syncHash`, `openPath` : `internal/assets/tabs.js` ; écouteur `hashchange` et
  `enterWorkspace` : `internal/assets/app.js`.
- Navigation des iframes suivie par `onFrameLoad` : `internal/assets/page.js`.
- Comportement identique sur `main` avant le Chantier `demon-multi-workspace`.
- Dépend de `multi-workspace`.
