import { test } from "node:test";
import assert from "node:assert/strict";

import {
  ancestors,
  baseName,
  clampSideWidth,
  decodePath,
  encodePath,
  hashToPath,
  parseLayout,
  pathToHash,
  resolveLink,
  revealLayout,
} from "../logic.mjs";

test("encodePath et decodePath se répondent", () => {
  const path = "/docs/un fichier é#?.md";
  assert.equal(encodePath(path), "/docs/un%20fichier%20%C3%A9%23%3F.md");
  assert.equal(decodePath(encodePath(path)), path);
  assert.equal(decodePath("/a/%E0%A4%A.md"), "/a/%E0%A4%A.md");
});

test("hashToPath lit l'ancre de l'onglet actif", () => {
  assert.equal(hashToPath("#/a/b.md"), "/a/b.md");
  assert.equal(hashToPath("#/a%20b/"), "/a b/");
  assert.equal(hashToPath(""), null);
  assert.equal(hashToPath("#section"), null);
  assert.equal(hashToPath(pathToHash("/x y.md")), "/x y.md");
});

test("ancestors rend les répertoires à déplier", () => {
  assert.deepEqual(ancestors("/a/b/c.md"), ["/", "/a/", "/a/b/"]);
  assert.deepEqual(ancestors("/c.md"), ["/"]);
  assert.deepEqual(ancestors("/a/b/"), ["/", "/a/", "/a/b/"]);
});

test("baseName rend le dernier segment", () => {
  assert.equal(baseName("/a/b.md"), "b.md");
  assert.equal(baseName("/a/b/"), "b");
  assert.equal(baseName("/"), "/");
});

test("resolveLink résout un lien relatif depuis le chemin de la page", () => {
  assert.deepEqual(resolveLink("/docs/a.md", "b.md"), { path: "/docs/b.md", query: "", fragment: "" });
  assert.deepEqual(resolveLink("/docs/sub/a.md", "../b.md#titre"), {
    path: "/docs/b.md",
    query: "",
    fragment: "#titre",
  });
  assert.deepEqual(resolveLink("/docs/a.md", "/racine.toml?raw"), {
    path: "/racine.toml",
    query: "?raw",
    fragment: "",
  });
  assert.deepEqual(resolveLink("/docs/a.md", "./un%20fichier.md"), {
    path: "/docs/un fichier.md",
    query: "",
    fragment: "",
  });
  assert.deepEqual(resolveLink("/un dossier/a.md", "b.md"), {
    path: "/un dossier/b.md",
    query: "",
    fragment: "",
  });
  assert.deepEqual(resolveLink("/docs/a.md", "#ancre"), { path: "/docs/a.md", query: "", fragment: "#ancre" });
  assert.deepEqual(resolveLink("/a.md", "../../../etc/passwd"), { path: "/etc/passwd", query: "", fragment: "" });
});

test("parseLayout rend la disposition gardée, par défaut à droite et visible", () => {
  assert.deepEqual(parseLayout(null), { side: "right", hidden: false, width: 300 });
  assert.deepEqual(parseLayout("{pas du json"), { side: "right", hidden: false, width: 300 });
  assert.deepEqual(parseLayout('{"side":"left","hidden":true,"width":420}'), { side: "left", hidden: true, width: 420 });
  assert.deepEqual(parseLayout('{"side":"haut","hidden":"oui","width":"large"}'), { side: "right", hidden: false, width: 300 });
  assert.equal(parseLayout('{"width":20}').width, 160);
  assert.equal(parseLayout('{"width":5000}').width, 900);
});

test("clampSideWidth borne la largeur de l'arbre", () => {
  assert.equal(clampSideWidth(350.4, 1600), 350);
  assert.equal(clampSideWidth(50, 1600), 160);
  assert.equal(clampSideWidth(2000, 1600), 900);
  assert.equal(clampSideWidth(800, 1000), 760); // 240 px gardés au contenu
  assert.equal(clampSideWidth(300, 300), 160); // jamais sous le minimum
});

test("resolveLink écarte les liens qui sortent de mdview", () => {
  for (const href of ["https://example.com/", "mailto:a@b.c", "//autre.hote/x", "javascript:alert(1)", "", undefined]) {
    assert.equal(resolveLink("/docs/a.md", href), null, String(href));
  }
});

test("revealLayout montre l'arbre, ou ouvre le tiroir sur écran étroit", () => {
  const hidden = { side: "right", hidden: true, width: 300 };
  const shown = { side: "left", hidden: false, width: 300 };
  assert.deepEqual(revealLayout(hidden, false), { hidden: false, drawerOpen: false });
  assert.deepEqual(revealLayout(shown, false), { hidden: false, drawerOpen: false });
  assert.deepEqual(revealLayout(hidden, true), { hidden: true, drawerOpen: true });
  assert.deepEqual(revealLayout(shown, true), { hidden: false, drawerOpen: true });
});
