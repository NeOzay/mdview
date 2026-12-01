# extras

Pièces d'intégration de mdview, à poser à la main : rien ici ne s'installe de lui-même.

| Fichier | Rôle |
|---|---|
| `systemd/mdview.service` | Démon `mdview serve` sous `systemd --user`, sur `127.0.0.1:8642` |
| `claude-hooks/mdview-hook.sh` | Hook `SessionStart`/`SessionEnd` : annonce la session au démon |
| `claude-hooks/settings.json` | Extrait de réglages Claude Code qui branche le hook |
| `mdview-links.user.js` | Userscript : chemins cités sur claude.ai ouverts dans mdview |

Les chemins ci-dessous supposent le binaire en `~/.local/bin/mdview` (« Build and install » du
`README.md` principal) et le dépôt en `$MDVIEW_REPO`.

## Le démon

```sh
mkdir -p ~/.config/systemd/user
ln -s "$MDVIEW_REPO/extras/systemd/mdview.service" ~/.config/systemd/user/mdview.service
systemctl --user daemon-reload
systemctl --user enable --now mdview.service
```

Le démon n'écoute que sur `127.0.0.1`, et il échoue si le port est pris au lieu d'en prendre un
autre : la CLI et les hooks le cherchent sur ce port. Pour en changer, le modifier à la fois dans
`ExecStart` (`-p`) et dans `MDVIEW_PORT`, côté shell et côté hooks.

`mdview status` donne le port et les workspaces ; `mdview <chemin>` ajoute un workspace et en
affiche l'URL ; `mdview forget <ws>` le retire.

## Les hooks de session

Le hook lit le JSON que Claude Code passe sur stdin (`session_id`, `cwd`) et appelle
`mdview hook start|end`. Il sort toujours en 0 : un démon arrêté, ou un binaire absent, ne gêne
jamais une session.

```sh
ln -s "$MDVIEW_REPO/extras/claude-hooks/mdview-hook.sh" ~/.local/bin/mdview-hook.sh
```

Puis fusionner `claude-hooks/settings.json` dans `~/.claude/settings.json`, sous la clé `hooks`.
Pour essayer sans toucher à `~/.claude` :

```sh
claude --settings "$MDVIEW_REPO/extras/claude-hooks/settings.json"
```

Une session ouverte apparaît dans le sélecteur de workspaces, sous la racine git de son
répertoire ; un worktree donne son propre workspace. Une session tuée sans `SessionEnd` est
détectée par son pid : son workspace passe inactif.

## Le userscript

À installer dans Violentmonkey ou Tampermonkey depuis `mdview-links.user.js`. Il s'adresse à
`http://localhost:8642` ; le menu de l'extension en change l'adresse.
