import { test } from "node:test";
import assert from "node:assert/strict";

import {
  activateTab,
  activeTab,
  closeTab,
  dropIndex,
  emptyTabs,
  moveTab,
  navigateTab,
  openTab,
  pinTab,
  restoreTabs,
  serializeTabs,
} from "../logic.mjs";

const paths = (state) => state.tabs.map((tab) => tab.path);
const previews = (state) => state.tabs.filter((tab) => tab.preview).map((tab) => tab.path);

function threePinned() {
  let s = emptyTabs();
  for (const p of ["/a.md", "/b.md", "/c.md"]) {
    s = openTab(s, p, "pinned");
  }
  return s;
}

test("un clic ouvre en aperçu, le clic suivant remplace l'aperçu", () => {
  let s = openTab(emptyTabs(), "/a.md", "preview");
  assert.deepEqual(paths(s), ["/a.md"]);
  assert.deepEqual(previews(s), ["/a.md"]);
  s = openTab(s, "/b.md", "preview");
  assert.deepEqual(paths(s), ["/b.md"]);
  assert.deepEqual(previews(s), ["/b.md"]);
  assert.equal(activeTab(s).path, "/b.md");
});

test("l'aperçu s'ouvre à côté des onglets définitifs, et revient à sa place", () => {
  let s = activateTab(threePinned(), 1);
  s = openTab(s, "/x.md", "preview");
  assert.deepEqual(paths(s), ["/a.md", "/x.md", "/b.md", "/c.md"]);
  s = activateTab(s, 3);
  s = openTab(s, "/y.md", "preview");
  assert.deepEqual(paths(s), ["/a.md", "/y.md", "/b.md", "/c.md"]);
  assert.equal(activeTab(s).path, "/y.md");
});

test("un double-clic rend l'onglet définitif", () => {
  let s = openTab(emptyTabs(), "/a.md", "preview");
  s = openTab(s, "/a.md", "pinned");
  assert.deepEqual(previews(s), []);
  s = openTab(s, "/b.md", "preview");
  assert.deepEqual(paths(s), ["/a.md", "/b.md"]);
  s = pinTab(s, s.active);
  s = openTab(s, "/c.md", "preview");
  assert.deepEqual(paths(s), ["/a.md", "/b.md", "/c.md"]);
  assert.deepEqual(previews(s), ["/c.md"]);
});

test("ouvrir un onglet déjà ouvert l'active sans doublon", () => {
  let s = threePinned();
  s = openTab(s, "/a.md", "preview");
  assert.deepEqual(paths(s), ["/a.md", "/b.md", "/c.md"]);
  assert.equal(activeTab(s).path, "/a.md");
  assert.deepEqual(previews(s), []); // un onglet définitif ne redevient pas aperçu
  s = openTab(s, "/b.md", "pinned");
  assert.deepEqual(paths(s), ["/a.md", "/b.md", "/c.md"]);
  assert.equal(activeTab(s).path, "/b.md");
});

test("un lien suivi remplace l'onglet courant ; Ctrl+clic ouvre un onglet définitif", () => {
  let s = activateTab(threePinned(), 2);
  const id = s.active;
  s = openTab(s, "/lien.md", "current");
  assert.deepEqual(paths(s), ["/a.md", "/lien.md", "/c.md"]);
  assert.equal(s.active, id);
  s = openTab(s, "/nouveau.md", "pinned");
  assert.deepEqual(paths(s), ["/a.md", "/lien.md", "/nouveau.md", "/c.md"]);
  assert.deepEqual(previews(s), []);
  assert.deepEqual(paths(openTab(emptyTabs(), "/seul.md", "current")), ["/seul.md"]);
});

test("fermer l'actif active le voisin", () => {
  let s = activateTab(threePinned(), 2);
  s = closeTab(s, 2);
  assert.deepEqual(paths(s), ["/a.md", "/c.md"]);
  assert.equal(activeTab(s).path, "/c.md"); // voisin de droite
  s = closeTab(s, 3);
  assert.equal(activeTab(s).path, "/a.md"); // de gauche à défaut
  s = closeTab(s, 1);
  assert.equal(s.active, null);
  assert.deepEqual(paths(s), []);
});

test("fermer un onglet inactif garde l'actif", () => {
  let s = threePinned();
  s = closeTab(s, 1);
  assert.equal(activeTab(s).path, "/c.md");
  assert.equal(closeTab(s, 99), s);
});

test("navigateTab suit une navigation dans la page", () => {
  const s = navigateTab(threePinned(), 2, "/ailleurs.md");
  assert.deepEqual(paths(s), ["/a.md", "/ailleurs.md", "/c.md"]);
});

test("sérialisation et restauration, aperçu compris", () => {
  let s = activateTab(threePinned(), 2);
  s = openTab(s, "/apercu.md", "preview");
  s = activateTab(s, 2);
  const restored = restoreTabs(serializeTabs(s));
  assert.deepEqual(paths(restored), ["/a.md", "/b.md", "/apercu.md", "/c.md"]);
  assert.deepEqual(previews(restored), ["/apercu.md"]);
  assert.equal(activeTab(restored).path, "/b.md");
  assert.equal(restored.nextId, 5);

  assert.deepEqual(paths(restoreTabs(null)), []);
  assert.deepEqual(paths(restoreTabs("{pas du json")), []);
  const dirty = restoreTabs(JSON.stringify({ paths: ["/a.md", "/a.md", "rel.md", "/dir/", 3, "/b.md"], active: 5 }));
  assert.deepEqual(paths(dirty), ["/a.md", "/b.md"]);
  assert.equal(activeTab(dirty).path, "/b.md");
  assert.deepEqual(previews(dirty), []);
});

test("moveTab déplace un onglet, actif et aperçu inchangés", () => {
  let s = activateTab(threePinned(), 2);
  s = openTab(s, "/apercu.md", "preview"); // a, b, apercu, c ; actif : apercu
  const active = s.active;
  let moved = moveTab(s, 4, 0);
  assert.deepEqual(paths(moved), ["/apercu.md", "/a.md", "/b.md", "/c.md"]);
  assert.equal(moved.active, active);
  assert.deepEqual(previews(moved), ["/apercu.md"]);
  moved = moveTab(s, 1, 3);
  assert.deepEqual(paths(moved), ["/b.md", "/apercu.md", "/c.md", "/a.md"]);
  assert.deepEqual(paths(moveTab(s, 1, 99)), ["/b.md", "/apercu.md", "/c.md", "/a.md"]); // borné à droite
  assert.deepEqual(paths(moveTab(s, 3, -5)), ["/c.md", "/a.md", "/b.md", "/apercu.md"]); // borné à gauche
  assert.equal(moveTab(s, 2, 1), s); // déjà à sa place
  assert.equal(moveTab(s, 99, 0), s); // id inconnu
});

test("dropIndex place l'onglet d'après le milieu des autres", () => {
  const centers = [50, 150, 250];
  assert.equal(dropIndex(centers, 10), 0);
  assert.equal(dropIndex(centers, 51), 1);
  assert.equal(dropIndex(centers, 200), 2);
  assert.equal(dropIndex(centers, 400), 3);
  assert.equal(dropIndex([], 100), 0);
});

test("l'ordre choisi survit à la sérialisation", () => {
  let s = activateTab(threePinned(), 2);
  s = openTab(s, "/apercu.md", "preview");
  s = moveTab(s, 3, 0);
  const restored = restoreTabs(serializeTabs(s));
  assert.deepEqual(paths(restored), ["/c.md", "/a.md", "/b.md", "/apercu.md"]);
  assert.deepEqual(previews(restored), ["/apercu.md"]);
  assert.equal(activeTab(restored).path, "/apercu.md");
});
