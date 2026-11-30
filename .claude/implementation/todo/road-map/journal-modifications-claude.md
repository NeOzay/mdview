+++
id = "journal-modifications-claude"
title = "Journaliser les modifications de Claude par session (hook PostToolUse) et les afficher en diff"
date = 2026-11-30
source = "discussion sur l'évolution de mdview, session du 2026-11-30"
+++

## À faire

Un hook `PostToolUse` sur `Edit|Write|MultiEdit` envoie à mdview le fichier, l'outil et la
session ; mdview garde, par session, la suite des modifications et leur diff (avant/après), et les
affiche dans la vue des diffs, consultable depuis le téléphone. Consultation seule : pas de
protocole IDE (`~/.claude/ide/*.lock`), pas d'accepter/rejeter.

## Références

- Hooks : `~/.claude/settings.json`, `~/.claude/hooks/`.
- Dépend de `demon-et-hooks-session` et `diffs-git`.
