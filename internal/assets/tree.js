// Arbre des fichiers : répertoires chargés à la demande, révélation d'un
// chemin, marque du fichier courant.
import { ancestors } from "./logic.mjs";
import { treeRoot } from "./dom.js";
import { showTreeForReveal } from "./layout.js";
import { state } from "./state.js";

// dirs garde, par chemin de répertoire, son nœud et son état ; rootPath est
// la racine du workspace monté, « /<ws>/ ».
const dirs = new Map();
let rootPath = "/";

// Fournis par initTree : ouvrir un fichier, remettre l'ancre à l'onglet actif.
let openPath = () => {};
let syncHash = () => {};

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
  if (entry.path === state.currentPath) {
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
export async function revealPath(path) {
  if (!path.startsWith(rootPath)) {
    return null;
  }
  for (const dirPath of ancestors(path).filter((dir) => dir.startsWith(rootPath))) {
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
export async function revealDir(path) {
  showTreeForReveal();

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

export function markCurrent(path) {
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
export async function refreshTree() {
  await fillDir(rootPath);
  if (state.currentPath) {
    markCurrent(state.currentPath);
  }
}

// mountTree remplace l'arbre par celui d'un workspace, enraciné en root
// (« /<ws>/ »), et le déplie.
export async function mountTree(root) {
  rootPath = root;
  dirs.clear();
  const rootGroup = document.createElement("ul");
  rootGroup.setAttribute("role", "group");
  treeRoot.replaceChildren(rootGroup);
  dirs.set(root, { li: treeRoot, group: rootGroup, depth: 0, loaded: false, expanded: false });
  await expandDir(root);
}

// initTree pose les écouteurs de l'arbre. hooks.openPath ouvre un fichier
// (chemin, mode d'openTab) ; hooks.syncHash remet l'ancre à l'onglet actif.
export function initTree(hooks) {
  openPath = hooks.openPath;
  syncHash = hooks.syncHash;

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
      // rend définitif (dblclick, plus haut).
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
}
