// Sélecteur de workspaces : la liste de /api/workspaces, actifs d'abord puis
// inactifs grisés, avec pour chacun ses sessions, sa branche et son Chantier
// en cours ; un inactif s'oublie. La liste se relit sur un message
// {type:"workspaces"} du serveur.
import { wsButton, wsMenu, sideHead } from "./dom.js";
import { state } from "./state.js";

// enter est enterWorkspace d'app.js, passé par initWorkspaces.
let enter = () => {};

export function initWorkspaces(hooks) {
  enter = hooks.enterWorkspace;
  wsButton.addEventListener("click", () => (wsMenu.hidden ? openMenu() : closeMenu()));
  document.addEventListener("pointerdown", (event) => {
    if (!wsMenu.hidden && !sideHead.contains(event.target) && !wsMenu.contains(event.target)) {
      closeMenu();
    }
  });
  wsMenu.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      closeMenu();
      wsButton.focus();
    }
  });
}

// loadWorkspaces relit la liste ; réseau coupé, la précédente reste.
export async function loadWorkspaces() {
  try {
    const response = await fetch("/api/workspaces");
    if (response.ok) {
      state.workspaces = (await response.json()).workspaces;
    }
  } catch {
    // réseau coupé : la liste précédente reste
  }
}

// workspacesChanged relit la liste et la redessine ; un workspace courant
// oublié cède la place au dernier vu, sinon au premier.
export async function workspacesChanged() {
  await loadWorkspaces();
  if (!state.workspaces.some((ws) => ws.id === state.ws)) {
    await enter(null, null);
    return;
  }
  renderSelector();
}

function current() {
  return state.workspaces.find((ws) => ws.id === state.ws);
}

// renderSelector dessine le bouton du workspace courant et, ouvert, le menu.
export function renderSelector() {
  const ws = current();
  wsButton.replaceChildren();
  const name = document.createElement("span");
  name.className = "ws-button-name";
  name.textContent = ws ? ws.name : "";
  wsButton.append(name);
  if (ws?.branch) {
    const branch = document.createElement("span");
    branch.className = "ws-branch";
    branch.textContent = ws.branch;
    wsButton.append(branch);
  }
  wsButton.title = state.root;
  if (!wsMenu.hidden) {
    renderMenu();
  }
}

function openMenu() {
  renderMenu();
  wsMenu.hidden = false;
  wsButton.setAttribute("aria-expanded", "true");
  wsMenu.querySelector(".ws-current .ws-pick, .ws-pick")?.focus();
}

function closeMenu() {
  wsMenu.hidden = true;
  wsButton.setAttribute("aria-expanded", "false");
}

function renderMenu() {
  wsMenu.replaceChildren(...state.workspaces.map(renderItem));
}

function renderItem(ws) {
  const item = document.createElement("li");
  item.className = "ws-item";
  item.classList.toggle("ws-inactive", !ws.active);
  item.classList.toggle("ws-current", ws.id === state.ws);

  const pick = document.createElement("button");
  pick.type = "button";
  pick.className = "ws-pick";
  pick.title = ws.root;
  pick.addEventListener("click", () => {
    closeMenu();
    if (ws.id !== state.ws) {
      enter(ws.id, null);
    }
  });

  const head = document.createElement("span");
  head.className = "ws-line";
  const name = document.createElement("span");
  name.className = "ws-name";
  name.textContent = ws.name;
  head.append(name);
  if (ws.branch) {
    const branch = document.createElement("span");
    branch.className = "ws-branch";
    branch.textContent = ws.branch;
    head.append(branch);
  }
  pick.append(head);

  const sessions = sessionsText(ws);
  if (sessions) {
    pick.append(line("ws-sessions", sessions));
  }
  if (ws.chantier) {
    pick.append(line("ws-chantier", ws.chantier.titre || ws.chantier.slug));
  }
  item.append(pick);

  if (!ws.active) {
    const forget = document.createElement("button");
    forget.type = "button";
    forget.className = "ws-forget";
    forget.textContent = "oublier";
    forget.title = "Retirer ce workspace de la liste";
    forget.addEventListener("click", () => forgetWorkspace(ws.id));
    item.append(forget);
  }
  return item;
}

function line(className, text) {
  const span = document.createElement("span");
  span.className = "ws-line " + className;
  span.textContent = text;
  return span;
}

// sessionsText décrit les sessions : nom et statut quand ~/.claude/sessions
// les donne, sinon leur nombre.
function sessionsText(ws) {
  if (!ws.active) {
    return "inactif";
  }
  if (ws.sessions.length === 0) {
    return ws.kind === "session" ? "" : ws.kind;
  }
  const named = ws.sessions.filter((s) => s.name);
  if (named.length === 0) {
    return ws.sessions.length === 1 ? "1 session" : ws.sessions.length + " sessions";
  }
  return ws.sessions.map((s) => (s.name || "session") + (s.status ? " · " + s.status : "")).join(", ");
}

async function forgetWorkspace(id) {
  try {
    await fetch("/api/workspaces", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Mdview": "1" },
      body: JSON.stringify({ action: "forget", ws: id }),
    });
  } catch {
    // réseau coupé : rien n'est oublié
  }
  // Le message {type:"workspaces"} redessine aussi ; relire ici couvre une
  // connexion coupée.
  await workspacesChanged();
}
