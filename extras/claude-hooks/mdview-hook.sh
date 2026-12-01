#!/bin/sh
# Hook SessionStart/SessionEnd de Claude Code : annonce la session au démon
# mdview. Usage : mdview-hook.sh start|end, le JSON du hook sur stdin.
# Ne bloque jamais une session : sans binaire mdview, il sort en 0 ; avec,
# `mdview hook` sort toujours en 0. MDVIEW_PORT choisit le port (8642).
if command -v mdview >/dev/null 2>&1; then
	exec mdview hook "$1"
fi
if [ -x "$HOME/.local/bin/mdview" ]; then
	exec "$HOME/.local/bin/mdview" hook "$1"
fi
exit 0
