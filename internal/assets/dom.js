// Éléments du shell, icônes et raccourcis clavier, partagés par les modules.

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

export function setIcon(button, name, label) {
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

export function isShortcut(event, key) {
  return (event.ctrlKey || event.metaKey) && !event.altKey && event.key.toLowerCase() === key;
}

export const treeRoot = document.getElementById("tree");
export const content = document.getElementById("content");
export const empty = document.getElementById("empty");
export const tabBar = document.getElementById("tabs");
export const themeToggle = document.getElementById("theme-toggle");
export const app = document.getElementById("app");
export const treeToggle = document.getElementById("tree-toggle");
export const sideToggle = document.getElementById("side-toggle");
export const resizer = document.getElementById("side-resizer");
export const bar = document.getElementById("bar");
export const sideHead = document.getElementById("side-head");
export const actions = document.getElementById("actions");
export const backdrop = document.getElementById("backdrop");
export const wsButton = document.getElementById("ws-button");
export const wsMenu = document.getElementById("ws-menu");
