// Onglets et contenu.
//
// Un onglet est une iframe qui charge la page du fichier ; les onglets
// inactifs restent chargés, cachés, et chacun se recharge seul sur son
// chemin. L'état pur vit dans logic.mjs ; sync() l'applique au DOM.
import {
  activateTab,
  activeTab,
  baseName,
  closeTab,
  encodePath,
  openTab,
  pathToHash,
  pinTab,
  restoreTabs,
  serializeTabs,
  splitWsPath,
  tabsKey,
  wsRoot,
} from "./logic.mjs";
import { content, empty, tabBar } from "./dom.js";
import { closeDrawer } from "./layout.js";
import { frames, state } from "./state.js";
import { markCurrent, revealDir, revealPath } from "./tree.js";

// Fournis par initTabs : suivre la navigation faite dans la page d'un
// onglet ; passer à un autre workspace pour y ouvrir un chemin.
let onFrameLoad = () => {};
let enterWorkspace = () => {};

export function setTabs(next) {
  state.tabs = next;
  sync();
}

// openPath ouvre un fichier selon le mode d'openTab (« preview »,
// « pinned », « current ») ; un répertoire se révèle dans l'arbre. Un chemin
// d'un autre workspace y fait passer le shell.
export function openPath(path, mode) {
  const { ws } = splitWsPath(path);
  if (ws !== state.ws) {
    enterWorkspace(ws, path);
    return;
  }
  if (path.endsWith("/")) {
    revealDir(path);
    return;
  }
  closeDrawer();
  setTabs(openTab(state.tabs, path, mode));
}

function frameFor(tab) {
  let frame = frames.get(tab.id);
  if (!frame) {
    frame = document.createElement("iframe");
    frame.title = tab.path;
    frame.addEventListener("load", () => onFrameLoad(tab.id, frame));
    frames.set(tab.id, frame);
    content.append(frame);
  }
  if (frame.dataset.path !== tab.path) {
    frame.dataset.path = tab.path;
    frame.src = encodePath(tab.path);
  }
  return frame;
}

// tabItems garde l'élément de chaque onglet d'un rendu à l'autre : refaire
// la barre à chaque clic ferait tomber le second clic d'un double-clic sur
// un élément neuf, et le navigateur n'y verrait pas de double-clic.
const tabItems = new Map();

function tabItem(tab) {
  let item = tabItems.get(tab.id);
  if (!item) {
    item = document.createElement("div");
    item.setAttribute("role", "tab");
    item.dataset.tab = tab.id;

    const name = document.createElement("button");
    name.type = "button";
    name.className = "tab-name";

    const close = document.createElement("button");
    close.type = "button";
    close.className = "tab-close";
    close.dataset.close = tab.id;
    close.textContent = "×";

    item.append(name, close);
    tabItems.set(tab.id, item);
  }
  item.className = tab.preview ? "tab tab-preview" : "tab";
  item.setAttribute("aria-selected", String(tab.id === state.tabs.active));
  item.title = tab.preview ? tab.path + " (aperçu : double-clic pour le garder)" : tab.path;
  item.querySelector(".tab-name").textContent = baseName(tab.path);
  item.querySelector(".tab-close").setAttribute("aria-label", "Fermer " + baseName(tab.path));
  return item;
}

function renderTabBar() {
  const open = new Set(state.tabs.tabs.map((tab) => tab.id));
  for (const [id, item] of tabItems) {
    if (!open.has(id)) {
      item.remove();
      tabItems.delete(id);
    }
  }
  state.tabs.tabs.forEach((tab, index) => {
    const item = tabItem(tab);
    if (tabBar.children[index] !== item) {
      tabBar.insertBefore(item, tabBar.children[index] ?? null);
    }
  });
  tabBar.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: "nearest", inline: "nearest" });
}

// syncHash remet l'ancre au chemin de l'onglet actif, à la racine du
// workspace sans onglet.
export function syncHash() {
  const current = activeTab(state.tabs);
  const hash = current ? pathToHash(current.path) : state.ws ? pathToHash(wsRoot(state.ws)) : "";
  if (window.location.hash !== hash) {
    history.replaceState(null, "", hash || window.location.pathname);
  }
}

// sync applique l'état des onglets : iframes, barre, ancre, arbre, mémoire.
function sync() {
  const open = new Set(state.tabs.tabs.map((tab) => tab.id));
  for (const [id, frame] of frames) {
    if (!open.has(id)) {
      frame.remove();
      frames.delete(id);
    }
  }
  for (const tab of state.tabs.tabs) {
    frameFor(tab).hidden = tab.id !== state.tabs.active;
  }

  const current = activeTab(state.tabs);
  state.currentPath = current ? current.path : null;
  empty.hidden = Boolean(current);
  renderTabBar();

  syncHash();
  document.title = (current ? baseName(current.path) : state.wsName || "mdview") + " — mdview";
  if (current) {
    markCurrent(current.path);
    revealPath(current.path);
  } else {
    markCurrent(null);
  }
  window.localStorage.setItem(tabsKey(state.ws), serializeTabs(state.tabs));
}

// loadWorkspaceTabs remplace les onglets par ceux gardés du workspace
// courant, ouvre en aperçu le fichier initial s'il y en a un, et applique le
// tout. Les onglets du workspace quitté restent gardés tels quels.
export function loadWorkspaceTabs(initial) {
  for (const frame of frames.values()) {
    frame.remove();
  }
  frames.clear();
  for (const item of tabItems.values()) {
    item.remove();
  }
  tabItems.clear();
  state.tabs = restoreTabs(window.localStorage.getItem(tabsKey(state.ws)));
  if (initial && !initial.endsWith("/")) {
    state.tabs = openTab(state.tabs, initial, "preview");
  }
  sync();
}

// initTabs pose les écouteurs de la barre d'onglets. hooks.onFrameLoad
// (identifiant d'onglet, iframe) suit une navigation faite dans une page ;
// hooks.enterWorkspace (ws, chemin) passe à un autre workspace.
export function initTabs(hooks) {
  onFrameLoad = hooks.onFrameLoad;
  enterWorkspace = hooks.enterWorkspace;

  // La molette fait défiler la barre d'onglets horizontalement.
  tabBar.addEventListener(
    "wheel",
    (event) => {
      if (event.ctrlKey || Math.abs(event.deltaX) > Math.abs(event.deltaY)) {
        return; // zoom, ou défilement déjà horizontal
      }
      if (tabBar.scrollWidth <= tabBar.clientWidth) {
        return;
      }
      // Firefox compte souvent en lignes (deltaMode 1), Chrome en pixels.
      const step = event.deltaMode === 1 ? 40 : event.deltaMode === 2 ? tabBar.clientWidth : 1;
      tabBar.scrollLeft += event.deltaY * step;
      event.preventDefault();
    },
    { passive: false },
  );

  tabBar.addEventListener("click", (event) => {
    const close = event.target.closest("[data-close]");
    if (close) {
      setTabs(closeTab(state.tabs, Number(close.dataset.close)));
      return;
    }
    const item = event.target.closest("[data-tab]");
    if (item) {
      setTabs(activateTab(state.tabs, Number(item.dataset.tab)));
    }
  });

  // Double-clic sur un onglet d'aperçu : il devient définitif.
  tabBar.addEventListener("dblclick", (event) => {
    const item = event.target.closest("[data-tab]");
    if (item && !event.target.closest("[data-close]")) {
      setTabs(pinTab(state.tabs, Number(item.dataset.tab)));
    }
  });

  // Clic du milieu sur un onglet : il se ferme. Le mousedown est retenu pour
  // que Firefox n'entre pas en défilement automatique.
  tabBar.addEventListener("mousedown", (event) => {
    if (event.button === 1) {
      event.preventDefault();
    }
  });
  tabBar.addEventListener("auxclick", (event) => {
    const item = event.target.closest("[data-tab]");
    if (item && event.button === 1) {
      event.preventDefault();
      setTabs(closeTab(state.tabs, Number(item.dataset.tab)));
    }
  });
}
