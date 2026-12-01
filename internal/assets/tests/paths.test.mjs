import { test } from "node:test";
import assert from "node:assert/strict";

import { absoluteCited, homeOf, servedDirs, toServedPath } from "../logic.mjs";

const files = new Set([
  "/README.md",
  "/internal/assets/app.js",
  "/internal/assets/logic.mjs",
  "/proj/.claude/implementation/suivi.md",
  "/proj/.claude/plans/plan.md",
  "/proj/docs/guide.md",
  // Un même chemin nu « notes.md » existe à la racine, dans le projet et à côté de la page.
  "/notes.md",
  "/proj/notes.md",
  "/proj/.claude/implementation/notes.md",
  "/proj/seul-projet.md",
  "/proj/.claude/implementation/seul-page.md",
]);
const dirs = servedDirs(files);
const root = "/home/ben/depot";
const ctx = { pagePath: "/proj/.claude/implementation/suivi.md", root, home: homeOf(root), files, dirs };
const resolve = (text, extra = {}) => toServedPath(text, { ...ctx, ...extra });

test("servedDirs rend les répertoires ancêtres, sans la racine", () => {
  assert.deepEqual([...servedDirs(["/a/b/c.md", "/a/d.md", "/e.md"])].sort(), ["/a/", "/a/b/"]);
  assert.equal(dirs.has("/"), false);
  assert.equal(dirs.has("/internal/assets/"), true);
});

test("homeOf déduit le répertoire personnel de la racine", () => {
  assert.equal(homeOf("/home/ben/depot"), "/home/ben");
  assert.equal(homeOf("/home/ben"), "/home/ben");
  assert.equal(homeOf("/root/x"), "/root");
  assert.equal(homeOf("/srv/x"), "");
  assert.equal(homeOf(""), "");
});

test("relatif à la racine, au projet, à la page", () => {
  assert.equal(resolve("internal/assets/app.js"), "/internal/assets/app.js");
  assert.equal(resolve("docs/guide.md"), "/proj/docs/guide.md"); // projet de la page
  assert.equal(resolve("../plans/plan.md"), "/proj/.claude/plans/plan.md");
  assert.equal(resolve("./suivi.md"), "/proj/.claude/implementation/suivi.md");
  assert.equal(resolve("seul-page.md"), "/proj/.claude/implementation/seul-page.md");
});

test("un chemin nu ambigu : la racine, puis le projet, puis la page", () => {
  assert.equal(resolve("notes.md"), "/notes.md");
  const sansRacine = new Set([...files].filter((f) => f !== "/notes.md"));
  assert.equal(resolve("notes.md", { files: sansRacine }), "/proj/notes.md");
  const pageSeule = new Set([...sansRacine].filter((f) => f !== "/proj/notes.md"));
  assert.equal(resolve("notes.md", { files: pageSeule }), "/proj/.claude/implementation/notes.md");
  assert.equal(resolve("seul-projet.md"), "/proj/seul-projet.md");
});

test("absolu sous la racine, hors racine, et ~/", () => {
  assert.equal(resolve("/home/ben/depot/internal/assets/app.js"), "/internal/assets/app.js");
  assert.equal(resolve("/home/ben/autre/app.js"), null);
  assert.equal(resolve("/home/ben/depot-bis/README.md"), null);
  assert.equal(resolve("/etc/passwd"), null);
  assert.equal(resolve("~/depot/README.md"), "/README.md");
  assert.equal(resolve("~/ailleurs/README.md"), null);
  assert.equal(resolve("~/depot/README.md", { root: "/srv/x", home: homeOf("/srv/x") }), null);
});

test("suffixes de ligne et guillemets retirés", () => {
  assert.equal(resolve("internal/assets/app.js:12"), "/internal/assets/app.js");
  assert.equal(resolve("internal/assets/app.js:12:3"), "/internal/assets/app.js");
  assert.equal(resolve("internal/assets/app.js#L4-L9"), "/internal/assets/app.js");
  assert.equal(resolve("internal/assets/app.js#L4"), "/internal/assets/app.js");
  assert.equal(resolve('"README.md"'), "/README.md");
});

test("répertoires, avec et sans / final", () => {
  assert.equal(resolve("internal/assets/"), "/internal/assets/");
  assert.equal(resolve("internal/assets"), "/internal/assets/");
  assert.equal(resolve("~/depot/internal/"), "/internal/");
  assert.equal(resolve("README.md/"), null);
  assert.equal(resolve("/home/ben/depot"), null); // la racine elle-même
});

test("refus : absent, espaces, jokers, URL, remontée hors racine", () => {
  for (const text of [
    "extras/inexistant.js",
    "un fichier.md",
    "internal/*.js",
    "https://example.com/README.md",
    "../../../../etc/passwd",
    "../../../../README.md",
    "",
    ":12",
    "{a,b}.md",
  ]) {
    assert.equal(resolve(text), null, text);
  }
});

test("absoluteCited rend le chemin absolu d'un texte cité, candidat à /api/resolve", () => {
  const home = "/home/u";
  assert.equal(absoluteCited("/home/u/q/a.md", home), "/home/u/q/a.md");
  assert.equal(absoluteCited("`/home/u/q/a.md:12:3`", home), "/home/u/q/a.md");
  assert.equal(absoluteCited("/home/u/q/a.md#L4-L9", home), "/home/u/q/a.md");
  assert.equal(absoluteCited("~/q/docs/", home), "/home/u/q/docs/");
  assert.equal(absoluteCited("/home/u/q/../r/b.md", home), "/home/u/r/b.md");
  assert.equal(absoluteCited("~/q/a.md", ""), null);
  assert.equal(absoluteCited("q/a.md", home), null);
  assert.equal(absoluteCited("./a.md", home), null);
  assert.equal(absoluteCited("/", home), null);
  assert.equal(absoluteCited("/../etc", home), null);
  assert.equal(absoluteCited("https://x.y/a.md", home), null);
  assert.equal(absoluteCited("/a b.md", home), null);
});
