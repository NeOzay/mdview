// Disposition : côté de l'arbre, arbre masqué, largeur, tiroir sur écran
// étroit.
import { clampSideWidth, defaultSideWidth, parseLayout, revealLayout } from "./logic.mjs";
import { actions, app, backdrop, bar, resizer, setIcon, sideHead, sideToggle, treeToggle } from "./dom.js";

// Sous 768 px, l'arbre est un tiroir : fermé par défaut, ouvert par le
// bouton de la barre, refermé à l'ouverture d'un fichier.
const narrowQuery = window.matchMedia("(max-width: 767px)");
let drawerOpen = false;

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

export function toggleTree() {
  if (narrowQuery.matches) {
    drawerOpen = !drawerOpen;
    applyLayout(false);
    return;
  }
  layout.hidden = !layout.hidden;
  applyLayout(true);
}

export function closeDrawer() {
  if (drawerOpen) {
    drawerOpen = false;
    applyLayout(false);
  }
}

// showTreeForReveal rend l'arbre visible, ou ouvre le tiroir, pour y
// révéler un chemin.
export function showTreeForReveal() {
  const next = revealLayout(layout, narrowQuery.matches);
  const persist = next.hidden !== layout.hidden;
  layout.hidden = next.hidden;
  drawerOpen = next.drawerOpen;
  applyLayout(persist);
}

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

export function initLayout() {
  backdrop.addEventListener("click", closeDrawer);
  narrowQuery.addEventListener("change", () => applyLayout(false));

  treeToggle.addEventListener("click", toggleTree);
  setIcon(sideToggle, "swap");
  sideToggle.addEventListener("click", () => {
    layout.side = layout.side === "right" ? "left" : "right";
    applyLayout(true);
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
  resizer.addEventListener("pointerup", endResize);
  resizer.addEventListener("pointercancel", endResize);
  resizer.addEventListener("dblclick", () => {
    layout.width = defaultSideWidth;
    applyLayout(true);
  });

  applyLayout(false);
}
