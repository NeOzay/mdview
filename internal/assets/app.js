// Shell de mdview : arbre à droite, un onglet par fichier ouvert, chemin de
// l'onglet actif dans l'ancre (/#/<chemin>). La logique pure vit dans logic.mjs.
import {
  activateTab,
  activeTab,
  ancestors,
  baseName,
  clampSideWidth,
  closeTab,
  decodePath,
  defaultSideWidth,
  dropIndex,
  emptyTabs,
  encodePath,
  hashToPath,
  homeOf,
  moveTab,
  navigateTab,
  openTab,
  parseLayout,
  pathToHash,
  pinTab,
  resolveLink,
  restoreTabs,
  revealLayout,
  searchFiles,
  serializeTabs,
  servedDirs,
  toServedPath,
} from "./logic.mjs";

// Icônes des boutons, en SVG tracé à la couleur du texte.
const icons = {
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
  moon: '<path d="M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5z"/>',
  panelRight: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M15 4v16"/>',
  panelLeft: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16"/>',
  close: '<path d="M6 6l12 12M18 6L6 18"/>',
  search: '<circle cx="11" cy="11" r="6"/><path d="M20 20l-4.5-4.5"/>',
  swap: '<path d="M4 8h14l-3-3M20 16H6l3 3"/>',
};

function setIcon(button, name, label) {
  button.innerHTML =
    '<svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" ' +
    'stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
    icons[name] +
    "</svg>";
  if (label) {
    button.setAttribute("aria-label", label);
    button.title = label;
  }
}

const treeRoot = document.getElementById("tree");
const content = document.getElementById("content");
const empty = document.getElementById("empty");
const tabBar = document.getElementById("tabs");
const themeToggle = document.getElementById("theme-toggle");
const app = document.getElementById("app");
const treeToggle = document.getElementById("tree-toggle");
const sideToggle = document.getElementById("side-toggle");
const resizer = document.getElementById("side-resizer");
const bar = document.getElementById("bar");
const sideHead = document.getElementById("side-head");
const actions = document.getElementById("actions");
const backdrop = document.getElementById("backdrop");

// Sous 768 px, l'arbre est un tiroir : fermé par défaut, ouvert par le
// bouton de la barre, refermé à l'ouverture d'un fichier.
const narrowQuery = window.matchMedia("(max-width: 767px)");
let drawerOpen = false;

// dirs garde, par chemin de répertoire, son nœud et son état.
const dirs = new Map();
// frames garde, par identifiant d'onglet, son iframe.
const frames = new Map();
let tabs = emptyTabs();
let currentPath = null;
const rootName = document.getElementById("title")?.textContent || "mdview";

// ---- Thème ----

function currentTheme() {
  return document.documentElement.getAttribute("data-theme") === "dark" ? "dark" : "light";
}

function applyTheme(theme, persist) {
  document.documentElement.setAttribute("data-theme", theme);
  if (persist) {
    window.localStorage.setItem("mdview-theme", theme);
  }
  setIcon(themeToggle, theme === "dark" ? "sun" : "moon", theme === "dark" ? "Thème clair" : "Thème sombre");
  themeToggle.setAttribute("aria-pressed", String(theme === "dark"));
  for (const frame of frames.values()) {
    themeFrame(frame, theme);
  }
}

// themeFrame porte le thème du shell dans une page ouverte (même origine).
function themeFrame(frame, theme) {
  let doc;
  try {
    doc = frame.contentDocument;
  } catch {
    return;
  }
  if (!doc?.documentElement || doc.documentElement.getAttribute("data-theme") === theme) {
    return;
  }
  doc.documentElement.setAttribute("data-theme", theme);
  if (typeof frame.contentWindow.__mdviewRenderMermaid === "function") {
    frame.contentWindow.__mdviewRenderMermaid();
  }
}

themeToggle.addEventListener("click", () => {
  applyTheme(currentTheme() === "dark" ? "light" : "dark", true);
});
applyTheme(currentTheme(), false);

// ---- Disposition : côté de l'arbre, arbre masqué ----

const layoutKey = "mdview-layout";
const layout = parseLayout(window.localStorage.getItem(layoutKey));

function applyLayout(persist) {
  const narrow = narrowQuery.matches;
  app.dataset.side = layout.side;
  app.style.setProperty("--side-width", layout.width + "px");
  if (narrow) {
    app.dataset.narrow = "";
    delete app.dataset.tree;
  } else {
    delete app.dataset.narrow;
    drawerOpen = false;
    if (layout.hidden) {
      app.dataset.tree = "hidden";
    } else {
      delete app.dataset.tree;
    }
  }
  if (drawerOpen) {
    app.dataset.drawer = "open";
  } else {
    delete app.dataset.drawer;
  }
  backdrop.hidden = !drawerOpen;

  // Les boutons vont dans l'en-tête de l'arbre quand il est visible, dans la
  // barre d'onglets sinon : il faut pouvoir le rouvrir. Sur écran étroit,
  // ils restent dans la barre, hors du tiroir.
  const shown = narrow ? drawerOpen : !layout.hidden;
  const home = narrow || layout.hidden ? bar : sideHead;
  if (actions.parentElement !== home) {
    home.append(actions);
  }
  const panel = layout.side === "left" ? "panelLeft" : "panelRight";
  if (narrow) {
    setIcon(treeToggle, drawerOpen ? "close" : panel, drawerOpen ? "Fermer l'arbre" : "Ouvrir l'arbre");
  } else {
    setIcon(treeToggle, panel, (layout.hidden ? "Montrer l'arbre" : "Masquer l'arbre") + " (Ctrl+B)");
  }
  treeToggle.setAttribute("aria-expanded", String(shown));
  if (persist) {
    window.localStorage.setItem(layoutKey, JSON.stringify(layout));
  }
}

function toggleTree() {
  if (narrowQuery.matches) {
    drawerOpen = !drawerOpen;
    applyLayout(false);
    return;
  }
  layout.hidden = !layout.hidden;
  applyLayout(true);
}

function closeDrawer() {
  if (drawerOpen) {
    drawerOpen = false;
    applyLayout(false);
  }
}

backdrop.addEventListener("click", closeDrawer);
narrowQuery.addEventListener("change", () => applyLayout(false));

treeToggle.addEventListener("click", toggleTree);
sideToggle.addEventListener("click", () => {
  layout.side = layout.side === "right" ? "left" : "right";
  applyLayout(true);
});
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
// La poignée suit le pointeur ; la largeur se garde au relâchement.
resizer.addEventListener("pointerdown", (event) => {
  if (event.button !== 0) {
    return;
  }
  event.preventDefault();
  resizer.setPointerCapture(event.pointerId);
  app.classList.add("resizing");
});
resizer.addEventListener("pointermove", (event) => {
  if (!resizer.hasPointerCapture(event.pointerId)) {
    return;
  }
  const wanted = layout.side === "right" ? window.innerWidth - event.clientX : event.clientX;
  layout.width = clampSideWidth(wanted, window.innerWidth);
  applyLayout(false);
});
function endResize(event) {
  if (!app.classList.contains("resizing")) {
    return;
  }
  if (resizer.hasPointerCapture(event.pointerId)) {
    resizer.releasePointerCapture(event.pointerId);
  }
  app.classList.remove("resizing");
  applyLayout(true);
}
resizer.addEventListener("pointerup", endResize);
resizer.addEventListener("pointercancel", endResize);
resizer.addEventListener("dblclick", () => {
  layout.width = defaultSideWidth;
  applyLayout(true);
});

applyLayout(false);

// ---- Arbre ----

async function fetchDir(path) {
  const response = await fetch("/api/tree?path=" + encodeURIComponent(path));
  if (!response.ok) {
    throw new Error(response.status === 404 ? "introuvable" : "erreur " + response.status);
  }
  return response.json();
}

function message(text, depth) {
  const li = document.createElement("li");
  li.className = "tree-message";
  li.style.setProperty("--depth", depth);
  li.textContent = text;
  return li;
}

function dirNode(entry, depth) {
  const li = document.createElement("li");
  li.className = "tree-dir";
  li.setAttribute("role", "treeitem");
  li.setAttribute("aria-expanded", "false");

  const row = document.createElement("button");
  row.type = "button";
  row.className = "tree-row";
  row.dataset.dir = entry.path;
  row.style.setProperty("--depth", depth);
  row.title = entry.path;

  const chevron = document.createElement("span");
  chevron.className = "tree-chevron";
  chevron.textContent = "›";
  const name = document.createElement("span");
  name.className = "tree-name";
  name.textContent = entry.name;
  row.append(chevron, name);

  const group = document.createElement("ul");
  group.setAttribute("role", "group");
  group.hidden = true;

  li.append(row, group);
  dirs.set(entry.path, { li, group, depth: depth + 1, loaded: false, expanded: false });
  return li;
}

function fileNode(entry, depth) {
  const li = document.createElement("li");
  li.className = "tree-file";
  li.setAttribute("role", "treeitem");

  // Un bouton, non un lien : le clic du milieu n'ouvre rien dans le navigateur.
  const row = document.createElement("button");
  row.type = "button";
  row.className = "tree-row";
  row.dataset.file = entry.path;
  row.style.setProperty("--depth", depth);
  row.title = entry.path;
  if (entry.path === currentPath) {
    row.setAttribute("aria-current", "page");
  }

  const spacer = document.createElement("span");
  spacer.className = "tree-chevron";
  const name = document.createElement("span");
  name.className = "tree-name";
  name.textContent = entry.name;
  row.append(spacer, name);

  li.append(row);
  return li;
}

// fillDir (re)charge le contenu d'un répertoire, en gardant dépliés les
// sous-répertoires qui l'étaient.
async function fillDir(path) {
  const dir = dirs.get(path);
  let entries;
  try {
    entries = await fetchDir(path);
  } catch (error) {
    dir.group.replaceChildren(message(error.message, dir.depth));
    dir.loaded = false;
    return;
  }

  const wasExpanded = [];
  for (const [childPath, child] of dirs) {
    if (childPath !== path && childPath.startsWith(path)) {
      if (child.expanded) {
        wasExpanded.push(childPath);
      }
      dirs.delete(childPath);
    }
  }

  const nodes = entries.map((entry) => (entry.dir ? dirNode(entry, dir.depth) : fileNode(entry, dir.depth)));
  dir.group.replaceChildren(...(nodes.length ? nodes : [message("vide", dir.depth)]));
  dir.loaded = true;

  for (const childPath of wasExpanded) {
    if (dirs.has(childPath)) {
      await expandDir(childPath);
    }
  }
}

async function expandDir(path) {
  const dir = dirs.get(path);
  if (!dir) {
    return false;
  }
  if (!dir.loaded) {
    await fillDir(path);
  }
  dir.expanded = true;
  dir.group.hidden = false;
  dir.li.setAttribute("aria-expanded", "true");
  return true;
}

function collapseDir(path) {
  const dir = dirs.get(path);
  dir.expanded = false;
  dir.group.hidden = true;
  dir.li.setAttribute("aria-expanded", "false");
}

// revealPath déplie l'arbre jusqu'au fichier ou au répertoire donné, et
// rend sa ligne (null si un répertoire du chemin manque).
async function revealPath(path) {
  for (const dirPath of ancestors(path)) {
    if (!(await expandDir(dirPath))) {
      return null;
    }
  }
  if (path.endsWith("/")) {
    await expandDir(path);
  }
  const row = treeRoot.querySelector(`[data-file="${CSS.escape(path)}"], [data-dir="${CSS.escape(path)}"]`);
  row?.scrollIntoView({ block: "nearest" });
  return row;
}

// revealDir montre un répertoire, sans onglet : arbre rendu visible (ou
// tiroir ouvert), répertoire déplié, ligne sélectionnée qui clignote. L'ancre
// revient ensuite à l'onglet actif, pour qu'un second clic sur le même
// répertoire déclenche de nouveau hashchange.
async function revealDir(path) {
  const next = revealLayout(layout, narrowQuery.matches);
  const persist = next.hidden !== layout.hidden;
  layout.hidden = next.hidden;
  drawerOpen = next.drawerOpen;
  applyLayout(persist);

  const row = await revealPath(path);
  syncHash();
  if (!row) {
    return;
  }
  for (const item of treeRoot.querySelectorAll('[aria-selected="true"]')) {
    item.removeAttribute("aria-selected");
  }
  row.parentElement.setAttribute("aria-selected", "true");
  row.focus({ preventScroll: true });
  // La ligne et le contenu du répertoire clignotent ensemble.
  const item = row.parentElement;
  item.classList.remove("flash");
  void item.offsetWidth; // relance l'animation d'une révélation précédente
  item.classList.add("flash");
  row.addEventListener("animationend", () => item.classList.remove("flash"), { once: true });
}

function markCurrent(path) {
  for (const row of treeRoot.querySelectorAll('[aria-current="page"]')) {
    row.removeAttribute("aria-current");
  }
  if (!path) {
    return;
  }
  const row = treeRoot.querySelector(`[data-file="${CSS.escape(path)}"]`);
  row?.setAttribute("aria-current", "page");
}

// refreshTree recharge les répertoires dépliés : l'arborescence a changé.
async function refreshTree() {
  await fillDir("/");
  if (currentPath) {
    markCurrent(currentPath);
  }
}

treeRoot.addEventListener("dblclick", (event) => {
  const file = event.target.closest("[data-file]");
  if (file) {
    openPath(file.dataset.file, "pinned");
  }
});

treeRoot.addEventListener("click", (event) => {
  const file = event.target.closest("[data-file]");
  if (file) {
    // Clic simple : aperçu, remplacé au prochain clic. Le double-clic le
    // rend définitif (dblclick, plus bas).
    openPath(file.dataset.file, "preview");
    return;
  }
  const row = event.target.closest("[data-dir]");
  if (!row) {
    return;
  }
  const path = row.dataset.dir;
  if (dirs.get(path)?.expanded) {
    collapseDir(path);
  } else {
    expandDir(path);
  }
});

// ---- Onglets et contenu ----
//
// Un onglet est une iframe qui charge la page du fichier ; les onglets
// inactifs restent chargés, cachés, et chacun se recharge seul sur son
// chemin. L'état pur vit dans logic.mjs ; sync() l'applique au DOM.

const tabsKey = "mdview-tabs";

function isShortcut(event, key) {
  return (event.ctrlKey || event.metaKey) && !event.altKey && event.key.toLowerCase() === key;
}

function setTabs(next) {
  tabs = next;
  sync();
}

// openPath ouvre un fichier selon le mode d'openTab (« preview »,
// « pinned », « current ») ; un répertoire se révèle dans l'arbre.
function openPath(path, mode) {
  if (path.endsWith("/")) {
    revealDir(path);
    return;
  }
  closeDrawer();
  setTabs(openTab(tabs, path, mode));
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
  item.setAttribute("aria-selected", String(tab.id === tabs.active));
  item.title = tab.preview ? tab.path + " (aperçu : double-clic pour le garder)" : tab.path;
  item.querySelector(".tab-name").textContent = baseName(tab.path);
  item.querySelector(".tab-close").setAttribute("aria-label", "Fermer " + baseName(tab.path));
  return item;
}

function renderTabBar() {
  const open = new Set(tabs.tabs.map((tab) => tab.id));
  for (const [id, item] of tabItems) {
    if (!open.has(id)) {
      item.remove();
      tabItems.delete(id);
    }
  }
  tabs.tabs.forEach((tab, index) => {
    const item = tabItem(tab);
    if (tabBar.children[index] !== item) {
      tabBar.insertBefore(item, tabBar.children[index] ?? null);
    }
  });
  tabBar.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: "nearest", inline: "nearest" });
}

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

// syncHash remet l'ancre au chemin de l'onglet actif.
function syncHash() {
  const current = activeTab(tabs);
  const hash = current ? pathToHash(current.path) : "";
  if (window.location.hash !== hash) {
    history.replaceState(null, "", hash || window.location.pathname);
  }
}

// sync applique l'état des onglets : iframes, barre, ancre, arbre, mémoire.
function sync() {
  const open = new Set(tabs.tabs.map((tab) => tab.id));
  for (const [id, frame] of frames) {
    if (!open.has(id)) {
      frame.remove();
      frames.delete(id);
    }
  }
  for (const tab of tabs.tabs) {
    frameFor(tab).hidden = tab.id !== tabs.active;
  }

  const current = activeTab(tabs);
  currentPath = current ? current.path : null;
  empty.hidden = Boolean(current);
  renderTabBar();

  syncHash();
  document.title = (current ? baseName(current.path) : rootName) + " — mdview";
  if (current) {
    markCurrent(current.path);
    revealPath(current.path);
  } else {
    markCurrent(null);
  }
  window.localStorage.setItem(tabsKey, serializeTabs(tabs));
}

tabBar.addEventListener("click", (event) => {
  const close = event.target.closest("[data-close]");
  if (close) {
    setTabs(closeTab(tabs, Number(close.dataset.close)));
    return;
  }
  const item = event.target.closest("[data-tab]");
  if (item) {
    setTabs(activateTab(tabs, Number(item.dataset.tab)));
  }
});

// Double-clic sur un onglet d'aperçu : il devient définitif.
tabBar.addEventListener("dblclick", (event) => {
  const item = event.target.closest("[data-tab]");
  if (item && !event.target.closest("[data-close]")) {
    setTabs(pinTab(tabs, Number(item.dataset.tab)));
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
    setTabs(closeTab(tabs, Number(item.dataset.tab)));
  }
});

// ---- Glisser un onglet ----
//
// Événements pointeur, sans l'API de glisser-déposer (absente sur Chrome
// Android). À la souris, le glissement part au-delà de dragThreshold : en
// deçà, clic, double-clic et clic du milieu restent ce qu'ils sont. Au
// doigt, il faut d'abord tenir l'onglet touchHold ms : un geste immédiat fait
// défiler la barre.

const dragThreshold = 5;
const touchHold = 400;
let drag = null;
let swallowClick = false;

tabBar.addEventListener("pointerdown", (event) => {
  if (drag) {
    endDrag(); // pressé puis relâché hors de la barre : jamais terminé
  }
  const item = event.target.closest("[data-tab]");
  if (!item || event.button !== 0 || event.target.closest("[data-close]")) {
    return;
  }
  const touch = event.pointerType !== "mouse";
  drag = {
    id: Number(item.dataset.tab),
    item,
    pointerId: event.pointerId,
    startX: event.clientX,
    armed: !touch,
    moving: false,
    timer: null,
    others: [],
    centers: [],
    index: 0,
  };
  if (touch) {
    drag.timer = window.setTimeout(() => {
      drag.armed = true;
      item.classList.add("tab-held");
    }, touchHold);
  }
});

tabBar.addEventListener("pointermove", (event) => {
  if (!drag || event.pointerId !== drag.pointerId) {
    return;
  }
  if (event.pointerType === "mouse" && event.buttons === 0) {
    // Bouton relâché hors de la barre (dans la page, par exemple) avant le
    // seuil : la barre n'a pas vu le relâchement.
    endDrag();
    return;
  }
  const dx = event.clientX - drag.startX;
  if (!drag.moving) {
    if (Math.abs(dx) <= dragThreshold) {
      return;
    }
    if (!drag.armed) {
      endDrag(); // doigt parti avant la tenue : la barre défile
      return;
    }
    startDrag();
  }
  drag.item.style.transform = `translateX(${dx}px)`;
  markDrop(dropIndex(drag.centers, event.clientX));
});

// startDrag prend le pointeur et relève le milieu des autres onglets, à leur
// place d'avant le glissement.
function startDrag() {
  const { item } = drag;
  drag.moving = true;
  item.setPointerCapture(drag.pointerId);
  drag.others = [...tabBar.children].filter((el) => el !== item);
  drag.centers = drag.others.map((el) => {
    const rect = el.getBoundingClientRect();
    return rect.left + rect.width / 2;
  });
  item.classList.add("tab-drag");
  tabBar.classList.add("tab-dragging");
}

// markDrop montre où l'onglet tombera : un trait avant l'onglet qui le
// suivra, ou après le dernier.
function markDrop(index) {
  drag.index = index;
  for (const el of drag.others) {
    el.classList.remove("tab-drop-before", "tab-drop-after");
  }
  if (index < drag.others.length) {
    drag.others[index].classList.add("tab-drop-before");
  } else {
    drag.others.at(-1)?.classList.add("tab-drop-after");
  }
}

function endDrag(drop = false) {
  const { item, moving, id, index } = drag;
  window.clearTimeout(drag.timer);
  if (item.hasPointerCapture(drag.pointerId)) {
    item.releasePointerCapture(drag.pointerId);
  }
  for (const el of drag.others) {
    el.classList.remove("tab-drop-before", "tab-drop-after");
  }
  item.classList.remove("tab-drag", "tab-held");
  item.style.transform = "";
  tabBar.classList.remove("tab-dragging");
  drag = null;
  if (moving && drop) {
    // Le clic qui suit le relâchement n'active pas l'onglet une seconde fois.
    swallowClick = true;
    window.setTimeout(() => {
      swallowClick = false;
    }, 0);
    setTabs(moveTab(tabs, id, index));
  }
}

tabBar.addEventListener("pointerup", (event) => {
  if (drag && event.pointerId === drag.pointerId) {
    endDrag(true);
  }
});
tabBar.addEventListener("pointercancel", (event) => {
  if (drag && event.pointerId === drag.pointerId) {
    endDrag();
  }
});
tabBar.addEventListener(
  "click",
  (event) => {
    if (swallowClick) {
      swallowClick = false;
      event.stopPropagation();
    }
  },
  true,
);
// Onglet tenu au doigt : ni défilement, ni menu contextuel.
tabBar.addEventListener(
  "touchmove",
  (event) => {
    if (drag?.armed) {
      event.preventDefault();
    }
  },
  { passive: false },
);
tabBar.addEventListener("contextmenu", (event) => {
  if (drag?.armed) {
    event.preventDefault();
  }
});

// onFrameLoad suit une navigation faite dans la page d'un onglet.
function onFrameLoad(id, frame) {
  let location;
  try {
    location = frame.contentWindow.location;
  } catch {
    return;
  }
  if (location.origin !== window.location.origin || location.href === "about:blank") {
    return;
  }
  if (location.pathname === "/") {
    // Un répertoire a mené au shell (/x/ → /#/x/) : il se révèle dans
    // l'arbre, la page précédente revient.
    const dir = hashToPath(location.hash);
    frame.contentWindow.history.back();
    if (dir) {
      revealDir(dir);
    }
    return;
  }

  themeFrame(frame, currentTheme());
  wireFrame(frame);
  const path = decodePath(location.pathname);
  if (frame.dataset.path !== path) {
    frame.dataset.path = path;
    setTabs(navigateTab(tabs, id, path));
  }
}

// wireFrame relaie les raccourcis au shell et intercepte les liens internes :
// clic simple en aperçu (l'onglet d'aperçu passe au lien, ou s'ouvre à côté
// de l'onglet courant), Ctrl+clic dans un nouvel onglet définitif ; un lien
// externe s'ouvre hors de mdview. Le clic du milieu reste au navigateur.
function wireFrame(frame) {
  let win;
  try {
    win = frame.contentWindow;
    win.document;
  } catch {
    return;
  }
  win.addEventListener("keydown", (event) => {
    if (isShortcut(event, "b")) {
      event.preventDefault();
      toggleTree();
    }
    if (isShortcut(event, "p")) {
      event.preventDefault();
      openPalette();
    }
  });

  const pagePath = () => decodePath(win.location.pathname);
  linkPaths(win.document, pagePath());
  function onLink(event, newTab) {
    if (event.defaultPrevented) {
      return;
    }
    const link = event.target.closest?.("a[href]");
    if (!link || link.hasAttribute("download")) {
      return;
    }
    const href = link.getAttribute("href");
    const target = resolveLink(pagePath(), href);
    if (!target) {
      if (/^https?:/i.test(href)) {
        link.target = "_blank";
        link.rel = "noopener";
      }
      return;
    }
    if (target.query) {
      return; // ?raw et autres : la page suit le lien elle-même
    }
    if (target.path === pagePath() && !newTab) {
      return; // ancre dans la même page
    }
    event.preventDefault();
    openPath(target.path, newTab ? "pinned" : "preview");
  }
  win.document.addEventListener("click", (event) => {
    if (event.button === 0) {
      onLink(event, event.ctrlKey || event.metaKey);
    }
  });
}

// ---- Chemins cités dans une page ----
//
// Un chemin écrit en code en ligne, ou seul dans une valeur du front matter,
// devient un lien quand il désigne un fichier ou un répertoire servi
// (toServedPath). Le lien passe par onLink comme tout lien de page : clic
// en aperçu, Ctrl+clic en onglet définitif, répertoire révélé.
// Les blocs de code (pre) ne sont jamais lus.

const rootPath = document.querySelector(".side-name")?.title || "";
const rootHome = homeOf(rootPath);
let servedFiles = new Set();
let servedDirSet = new Set();

const pathStyle = `
.markdown-body a.mdview-path {
  color: inherit;
  text-decoration: underline dotted;
  text-decoration-color: color-mix(in srgb, currentColor 45%, transparent);
  text-underline-offset: 2px;
}
.markdown-body a.mdview-path:hover {
  text-decoration-style: solid;
  text-decoration-color: currentColor;
}
`;

// linkPaths relie les chemins d'une page. Un élément déjà relié est dans un
// lien et n'est plus jugé ; un chemin pas encore relié l'est au prochain
// passage, quand la liste des fichiers change.
function linkPaths(doc, pagePath) {
  const body = doc.querySelector(".markdown-body");
  if (!body || servedFiles.size === 0) {
    return;
  }
  if (!doc.getElementById("mdview-path-style")) {
    const style = doc.createElement("style");
    style.id = "mdview-path-style";
    style.textContent = pathStyle;
    doc.head.append(style);
  }
  const context = { pagePath, root: rootPath, home: rootHome, files: servedFiles, dirs: servedDirSet };
  const wrap = (node, target) => {
    const link = doc.createElement("a");
    link.className = "mdview-path";
    link.href = encodePath(target);
    link.title = target;
    node.replaceWith(link);
    link.append(node);
  };
  for (const code of body.querySelectorAll("code")) {
    const target = code.closest("pre, a") ? null : toServedPath(code.textContent, context);
    if (target) {
      wrap(code, target);
    }
  }
  // Une valeur chaîne du front matter n'est pas en code : la cellule entière
  // est le candidat.
  for (const cell of body.querySelectorAll(".frontmatter td")) {
    const target = cell.childElementCount === 0 ? toServedPath(cell.textContent, context) : null;
    if (target) {
      const text = doc.createElement("span");
      text.textContent = cell.textContent;
      cell.replaceChildren(text);
      wrap(text, target);
    }
  }
}

// relinkFrames repasse sur les pages ouvertes : la liste des fichiers a changé.
function relinkFrames() {
  for (const frame of frames.values()) {
    let win;
    try {
      win = frame.contentWindow;
      if (win.location.origin !== window.location.origin || win.location.pathname === "/") {
        continue;
      }
    } catch {
      continue;
    }
    linkPaths(win.document, decodePath(win.location.pathname));
  }
}

function onHashChange() {
  const path = hashToPath(window.location.hash);
  if (path) {
    openPath(path, "preview");
  }
}

window.addEventListener("hashchange", onHashChange);

// ---- Recherche par nom (Ctrl+P) ----

const palette = document.getElementById("palette");
const paletteInput = document.getElementById("palette-input");
const paletteList = document.getElementById("palette-list");
const paletteNote = document.getElementById("palette-note");
const searchOpen = document.getElementById("search-open");
setIcon(searchOpen, "search");
setIcon(sideToggle, "swap");

let fileList = [];
let fileListTruncated = false;
let results = [];
let selected = 0;

// loadFiles charge la liste plate des fichiers : au démarrage, et à chaque
// changement de l'arborescence.
async function loadFiles() {
  try {
    const response = await fetch("/api/files");
    if (!response.ok) {
      return;
    }
    const data = await response.json();
    fileList = data.files;
    fileListTruncated = data.truncated;
    servedFiles = new Set(fileList);
    servedDirSet = servedDirs(fileList);
    relinkFrames();
    if (!palette.hidden) {
      runSearch();
    }
  } catch {
    // réseau coupé : la liste précédente reste
  }
}

// highlighted écrit un texte, les lettres trouvées dans <mark>.
function highlighted(text, offset, indices) {
  const fragment = document.createDocumentFragment();
  let plain = "";
  for (let i = 0; i < text.length; i++) {
    if (indices.has(offset + i)) {
      if (plain) {
        fragment.append(plain);
        plain = "";
      }
      const mark = document.createElement("mark");
      mark.textContent = text[i];
      fragment.append(mark);
    } else {
      plain += text[i];
    }
  }
  if (plain) {
    fragment.append(plain);
  }
  return fragment;
}

function renderResults() {
  const items = results.map((result, index) => {
    const li = document.createElement("li");
    li.className = "palette-item";
    li.setAttribute("role", "option");
    li.setAttribute("aria-selected", String(index === selected));
    li.dataset.index = index;

    const indices = new Set(result.indices);
    const nameStart = result.path.lastIndexOf("/") + 1;
    const name = document.createElement("span");
    name.className = "palette-name";
    name.append(highlighted(result.path.slice(nameStart), nameStart, indices));
    const dir = document.createElement("span");
    dir.className = "palette-dir";
    dir.append(highlighted(result.path.slice(0, nameStart), 0, indices));

    li.append(name, dir);
    return li;
  });
  paletteList.replaceChildren(...items);
  paletteList.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: "nearest" });

  const query = paletteInput.value.trim();
  let note = "";
  if (query && results.length === 0) {
    note = "Aucun fichier.";
  } else if (fileListTruncated) {
    note = "Liste tronquée : la racine compte plus de fichiers que la recherche n'en lit.";
  }
  paletteNote.textContent = note;
  paletteNote.hidden = !note;
}

function runSearch() {
  results = searchFiles(paletteInput.value, fileList);
  selected = 0;
  renderResults();
}

function openPalette() {
  closeDrawer();
  palette.hidden = false;
  paletteInput.select();
  paletteInput.focus();
  runSearch();
}

function closePalette() {
  palette.hidden = true;
  paletteInput.blur();
}

function choose(index, mode) {
  const result = results[index];
  if (result) {
    closePalette();
    openPath(result.path, mode);
  }
}

paletteInput.addEventListener("input", runSearch);
paletteInput.addEventListener("keydown", (event) => {
  if (event.key === "ArrowDown" || event.key === "ArrowUp") {
    event.preventDefault();
    if (results.length) {
      const step = event.key === "ArrowDown" ? 1 : -1;
      selected = (selected + step + results.length) % results.length;
      renderResults();
    }
  } else if (event.key === "Enter") {
    event.preventDefault();
    choose(selected, event.ctrlKey || event.metaKey ? "pinned" : "preview");
  } else if (event.key === "Escape") {
    event.preventDefault();
    closePalette();
  }
});
paletteList.addEventListener("click", (event) => {
  const item = event.target.closest("[data-index]");
  if (item) {
    choose(Number(item.dataset.index), event.ctrlKey || event.metaKey ? "pinned" : "preview");
  }
});
palette.addEventListener("click", (event) => {
  if (event.target === palette) {
    closePalette();
  }
});
searchOpen.addEventListener("click", openPalette);

// ---- Panneau Chantier ----
//
// Les Suivis en cours ou bloqués, avec leurs liens Suivi, Brief, Plan et
// dernier audit. Un lien vide se grise.

const chantiers = document.getElementById("chantiers");
const chantierList = document.getElementById("chantier-list");
const chantiersKey = "mdview-chantiers-open";

async function loadChantiers() {
  let list;
  try {
    const response = await fetch("/api/chantiers");
    if (!response.ok) {
      return;
    }
    list = await response.json();
  } catch {
    return;
  }

  const items = list.map((c) => {
    const li = document.createElement("li");
    li.className = "chantier";

    const head = document.createElement("div");
    head.className = "chantier-head";
    const name = document.createElement("span");
    name.className = "chantier-slug";
    name.textContent = c.projet ? c.projet + " / " + c.slug : c.slug;
    name.title = c.titre || c.slug;
    const statut = document.createElement("span");
    statut.className = "chantier-statut" + (c.statut === "bloqué" ? " chantier-bloque" : "");
    statut.textContent = c.statut;
    head.append(name, statut);

    const links = document.createElement("div");
    links.className = "chantier-links";
    for (const [label, path] of [
      ["Suivi", c.suivi],
      ["Brief", c.brief],
      ["Plan", c.plan],
      ["Audit", c.audit],
    ]) {
      const link = document.createElement("button");
      link.type = "button";
      link.className = "chantier-link";
      link.textContent = label;
      if (path) {
        link.dataset.open = path;
        link.title = path;
      } else {
        link.disabled = true;
        link.title = label + " : absent";
      }
      links.append(link);
    }

    li.append(head, links);
    return li;
  });
  chantierList.replaceChildren(...items);
  chantiers.hidden = items.length === 0;
}

// Un lien du panneau ouvre un onglet définitif : on ouvre ces fichiers pour
// les garder sous la main.
chantierList.addEventListener("click", (event) => {
  const link = event.target.closest("[data-open]");
  if (link) {
    openPath(link.dataset.open, "pinned");
  }
});

chantiers.open = window.localStorage.getItem(chantiersKey) !== "closed";
chantiers.addEventListener("toggle", () => {
  window.localStorage.setItem(chantiersKey, chantiers.open ? "open" : "closed");
});

// ---- Rechargement ----

function connect() {
  const scheme = window.location.protocol === "https:" ? "wss://" : "ws://";
  const socket = new WebSocket(scheme + window.location.host + "/ws");
  let pending = null;
  let pendingChantiers = null;
  socket.onmessage = (event) => {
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
    if (msg.type === "tree") {
      window.clearTimeout(pending);
      pending = window.setTimeout(() => {
        refreshTree();
        loadFiles();
      }, 200);
    }
  };
  socket.onclose = () => window.setTimeout(connect, 1000);
  socket.onerror = () => socket.close();
}

// ---- Démarrage ----

async function start() {
  const rootGroup = document.createElement("ul");
  rootGroup.setAttribute("role", "group");
  treeRoot.append(rootGroup);
  dirs.set("/", { li: treeRoot, group: rootGroup, depth: 0, loaded: false, expanded: false });
  await expandDir("/");

  tabs = restoreTabs(window.localStorage.getItem(tabsKey));
  const initial = hashToPath(window.location.hash);
  if (initial && !initial.endsWith("/")) {
    tabs = openTab(tabs, initial, "preview");
  }
  sync();
  loadFiles();
  loadChantiers();
  if (initial && initial.endsWith("/")) {
    await revealDir(initial);
  }
  connect();
}

// Chargé dans l'iframe d'un autre shell, le shell ne démarre pas : le shell
// parent reprend la main (onViewerLoad).
if (window.self === window.top) {
  start();
}
