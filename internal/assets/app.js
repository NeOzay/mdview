// Shell de mdview : arbre à droite, un onglet par fichier ouvert, chemin de
// l'onglet actif dans l'ancre (/#/<ws>/<chemin>). La logique pure vit dans
// logic.mjs ; app.js importe les modules du shell, appelle leurs init*() dans
// l'ordre, et garde le clavier global, l'ancre, le workspace courant, la
// connexion au serveur et le démarrage.
import { hashToPath, splitWsPath, wsRoot } from "./logic.mjs";
import { empty, isShortcut } from "./dom.js";
import { state } from "./state.js";
import { initTheme } from "./theme.js";
import { closeDrawer, initLayout, toggleTree } from "./layout.js";
import { initTree, mountTree, refreshTree, revealDir } from "./tree.js";
import { initTabs, loadWorkspaceTabs, openPath, syncHash } from "./tabs.js";
import { initTabDrag } from "./tabdrag.js";
import { initPage, onFrameLoad } from "./page.js";
import { initPalette, loadFiles, openPalette } from "./palette.js";
import { initChantiers, loadChantiers } from "./chantiers.js";
import { initWorkspaces, loadWorkspaces, renderSelector, workspacesChanged } from "./workspaces.js";

const lastWsKey = "mdview-last-ws";

initTheme();
initLayout();
initTree({ openPath, syncHash });
initTabs({ onFrameLoad, enterWorkspace });
initTabDrag();
initPage({ openPalette });
initPalette();
initChantiers();
initWorkspaces({ enterWorkspace });

window.addEventListener("keydown", (event) => {
  if (event.key === "Escape") {
    closeDrawer();
  }
  if (isShortcut(event, "b")) {
    event.preventDefault();
    toggleTree();
  }
  if (isShortcut(event, "p")) {
    event.preventDefault();
    openPalette();
  }
});

window.addEventListener("hashchange", () => {
  const path = hashToPath(window.location.hash);
  if (path) {
    openPath(path, "preview");
  }
});

// ---- Workspaces ----

// enterWorkspace fait du workspace id le courant : arbre, onglets, liste des
// fichiers et panneau Chantier rechargés, path ouvert s'il est donné. Un id
// inconnu mène au dernier workspace vu, sinon au premier.
async function enterWorkspace(id, path) {
  const known = (wanted) => state.workspaces.find((ws) => ws.id === wanted);
  const ws = known(id) || known(window.localStorage.getItem(lastWsKey)) || state.workspaces[0];
  if (!ws) {
    empty.textContent = "Aucun workspace servi.";
    return;
  }
  if (ws.id !== id) {
    path = null;
  }
  state.ws = ws.id;
  state.wsName = ws.name;
  state.root = ws.root;
  window.localStorage.setItem(lastWsKey, ws.id);
  renderSelector();
  reconnect();

  await mountTree(wsRoot(ws.id));
  loadWorkspaceTabs(path && !path.endsWith("/") ? path : null);
  loadFiles();
  loadChantiers();
  if (path && path.endsWith("/")) {
    await revealDir(path);
  }
}

// ---- Rechargement ----
//
// Une connexion par shell, sur le workspace courant : le serveur ne surveille
// que les workspaces regardés, et n'envoie que leurs messages.

let socket = null;

function connect() {
  const scheme = window.location.protocol === "https:" ? "wss://" : "ws://";
  const current = new WebSocket(scheme + window.location.host + "/ws?ws=" + encodeURIComponent(state.ws));
  socket = current;
  let pending = null;
  let pendingChantiers = null;
  current.onmessage = (event) => {
    let msg;
    try {
      msg = JSON.parse(event.data);
    } catch {
      return;
    }
    // Un Suivi modifié peut changer de statut : le panneau se relit.
    if (msg.type === "tree" || (msg.type === "change" && msg.path.includes("/.claude/implementation/"))) {
      window.clearTimeout(pendingChantiers);
      pendingChantiers = window.setTimeout(loadChantiers, 300);
    }
    if (msg.type === "workspaces") {
      workspacesChanged();
    }
    if (msg.type === "tree") {
      window.clearTimeout(pending);
      pending = window.setTimeout(() => {
        refreshTree();
        loadFiles();
      }, 200);
    }
  };
  // Fermée par le serveur, elle se rouvre ; remplacée par reconnect, non.
  current.onclose = () =>
    window.setTimeout(() => {
      if (socket === current) {
        connect();
      }
    }, 1000);
  current.onerror = () => current.close();
}

// reconnect remplace la connexion par une sur le workspace courant.
function reconnect() {
  const old = socket;
  socket = null;
  old?.close();
  connect();
}

// ---- Démarrage ----

async function start() {
  await loadWorkspaces();
  const initial = hashToPath(window.location.hash);
  await enterWorkspace(initial ? splitWsPath(initial).ws : null, initial);
}

// Chargé dans l'iframe d'un autre shell, le shell ne démarre pas : le shell
// parent reprend la main (onViewerLoad).
if (window.self === window.top) {
  start();
}
