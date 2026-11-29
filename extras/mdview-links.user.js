// ==UserScript==
// @name         mdview — chemins cliquables sur claude.ai
// @namespace    mdview
// @version      0.3.0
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
// Les chemins se vérifient contre /api/files : seul un fichier réel est relié.
// Un chemin absolu sous la racine servie, ou en `~/`, est ramené à la racine ;
// un suffixe `:ligne` ou `:ligne:colonne` est ignoré.

(function () {
  "use strict";

  const DEFAULT_BASE = "http://localhost:8642";
  const REFRESH_MS = 60_000; // relecture périodique de la liste
  const RETRY_MS = 10_000; // relecture au plus tôt sur un chemin inconnu
  const WINDOW_NAME = "mdview";
  const ATTR = "data-mdview-path";
  const SEEN = "data-mdview-seen";

  let base = GM_getValue("base", DEFAULT_BASE).replace(/\/+$/, "");
  let files = new Set(); // chemins d'URL : « /a/b.md »
  let dirs = new Set(); // répertoires : « /a/ »
  let root = ""; // racine absolue servie, sans « / » final
  let home = ""; // répertoire personnel déduit de la racine
  let version = 0; // incrémenté à chaque liste lue
  let loadedAt = 0;
  let loading = null;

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
            : reject(new Error(`${url} : ${res.status}`)),
        onerror: () => reject(new Error(`${url} : injoignable`)),
        ontimeout: () => reject(new Error(`${url} : délai dépassé`)),
      });
    });
  }

  function load() {
    if (loading) {
      return loading;
    }
    loading = Promise.all([request(base + "/api/files"), request(base + "/")])
      .then(([json, html]) => {
        const list = JSON.parse(json).files || [];
        files = new Set(list);
        dirs = new Set();
        for (const file of list) {
          const parts = file.split("/").slice(1, -1);
          let current = "/";
          for (const part of parts) {
            current += part + "/";
            dirs.add(current);
          }
        }
        const doc = new DOMParser().parseFromString(html, "text/html");
        root = (doc.querySelector(".side-name")?.getAttribute("title") || "").replace(/\/+$/, "");
        const m = root.match(/^(\/home\/[^/]+|\/root)(\/|$)/);
        home = m ? m[1] : "";
      })
      .catch((err) => {
        console.info("[mdview-links]", err.message);
        files = new Set();
        dirs = new Set();
      })
      .finally(() => {
        loadedAt = Date.now();
        version += 1;
        loading = null;
        scan();
      });
    return loading;
  }

  // ---- Chemins ----

  // toUrlPath ramène le texte d'un `code` au chemin d'URL d'un fichier ou d'un
  // répertoire servi, ou rend null.
  function toUrlPath(text) {
    let p = text.trim().replace(/^["'`]|["'`]$/g, "");
    if (!p || /\s/.test(p) || /[{}*?<>|]/.test(p) || p.includes("://")) {
      return null;
    }
    p = p.replace(/(:\d+){1,2}$/, "").replace(/#L\d+(-L?\d+)?$/, "");
    if (p.startsWith("~/") && home) {
      p = home + p.slice(1);
    }
    if (p.startsWith("/")) {
      if (!root || !(p === root || p.startsWith(root + "/"))) {
        return null;
      }
      p = p.slice(root.length);
    } else {
      p = "/" + p.replace(/^(\.\/)+/, "");
    }
    if (p === "/" || p.includes("/../") || p.endsWith("/..")) {
      return null;
    }
    if (files.has(p)) {
      return p;
    }
    const dir = p.endsWith("/") ? p : p + "/";
    return dirs.has(dir) ? dir : null;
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

  // scan relie le code en ligne pas encore jugé contre la liste courante.
  function scan(scope = document.body) {
    if (!scope) {
      return;
    }
    let unknown = false;
    for (const code of scope.querySelectorAll(INLINE)) {
      const text = code.textContent || "";
      // Le texte entre dans la clé : un message en cours d'écriture change le
      // texte d'un `code` déjà jugé.
      const key = version + ":" + text;
      if (code.closest("pre") || code.getAttribute(SEEN) === key) {
        continue;
      }
      code.setAttribute(SEEN, key);
      const path = toUrlPath(text);
      if (path) {
        code.setAttribute(ATTR, path);
        code.title = "Ouvrir dans mdview — " + path;
      } else {
        code.removeAttribute(ATTR);
        unknown = unknown || /[\/.]/.test(text);
      }
    }
    // Un chemin qui ressemble à un fichier mais reste inconnu : la liste date
    // peut-être d'avant sa création.
    if (unknown && !loading && Date.now() - loadedAt > RETRY_MS) {
      load();
    }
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

    let pending = false;
    new MutationObserver(() => {
      if (pending) {
        return;
      }
      pending = true;
      requestAnimationFrame(() => {
        pending = false;
        scan();
      });
    }).observe(document.body, { childList: true, subtree: true, characterData: true });

    GM_registerMenuCommand("Adresse de mdview…", () => {
      const value = prompt("Adresse de l'instance mdview :", base);
      if (value) {
        base = value.trim().replace(/\/+$/, "");
        GM_setValue("base", base);
        load();
      }
    });
    GM_registerMenuCommand("Relire la liste des fichiers", () => load());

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
