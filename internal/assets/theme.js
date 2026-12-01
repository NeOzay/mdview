// Thème clair ou sombre, porté du shell dans les pages ouvertes.
import { setIcon, themeToggle } from "./dom.js";
import { frames } from "./state.js";

export function currentTheme() {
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
export function themeFrame(frame, theme) {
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

export function initTheme() {
  themeToggle.addEventListener("click", () => {
    applyTheme(currentTheme() === "dark" ? "light" : "dark", true);
  });
  applyTheme(currentTheme(), false);
}
