// Panneau Chantier.
//
// Les Suivis en cours ou bloqués, avec leurs liens Suivi, Brief, Plan et
// dernier audit. Un lien vide se grise.
import { state } from "./state.js";
import { openPath } from "./tabs.js";

const chantiers = document.getElementById("chantiers");
const chantierList = document.getElementById("chantier-list");
const chantiersKey = "mdview-chantiers-open";

// loadChantiers relit le panneau pour le workspace courant.
export async function loadChantiers() {
  const ws = state.ws;
  let list;
  try {
    const response = await fetch("/api/chantiers?ws=" + encodeURIComponent(ws));
    if (!response.ok) {
      return;
    }
    list = await response.json();
  } catch {
    return;
  }
  if (ws !== state.ws) {
    return; // le shell a changé de workspace entre-temps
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

export function initChantiers() {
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
}
