// Logique pure du shell de mdview : aucun accès au DOM, testée par
// `node --test internal/assets/tests/`.

// encodePath encode chaque segment d'un chemin de fichier pour une URL.
export function encodePath(path) {
  return path.split("/").map(encodeURIComponent).join("/");
}

// decodePath défait encodePath ; un segment mal encodé reste tel quel.
export function decodePath(path) {
  return path
    .split("/")
    .map((segment) => {
      try {
        return decodeURIComponent(segment);
      } catch {
        return segment;
      }
    })
    .join("/");
}

// ---- Workspaces ----
//
// Tout chemin du shell porte son workspace en premier segment :
// /<ws>/<chemin sous la racine>. L'arbre, les onglets, les liens et les
// messages du serveur le portent tel quel.

// splitWsPath sépare un chemin en { ws, rest } : « /w/a/b.md » rend
// { ws: "w", rest: "/a/b.md" }, « /w » rend { ws: "w", rest: "/" }.
export function splitWsPath(path) {
  const trimmed = String(path ?? "").replace(/^\//, "");
  const cut = trimmed.indexOf("/");
  if (cut < 0) {
    return { ws: trimmed, rest: "/" };
  }
  return { ws: trimmed.slice(0, cut), rest: trimmed.slice(cut) };
}

// wsRoot rend le chemin de la racine d'un workspace : « /<ws>/ ».
export function wsRoot(ws) {
  return "/" + ws + "/";
}

// stripWs rend le chemin sous la racine d'un chemin du workspace ws, ou null
// s'il n'est pas dans ce workspace.
export function stripWs(ws, path) {
  const root = wsRoot(ws);
  return path.startsWith(root) ? path.slice(root.length - 1) : null;
}

// rootLink garde dans le workspace de la page un lien résolu qui en sort :
// un lien absolu-racine « /docs/a.md » d'une page de w désigne /w/docs/a.md.
export function rootLink(ws, path) {
  return stripWs(ws, path) === null ? "/" + ws + path : path;
}

// tabsKey rend la clé localStorage des onglets d'un workspace.
export function tabsKey(ws) {
  return "mdview-tabs:" + ws;
}

// wsForAbsolute rend l'identifiant du workspace dont la racine est le plus
// long préfixe d'un chemin absolu, ou null. roots : [{ id, root }].
export function wsForAbsolute(roots, abs) {
  let best = null;
  let bestLength = -1;
  for (const { id, root } of roots) {
    const base = root.endsWith("/") ? root.slice(0, -1) : root;
    if ((abs === base || abs.startsWith(base + "/")) && base.length > bestLength) {
      best = id;
      bestLength = base.length;
    }
  }
  return best;
}

// hashToPath lit le chemin de l'ancre : « #/w/a/b.md » rend « /w/a/b.md »,
// « #/w » la racine « /w/ ». Une ancre vide, sans « / » ou sans workspace
// rend null.
export function hashToPath(hash) {
  const raw = (hash || "").replace(/^#/, "");
  if (!raw.startsWith("/")) {
    return null;
  }
  const path = decodePath(raw);
  const { ws, rest } = splitWsPath(path);
  if (!ws) {
    return null;
  }
  return "/" + ws + rest;
}

// pathToHash écrit l'ancre d'un chemin.
export function pathToHash(path) {
  return "#" + encodePath(path);
}

// ancestors rend les répertoires à déplier pour montrer un chemin, racine
// comprise : « /a/b/c.md » rend ["/", "/a/", "/a/b/"].
export function ancestors(path) {
  const parts = path.split("/").filter(Boolean);
  if (!path.endsWith("/")) {
    parts.pop();
  }
  const dirs = ["/"];
  let current = "/";
  for (const part of parts) {
    current += part + "/";
    dirs.push(current);
  }
  return dirs;
}

// baseName rend le dernier segment d'un chemin, « / » final ignoré.
export function baseName(path) {
  const parts = path.split("/").filter(Boolean);
  return parts.length ? parts[parts.length - 1] : "/";
}

// Largeurs de l'arbre, en pixels.
export const defaultSideWidth = 300;
export const minSideWidth = 160;
export const maxSideWidth = 900;

// clampSideWidth borne la largeur demandée à la poignée : jamais moins de
// minSideWidth, et toujours 240 px laissés au contenu.
export function clampSideWidth(width, viewportWidth) {
  const max = Math.max(minSideWidth, Math.min(maxSideWidth, viewportWidth - 240));
  return Math.round(Math.min(Math.max(width, minSideWidth), max));
}

// parseLayout lit la disposition gardée du shell : côté de l'arbre et arbre
// masqué. Une valeur absente ou illisible rend la disposition par défaut.
export function parseLayout(stored) {
  const layout = { side: "right", hidden: false, width: defaultSideWidth };
  let value;
  try {
    value = JSON.parse(stored);
  } catch {
    return layout;
  }
  if (value && typeof value === "object") {
    if (value.side === "left" || value.side === "right") {
      layout.side = value.side;
    }
    if (typeof value.hidden === "boolean") {
      layout.hidden = value.hidden;
    }
    if (Number.isFinite(value.width)) {
      layout.width = Math.round(Math.min(Math.max(value.width, minSideWidth), maxSideWidth));
    }
  }
  return layout;
}

// revealLayout dit comment montrer l'arbre pour y révéler un répertoire :
// sur écran large, l'arbre masqué redevient visible ; sur écran étroit, le
// tiroir s'ouvre et l'état masqué gardé reste tel quel.
export function revealLayout(layout, narrow) {
  if (narrow) {
    return { hidden: layout.hidden, drawerOpen: true };
  }
  return { hidden: false, drawerOpen: false };
}

// resolveLink résout un lien d'une page vers un fichier servi. Il rend
// { path, query, fragment }, ou null pour un lien qui sort de mdview : autre
// schéma, autre hôte, ou href vide.
export function resolveLink(pagePath, href) {
  if (!href || /^[a-z][a-z0-9+.-]*:/i.test(href) || href.startsWith("//")) {
    return null;
  }
  const base = new URL(encodePath(pagePath), "http://mdview.invalid");
  const url = new URL(href, base);
  return { path: decodePath(url.pathname), query: url.search, fragment: url.hash };
}

// ---- Chemins cités dans une page ----
//
// Un chemin écrit en code en ligne, ou en valeur du front matter, devient un
// lien quand il désigne un fichier ou un répertoire servi. La liste des
// fichiers vient de /api/files, qui écarte déjà les noms refusés : un chemin
// qui n'y est pas n'est jamais relié.

// servedDirs rend l'ensemble des répertoires ancêtres des fichiers servis,
// chacun terminé par « / », la racine exclue.
export function servedDirs(files) {
  const dirs = new Set();
  for (const file of files) {
    for (const dir of ancestors(file)) {
      if (dir !== "/") {
        dirs.add(dir);
      }
    }
  }
  return dirs;
}

// homeOf déduit le répertoire personnel de la racine servie : /home/<u> ou
// /root. Hors de ces deux, un chemin en ~/ ne résout pas.
export function homeOf(root) {
  const match = /^(\/home\/[^/]+|\/root)(\/|$)/.exec(root || "");
  return match ? match[1] : "";
}

// normalizePath résout « . » et « .. » d'un chemin absolu ; null s'il
// remonte au-dessus de la racine.
function normalizePath(path) {
  const out = [];
  for (const part of path.split("/")) {
    if (part === "" || part === ".") {
      continue;
    }
    if (part === "..") {
      if (!out.length) {
        return null;
      }
      out.pop();
    } else {
      out.push(part);
    }
  }
  return "/" + out.join("/") + (out.length && path.endsWith("/") ? "/" : "");
}

// citedPath nettoie un texte cité : guillemets et suffixe de ligne (:12,
// :12:3, #L4-L9) retirés. Il rend null pour un texte qui n'a pas la forme
// d'un chemin : vide, avec une espace, un joker ou un schéma d'URL.
function citedPath(text) {
  const p = String(text ?? "")
    .trim()
    .replace(/^["'`]+|["'`]+$/g, "");
  if (!p || /\s/.test(p) || /[{}*?<>|]/.test(p) || p.includes("://")) {
    return null;
  }
  return p.replace(/(:\d+){1,2}$/, "").replace(/#L\d+(-L?\d+)?$/, "") || null;
}

// absoluteCited rend le chemin absolu, normalisé, d'un texte cité qui
// commence par « / » ou « ~/ » (home requis), ou null : un candidat à
// /api/resolve quand il sort du workspace courant.
export function absoluteCited(text, home) {
  let p = citedPath(text);
  if (p && p.startsWith("~/")) {
    p = home ? home + p.slice(1) : null;
  }
  if (!p || !p.startsWith("/")) {
    return null;
  }
  const path = normalizePath(p);
  return path && path !== "/" ? path : null;
}

// toServedPath rend le chemin d'URL d'un texte cité dans la page pagePath, ou
// null. Le texte perd ses guillemets et son suffixe de ligne (:12, :12:3,
// #L4-L9) ; ~/ part du répertoire personnel, un chemin absolu doit être sous
// la racine ; ./ et ../ partent de la page. Un chemin nu essaie, dans
// l'ordre, la racine, le projet de la page (ce qui précède /.claude/), puis
// la page. Seul un chemin présent dans files, ou dans dirs pour un
// répertoire (rendu avec « / » final), est retenu.
export function toServedPath(text, { pagePath, root, home, files, dirs }) {
  let p = citedPath(text);
  if (!p) {
    return null;
  }

  const pageDir = pagePath.slice(0, pagePath.lastIndexOf("/") + 1);
  let candidates;
  if (p.startsWith("~/")) {
    if (!home) {
      return null;
    }
    p = home + p.slice(1);
  }
  if (p.startsWith("/")) {
    const base = root && root.endsWith("/") ? root.slice(0, -1) : root;
    if (!root || !(base === "" || p === base || p.startsWith(base + "/"))) {
      return null;
    }
    candidates = [p.slice(base.length) || "/"];
  } else if (p.startsWith("./") || p.startsWith("../")) {
    candidates = [pageDir + p];
  } else {
    candidates = ["/" + p];
    const claude = pagePath.indexOf("/.claude/");
    if (claude >= 0) {
      candidates.push(pagePath.slice(0, claude + 1) + p);
    }
    candidates.push(pageDir + p);
  }

  for (const candidate of candidates) {
    const path = normalizePath(candidate);
    if (!path || path === "/") {
      continue;
    }
    if (!path.endsWith("/") && files.has(path)) {
      return path;
    }
    const dir = path.endsWith("/") ? path : path + "/";
    if (dirs.has(dir)) {
      return dir;
    }
  }
  return null;
}

// ---- Onglets ----
//
// L'état des onglets : { tabs: [{ id, path, preview }], active: id | null,
// nextId }. Comme dans VS Code, un onglet d'aperçu (preview) est remplacé par
// le prochain fichier ouvert en aperçu ; il n'y en a qu'un à la fois. Chaque
// fonction rend un nouvel état, sans toucher à l'ancien.

// emptyTabs rend un état sans onglet.
export function emptyTabs() {
  return { tabs: [], active: null, nextId: 1 };
}

// activeTab rend l'onglet actif, ou null.
export function activeTab(state) {
  return state.tabs.find((tab) => tab.id === state.active) ?? null;
}

function insertAfterActive(state, tab) {
  const tabs = [...state.tabs];
  const current = activeTab(state);
  const at = current ? tabs.indexOf(current) + 1 : tabs.length;
  tabs.splice(at, 0, tab);
  return { tabs, active: tab.id, nextId: state.nextId + 1 };
}

function setTab(state, id, change) {
  return { ...state, tabs: state.tabs.map((tab) => (tab.id === id ? { ...tab, ...change } : tab)) };
}

// openTab ouvre un chemin selon le mode :
// - « preview » (clic dans l'arbre) : l'onglet d'aperçu passe au chemin, ou
//   s'ouvre s'il n'y en a pas ;
// - « pinned » (double-clic, Ctrl+clic) : un onglet définitif ;
// - « current » (lien suivi dans la page) : l'onglet actif passe au chemin.
// Déjà ouvert, le chemin active son onglet, sans doublon ; ouvert en
// « pinned », son onglet devient définitif.
export function openTab(state, path, mode = "current") {
  const existing = state.tabs.find((tab) => tab.path === path);
  if (existing) {
    const next = { ...state, active: existing.id };
    return mode === "pinned" ? setTab(next, existing.id, { preview: false }) : next;
  }

  if (mode === "preview") {
    const preview = state.tabs.find((tab) => tab.preview);
    if (preview) {
      return { ...setTab(state, preview.id, { path }), active: preview.id };
    }
    return insertAfterActive(state, { id: state.nextId, path, preview: true });
  }

  const current = activeTab(state);
  if (mode === "current" && current) {
    return setTab(state, current.id, { path });
  }
  return insertAfterActive(state, { id: state.nextId, path, preview: false });
}

// pinTab rend un onglet définitif.
export function pinTab(state, id) {
  return setTab(state, id, { preview: false });
}

// navigateTab note qu'un onglet affiche un autre chemin : une navigation
// faite dans sa page.
export function navigateTab(state, id, path) {
  return setTab(state, id, { path });
}

// activateTab active un onglet ouvert.
export function activateTab(state, id) {
  return state.tabs.some((tab) => tab.id === id) ? { ...state, active: id } : state;
}

// closeTab ferme un onglet. Fermer l'actif active son voisin de droite, ou
// de gauche à défaut.
export function closeTab(state, id) {
  const index = state.tabs.findIndex((tab) => tab.id === id);
  if (index < 0) {
    return state;
  }
  const tabs = state.tabs.filter((tab) => tab.id !== id);
  let active = state.active;
  if (active === id) {
    const neighbour = tabs[index] ?? tabs[index - 1] ?? null;
    active = neighbour ? neighbour.id : null;
  }
  return { ...state, tabs, active };
}

// moveTab place un onglet à l'index donné de la liste finale, borné aux
// places existantes ; l'actif et l'aperçu restent les mêmes. Un id inconnu
// rend l'état tel quel.
export function moveTab(state, id, index) {
  const from = state.tabs.findIndex((tab) => tab.id === id);
  if (from < 0) {
    return state;
  }
  const to = Math.min(Math.max(Math.round(index), 0), state.tabs.length - 1);
  if (to === from) {
    return state;
  }
  const tabs = [...state.tabs];
  const [tab] = tabs.splice(from, 1);
  tabs.splice(to, 0, tab);
  return { ...state, tabs };
}

// dropIndex rend la place d'insertion d'un onglet lâché en x : le nombre
// d'onglets dont le milieu est à gauche de x. centers donne, dans l'ordre,
// le milieu des autres onglets ; le résultat sert d'index à moveTab.
export function dropIndex(centers, x) {
  let index = 0;
  while (index < centers.length && centers[index] < x) {
    index++;
  }
  return index;
}

// serializeTabs écrit les onglets pour localStorage : les chemins dans
// l'ordre, la place de l'actif et celle de l'aperçu.
export function serializeTabs(state) {
  const current = activeTab(state);
  return JSON.stringify({
    paths: state.tabs.map((tab) => tab.path),
    active: current ? state.tabs.indexOf(current) : -1,
    preview: state.tabs.findIndex((tab) => tab.preview),
  });
}

// restoreTabs relit serializeTabs. Une valeur illisible rend un état vide ;
// un chemin invalide ou en double est écarté.
export function restoreTabs(stored) {
  let value;
  try {
    value = JSON.parse(stored);
  } catch {
    return emptyTabs();
  }
  if (!value || !Array.isArray(value.paths)) {
    return emptyTabs();
  }
  let state = emptyTabs();
  let activeId = null;
  value.paths.forEach((path, index) => {
    if (typeof path !== "string" || !path.startsWith("/") || path.endsWith("/")) {
      return;
    }
    if (state.tabs.some((tab) => tab.path === path)) {
      return;
    }
    const preview = index === value.preview && !state.tabs.some((tab) => tab.preview);
    state = insertAfterActive(state, { id: state.nextId, path, preview });
    if (index === value.active) {
      activeId = state.active;
    }
  });
  if (activeId !== null) {
    state = { ...state, active: activeId };
  }
  return state;
}

// ---- Recherche par nom ----
//
// Correspondance par sous-séquence, comme le Ctrl+P de VS Code : les lettres
// de la requête apparaissent dans l'ordre, pas forcément côte à côte. Une
// requête à plusieurs mots (séparés par des espaces) exige chacun, dans
// n'importe quel ordre. Un mot trouvé dans le nom de fichier compte plus que
// dans le reste du chemin.

export const maxResults = 50;

function isBoundary(text, index) {
  if (index === 0) {
    return true;
  }
  const before = text[index - 1];
  const here = text[index];
  return "/._- ".includes(before) || (before === before.toLowerCase() && here !== here.toLowerCase());
}

// matchTerm cherche un mot dans text à partir de offset ; rend { score,
// indices } ou null.
function matchTerm(term, text, offset) {
  const lower = text.toLowerCase();
  const indices = [];
  let score = 0;
  let from = offset;
  let previous = -2;
  for (const char of term) {
    let at = lower.indexOf(char, from);
    if (at < 0) {
      return null;
    }
    // Une lettre en début de mot un peu plus loin vaut mieux qu'une lettre
    // perdue au milieu d'un mot.
    if (at !== previous + 1 && !isBoundary(text, at)) {
      let probe = lower.indexOf(char, at + 1);
      while (probe >= 0 && !isBoundary(text, probe)) {
        probe = lower.indexOf(char, probe + 1);
      }
      if (probe >= 0 && probe - at < 12) {
        at = probe;
      }
    }
    score += 10;
    if (at === previous + 1) {
      score += 15;
    }
    if (isBoundary(text, at)) {
      score += 20;
    }
    score -= Math.min(at - from, 10);
    indices.push(at);
    previous = at;
    from = at + 1;
  }
  return { score, indices };
}

// scorePath rend le score d'un chemin pour une requête, et les positions des
// lettres trouvées ; null s'il ne correspond pas.
export function scorePath(query, path) {
  const terms = query.toLowerCase().split(/\s+/).filter(Boolean);
  if (terms.length === 0) {
    return null;
  }
  const nameStart = path.lastIndexOf("/") + 1;
  let total = 0;
  const indices = new Set();
  for (const term of terms) {
    const inName = matchTerm(term, path, nameStart);
    const match = inName ? { score: inName.score + 100, indices: inName.indices } : matchTerm(term, path, 0);
    if (!match) {
      return null;
    }
    total += match.score;
    for (const index of match.indices) {
      indices.add(index);
    }
  }
  return { score: total - path.length * 0.1, indices: [...indices].sort((a, b) => a - b) };
}

// searchFiles rend au plus limit résultats { path, score, indices }, du
// meilleur au moins bon ; une requête vide n'en rend aucun.
export function searchFiles(query, files, limit = maxResults) {
  if (!query.trim()) {
    return [];
  }
  const results = [];
  for (const path of files) {
    const match = scorePath(query, path);
    if (match) {
      results.push({ path, ...match });
    }
  }
  results.sort((a, b) => b.score - a.score || a.path.length - b.path.length || (a.path < b.path ? -1 : 1));
  return results.slice(0, limit);
}
