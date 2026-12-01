// État partagé du shell : le workspace courant, les onglets, le chemin de
// l'onglet actif et les iframes des onglets.
import { emptyTabs } from "./logic.mjs";

export const state = {
  // ws est l'identifiant du workspace courant ; wsName et root, son nom et sa
  // racine sur le disque ; workspaces, la liste de /api/workspaces.
  ws: "",
  wsName: "",
  root: "",
  workspaces: [],
  tabs: emptyTabs(),
  currentPath: null,
};

// frames garde, par identifiant d'onglet, son iframe.
export const frames = new Map();
