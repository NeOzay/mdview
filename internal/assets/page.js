// Pages ouvertes dans les onglets : navigation suivie, raccourcis relayés au
// shell, liens interceptés, chemins cités reliés.
import {
  absoluteCited,
  decodePath,
  encodePath,
  hashToPath,
  homeOf,
  navigateTab,
  resolveLink,
  rootLink,
  servedDirs,
  splitWsPath,
  stripWs,
  toServedPath,
  wsForAbsolute,
} from "./logic.mjs";
import { isShortcut } from "./dom.js";
import { toggleTree } from "./layout.js";
import { frames, state } from "./state.js";
import { openPath, setTabs } from "./tabs.js";
import { currentTheme, themeFrame } from "./theme.js";

// Fourni par initPage : ouvre la recherche par nom.
let openPalette = () => {};

// onFrameLoad suit une navigation faite dans la page d'un onglet.
export function onFrameLoad(id, frame) {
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
    // Un répertoire a mené au shell (/w/x/ → /#/w/x/) : il se révèle dans
    // l'arbre, la page précédente revient.
    const dir = hashToPath(location.hash);
    frame.contentWindow.history.back();
    if (dir) {
      openPath(dir, "preview");
    }
    return;
  }

  themeFrame(frame, currentTheme());
  wireFrame(frame);
  const path = decodePath(location.pathname);
  if (frame.dataset.path !== path) {
    frame.dataset.path = path;
    setTabs(navigateTab(state.tabs, id, path));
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
    if (target && !link.dataset.mdviewWs) {
      // Un lien absolu-racine reste dans le workspace de la page ; un chemin
      // cité relié à un autre workspace porte déjà le sien.
      target.path = rootLink(splitWsPath(pagePath()).ws, target.path);
    }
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
// Les blocs de code (pre) ne sont jamais lus. toServedPath juge sous la
// racine du workspace courant ; le lien posé porte le préfixe /<ws>. Un
// chemin absolu sous la racine d'un autre workspace se relie après
// /api/resolve, jamais sans : le serveur dit s'il est servi.

let servedFiles = new Set();
let servedDirSet = new Set();

// resolved garde, par chemin absolu, la promesse de son URL dans un autre
// workspace (null s'il n'est pas servi) ; vidé quand la liste change.
let resolved = new Map();

function resolveAbsolute(abs) {
  if (!resolved.has(abs)) {
    resolved.set(
      abs,
      fetch("/api/resolve?path=" + encodeURIComponent(abs))
        .then((response) => (response.ok ? response.json() : null))
        .then((reply) => reply?.url || null)
        .catch(() => null),
    );
  }
  return resolved.get(abs);
}

// otherWorkspace dit si un chemin absolu tombe, au plus long préfixe, sous
// la racine d'un autre workspace que ws.
function otherWorkspace(ws, abs) {
  const owner = wsForAbsolute(state.workspaces, abs);
  return owner !== null && owner !== ws;
}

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
function linkPaths(doc, fullPath) {
  const body = doc.querySelector(".markdown-body");
  const ws = state.ws;
  const pagePath = stripWs(ws, fullPath);
  if (!body || servedFiles.size === 0 || pagePath === null) {
    return;
  }
  if (!doc.getElementById("mdview-path-style")) {
    const style = doc.createElement("style");
    style.id = "mdview-path-style";
    style.textContent = pathStyle;
    doc.head.append(style);
  }
  // Le répertoire personnel se déduit de la racine courante, sinon de celle
  // d'un autre workspace : une racine hors de /home ne le dit pas.
  const home = [state.root, ...state.workspaces.map((w) => w.root)].map(homeOf).find(Boolean) || "";
  const context = { pagePath, root: state.root, home, files: servedFiles, dirs: servedDirSet };
  const wrap = (node, target, otherWs) => {
    const link = doc.createElement("a");
    link.className = "mdview-path";
    link.href = encodePath(target);
    link.title = target;
    if (otherWs) {
      link.dataset.mdviewWs = splitWsPath(target).ws;
    }
    node.replaceWith(link);
    link.append(node);
  };
  // linkElsewhere relie node, après /api/resolve, à un chemin absolu dont un
  // autre workspace est le plus long préfixe, même sous la racine courante
  // (un worktree dans son dépôt) ; prepare rend le nœud à envelopper au
  // moment du lien. Il dit s'il a pris le chemin.
  const linkElsewhere = (node, text, prepare) => {
    const abs = absoluteCited(text, context.home);
    if (!abs || !otherWorkspace(ws, abs)) {
      return false;
    }
    resolveAbsolute(abs).then((url) => {
      if (url && node.isConnected && !node.closest("a") && !node.querySelector("a")) {
        wrap(prepare(), url, true);
      }
    });
    return true;
  };
  for (const code of body.querySelectorAll("code")) {
    if (code.closest("pre, a")) {
      continue;
    }
    if (linkElsewhere(code, code.textContent, () => code)) {
      continue;
    }
    const target = toServedPath(code.textContent, context);
    if (target) {
      wrap(code, "/" + ws + target, false);
    }
  }
  // Une valeur chaîne du front matter n'est pas en code : la cellule entière
  // est le candidat.
  const spanOf = (cell) => {
    const text = doc.createElement("span");
    text.textContent = cell.textContent;
    cell.replaceChildren(text);
    return text;
  };
  for (const cell of body.querySelectorAll(".frontmatter td")) {
    if (cell.childElementCount !== 0) {
      continue;
    }
    if (linkElsewhere(cell, cell.textContent, () => spanOf(cell))) {
      continue;
    }
    const target = toServedPath(cell.textContent, context);
    if (target) {
      wrap(spanOf(cell), "/" + ws + target, false);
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

// setServedFiles prend la liste des fichiers servis du workspace courant,
// chemins sous sa racine, et relie de nouveau les pages ouvertes.
export function setServedFiles(files) {
  servedFiles = new Set(files);
  servedDirSet = servedDirs(files);
  resolved = new Map();
  relinkFrames();
}

// initPage reçoit hooks.openPalette, que Ctrl+P appelle depuis une page.
export function initPage(hooks) {
  openPalette = hooks.openPalette;
}
