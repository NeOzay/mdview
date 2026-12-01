// ==UserScript==
// @name         mdview — chemins cliquables sur claude.ai
// @namespace    mdview
// @version      0.4.0
// @description  Rend cliquables les chemins de fichier cités en code dans une session Claude ; un clic les ouvre dans mdview.
// @match        https://claude.ai/*
// @grant        GM_xmlhttpRequest
// @grant        GM_getValue
// @grant        GM_setValue
// @grant        GM_registerMenuCommand
// @connect      localhost
// @connect      127.0.0.1
// @run-at       document-start
// ==/UserScript==

// Un code en ligne dont le texte nomme un fichier ou un répertoire servi par
// mdview devient cliquable :
// - clic : ouvre le chemin dans l'onglet mdview, réutilisé d'un clic à l'autre ;
// - Ctrl+clic ou clic du milieu : ouvre un nouvel onglet.
// Les chemins se vérifient par /api/resolve : seul un fichier ou un
// répertoire que mdview sert est relié, dans le workspace de plus long
// préfixe. Un chemin absolu, ou en `~/`, est demandé tel quel ; un chemin
// relatif est essayé sous la racine de chaque workspace actif, dans l'ordre
// de mdview, et le premier servi l'emporte. Un suffixe `:ligne` ou
// `:ligne:colonne` est ignoré.

(function () {
  "use strict";

  const DEFAULT_BASE = "http://localhost:8642";
  const REFRESH_MS = 60_000; // relecture périodique des workspaces
  const RETRY_MS = 10_000; // relecture au plus tôt sans workspace connu
  const WINDOW_NAME = "mdview";
  const ATTR = "data-mdview-path";
  const SEEN = "data-mdview-seen";

  let base = GM_getValue("base", DEFAULT_BASE).replace(/\/+$/, "");
  let roots = []; // racines des workspaces actifs, sans « / » final, actifs d'abord
  let home = ""; // répertoire personnel déduit des racines
  let version = 0; // incrémenté à chaque liste lue et à chaque réponse de resolve
  let loadedAt = 0;
  let loading = null;
  // resolved garde, par chemin absolu, l'URL de mdview (« /<ws>/a/b.md »),
  // null s'il n'est pas servi, ou la promesse en cours ; vidé à chaque liste.
  let resolved = new Map();

  // ---- Lecture de mdview ----

  function request(url) {
    return new Promise((resolve, reject) => {
      GM_xmlhttpRequest({
        method: "GET",
        url,
        timeout: 5000,
        onload: (res) =>
          res.status >= 200 && res.status < 300
            ? resolve(res.responseText)
            : reject(Object.assign(new Error(`${url} : ${res.status}`), { status: res.status })),
        onerror: () => reject(new Error(`${url} : injoignable`)),
        ontimeout: () => reject(new Error(`${url} : délai dépassé`)),
      });
    });
  }

  // load relit les workspaces : leurs racines servent à juger un chemin
  // relatif et à déduire le répertoire personnel.
  function load() {
    if (loading) {
      return loading;
    }
    loading = request(base + "/api/workspaces")
      .then((json) => {
        const list = JSON.parse(json).workspaces || [];
        roots = list.filter((ws) => ws.active).map((ws) => ws.root.replace(/\/+$/, ""));
        const m = (roots[0] || "").match(/^(\/home\/[^/]+|\/root)(\/|$)/);
        home = m ? m[1] : "";
      })
      .catch((err) => {
        console.info("[mdview-links]", err.message);
        roots = [];
      })
      .finally(() => {
        resolved = new Map();
        loadedAt = Date.now();
        version += 1;
        loading = null;
        scan();
      });
    return loading;
  }

  // resolveAbsolute demande à mdview l'URL d'un chemin absolu ; la réponse,
  // gardée, relance le jugement de la page.
  function resolveAbsolute(abs) {
    const known = resolved.get(abs);
    if (known !== undefined) {
      return known;
    }
    const generation = resolved;
    const pending = request(base + "/api/resolve?path=" + encodeURIComponent(abs))
      .then((json) => JSON.parse(json).url || null)
      .catch(() => null)
      .then((url) => {
        if (resolved === generation) {
          resolved.set(abs, url);
          version += 1;
          scheduleScan();
        }
      });
    resolved.set(abs, pending);
    return pending;
  }

  // ---- Chemins ----

  // candidates ramène le texte d'un `code` aux chemins absolus qu'il peut
  // désigner : lui-même s'il est absolu ou en ~/, sinon le même chemin sous
  // la racine de chaque workspace actif, dans l'ordre. null s'il n'a pas la
  // forme d'un chemin.
  function candidates(text) {
    let p = text.trim().replace(/^["'`]|["'`]$/g, "");
    if (!p || /\s/.test(p) || /[{}*?<>|]/.test(p) || p.includes("://")) {
      return null;
    }
    p = p.replace(/(:\d+){1,2}$/, "").replace(/#L\d+(-L?\d+)?$/, "");
    if (p.startsWith("~/")) {
      if (!home) {
        return null;
      }
      p = home + p.slice(1);
    }
    if (p.includes("/../") || p.endsWith("/..") || p.startsWith("../")) {
      return null;
    }
    if (p.startsWith("/")) {
      return p === "/" ? null : [p];
    }
    // Un mot nu sans « / » ni « . » n'est pas cité comme un chemin.
    if (!/[\/.]/.test(p)) {
      return null;
    }
    p = p.replace(/^(\.\/)+/, "");
    return roots.map((root) => root + "/" + p);
  }

  // toUrlPath rend l'URL de mdview d'un texte, null s'il n'en a pas, ou
  // undefined tant qu'une réponse de resolve manque : le premier candidat
  // servi l'emporte, un candidat en attente suspend ceux d'après.
  function toUrlPath(text) {
    const list = candidates(text);
    if (!list) {
      return null;
    }
    for (const abs of list) {
      const known = resolveAbsolute(abs);
      if (known instanceof Promise) {
        return undefined;
      }
      if (known) {
        return known;
      }
    }
    return null;
  }

  function encodePath(path) {
    return path.split("/").map(encodeURIComponent).join("/");
  }

  function urlFor(path) {
    return base + "/#" + encodePath(path);
  }

  // ---- Page ----

  // Le code en ligne d'un message : un `code`, ou, quand claude.ai a reconnu un
  // chemin de fichier, le `span[data-epitaxy-file-ref]` qu'il met à sa place
  // dans son propre lien (`span[data-testid="file-ref-link"]`).
  const INLINE = "code, [data-epitaxy-inline-code]";

  // scan relie le code en ligne pas encore jugé contre ce qui est connu ; un
  // texte en attente de resolve est jugé de nouveau à sa réponse.
  function scan(scope = document.body) {
    if (!scope) {
      return;
    }
    for (const code of scope.querySelectorAll(INLINE)) {
      const text = code.textContent || "";
      // Le texte entre dans la clé : un message en cours d'écriture change le
      // texte d'un `code` déjà jugé.
      const key = version + ":" + text;
      if (code.closest("pre") || code.getAttribute(SEEN) === key) {
        continue;
      }
      const path = toUrlPath(text);
      if (path === undefined) {
        continue;
      }
      code.setAttribute(SEEN, key);
      if (path) {
        code.setAttribute(ATTR, path);
        code.title = "Ouvrir dans mdview — " + path;
      } else {
        code.removeAttribute(ATTR);
      }
    }
    // Sans workspace connu, la liste est peut-être à relire : le démon vient
    // de démarrer ou une session vient de s'ouvrir.
    if (roots.length === 0 && !loading && Date.now() - loadedAt > RETRY_MS) {
      load();
    }
  }

  let pending = false;
  function scheduleScan() {
    if (pending) {
      return;
    }
    pending = true;
    requestAnimationFrame(() => {
      pending = false;
      scan();
    });
  }

  function open(path, newTab) {
    const url = urlFor(path);
    const win = window.open(url, newTab ? "_blank" : WINDOW_NAME);
    win?.focus();
  }

  // claude.ai relie lui-même les chemins à sa visionneuse de fichiers. Pour
  // passer avant lui, les écouteurs se posent sur window, en capture, dès
  // document-start : ils sont les premiers de toute la propagation. Les
  // événements de pointeur qui précèdent le clic sont arrêtés aussi, au cas où
  // la visionneuse s'ouvrirait dès l'appui.
  function target(event) {
    return event.target?.closest?.(`[${ATTR}]`) ?? null;
  }

  function swallow(event) {
    if (target(event)) {
      event.preventDefault();
      event.stopImmediatePropagation();
    }
  }

  function onClick(event) {
    const code = target(event);
    if (!code) {
      return;
    }
    event.preventDefault();
    event.stopImmediatePropagation();
    if (event.type === "click" && event.button === 0) {
      open(code.getAttribute(ATTR), event.ctrlKey || event.metaKey);
    } else if (event.type === "auxclick" && event.button === 1) {
      open(code.getAttribute(ATTR), true);
    }
  }

  // Pas de touchstart ni de touchend : y appeler preventDefault annulerait le
  // clic qu'un toucher produit.
  for (const type of ["pointerdown", "pointerup", "mousedown", "mouseup"]) {
    window.addEventListener(type, swallow, { capture: true, passive: false });
  }
  window.addEventListener("click", onClick, true);
  window.addEventListener("auxclick", onClick, true);

  function start() {
    const style = document.createElement("style");
    style.textContent = `
      [${ATTR}] {
        cursor: pointer;
        text-decoration: underline dotted;
        text-underline-offset: 3px;
      }
      [${ATTR}]:hover { text-decoration-style: solid; }
    `;
    document.head.appendChild(style);

    new MutationObserver(scheduleScan).observe(document.body, { childList: true, subtree: true, characterData: true });

    GM_registerMenuCommand("Adresse de mdview…", () => {
      const value = prompt("Adresse de l'instance mdview :", base);
      if (value) {
        base = value.trim().replace(/\/+$/, "");
        GM_setValue("base", base);
        load();
      }
    });
    GM_registerMenuCommand("Relire les workspaces", () => load());

    setInterval(() => {
      if (document.visibilityState === "visible") {
        load();
      }
    }, REFRESH_MS);

    load();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start, { once: true });
  } else {
    start();
  }
})();
