import { test } from "node:test";
import assert from "node:assert/strict";

import { maxResults, scorePath, searchFiles } from "../logic.mjs";

const files = [
  "/.claude/implementation/mdview-pipeline.brief.md",
  "/.claude/implementation/mdview-pipeline.md",
  "/.claude/plans/greedy-snacking-milner.md",
  "/internal/server/server.go",
  "/internal/server/security.go",
  "/internal/assets/app.js",
  "/README.md",
  "/brief/notes.md",
];

const paths = (results) => results.map((r) => r.path);

test("un fragment du nom trouve le Brief du Chantier", () => {
  for (const query of ["mdvbrf", "brf mdv", "pipeline brief", "BRIEF"]) {
    assert.ok(paths(searchFiles(query, files)).includes("/.claude/implementation/mdview-pipeline.brief.md"), query);
  }
  assert.equal(searchFiles("mdvbrf", files)[0].path, "/.claude/implementation/mdview-pipeline.brief.md");
});

test("le nom de fichier l'emporte sur le chemin", () => {
  // « brief » est le nom du Brief, mais seulement un répertoire de notes.md.
  const results = paths(searchFiles("brief", files));
  assert.equal(results[0], "/.claude/implementation/mdview-pipeline.brief.md");
  assert.ok(results.indexOf("/brief/notes.md") > 0);
  assert.equal(paths(searchFiles("server", files))[0], "/internal/server/server.go");
});

test("les débuts de mot comptent", () => {
  assert.equal(paths(searchFiles("sec", files))[0], "/internal/server/security.go");
  assert.equal(paths(searchFiles("appjs", files))[0], "/internal/assets/app.js");
});

test("rien ne correspond hors sous-séquence", () => {
  assert.equal(scorePath("zzz", "/README.md"), null);
  assert.equal(scorePath("dmr", "/README.md"), null); // lettres dans le désordre
  assert.deepEqual(searchFiles("readme xyz", files), []);
});

test("les positions trouvées servent au surlignage", () => {
  const match = scorePath("rdm", "/README.md");
  assert.deepEqual(
    match.indices.map((i) => "/README.md"[i].toLowerCase()),
    ["r", "d", "m"],
  );
});

test(`${maxResults} résultats au plus`, () => {
  const many = Array.from({ length: 200 }, (_, i) => `/dossier/fichier-${i}.md`);
  assert.equal(searchFiles("fichier", many).length, maxResults);
  assert.equal(searchFiles("fichier", many, 5).length, 5);
});

test("requête vide : aucun résultat", () => {
  assert.deepEqual(searchFiles("", files), []);
  assert.deepEqual(searchFiles("   ", files), []);
});
