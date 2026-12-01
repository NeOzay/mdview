// Recherche par nom (Ctrl+P).
import { searchFiles, stripWs } from "./logic.mjs";
import { setIcon } from "./dom.js";
import { closeDrawer } from "./layout.js";
import { setServedFiles } from "./page.js";
import { state } from "./state.js";
import { openPath } from "./tabs.js";

const palette = document.getElementById("palette");
const paletteInput = document.getElementById("palette-input");
const paletteList = document.getElementById("palette-list");
const paletteNote = document.getElementById("palette-note");
const searchOpen = document.getElementById("search-open");

let fileList = [];
let fileListTruncated = false;
let results = [];
let selected = 0;

// loadFiles charge la liste plate des fichiers du workspace courant : à
// l'entrée dans un workspace, et à chaque changement de l'arborescence. La
// liste est gardée sous la racine, sans préfixe : la recherche ne compte pas
// les lettres du workspace.
export async function loadFiles() {
  const ws = state.ws;
  try {
    const response = await fetch("/api/files?ws=" + encodeURIComponent(ws));
    if (!response.ok || ws !== state.ws) {
      return;
    }
    const data = await response.json();
    if (ws !== state.ws) {
      return;
    }
    fileList = data.files.map((path) => stripWs(ws, path)).filter(Boolean);
    fileListTruncated = data.truncated;
    setServedFiles(fileList);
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

export function openPalette() {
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
    openPath("/" + state.ws + result.path, mode);
  }
}

export function initPalette() {
  setIcon(searchOpen, "search");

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
}
