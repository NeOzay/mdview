import { test } from "node:test";
import assert from "node:assert/strict";

import {
  activateTab,
  activeTab,
  closeTab,
  emptyTabs,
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
