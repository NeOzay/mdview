// Glisser un onglet.
//
// Événements pointeur, sans l'API de glisser-déposer (absente sur Chrome
// Android). À la souris, le glissement part au-delà de dragThreshold : en
// deçà, clic, double-clic et clic du milieu restent ce qu'ils sont. Au
// doigt, il faut d'abord tenir l'onglet touchHold ms : un geste immédiat fait
// défiler la barre.
import { dropIndex, moveTab } from "./logic.mjs";
import { tabBar } from "./dom.js";
import { state } from "./state.js";
import { setTabs } from "./tabs.js";

const dragThreshold = 5;
const touchHold = 400;
let drag = null;
let swallowClick = false;

// startDrag prend le pointeur et relève le milieu des autres onglets, à leur
// place d'avant le glissement.
function startDrag() {
  const { item } = drag;
  drag.moving = true;
  item.setPointerCapture(drag.pointerId);
  drag.others = [...tabBar.children].filter((el) => el !== item);
  drag.centers = drag.others.map((el) => {
    const rect = el.getBoundingClientRect();
    return rect.left + rect.width / 2;
  });
  item.classList.add("tab-drag");
  tabBar.classList.add("tab-dragging");
}

// markDrop montre où l'onglet tombera : un trait avant l'onglet qui le
// suivra, ou après le dernier.
function markDrop(index) {
  drag.index = index;
  for (const el of drag.others) {
    el.classList.remove("tab-drop-before", "tab-drop-after");
  }
  if (index < drag.others.length) {
    drag.others[index].classList.add("tab-drop-before");
  } else {
    drag.others.at(-1)?.classList.add("tab-drop-after");
  }
}

function endDrag(drop = false) {
  const { item, moving, id, index } = drag;
  window.clearTimeout(drag.timer);
  if (item.hasPointerCapture(drag.pointerId)) {
    item.releasePointerCapture(drag.pointerId);
  }
  for (const el of drag.others) {
    el.classList.remove("tab-drop-before", "tab-drop-after");
  }
  item.classList.remove("tab-drag", "tab-held");
  item.style.transform = "";
  tabBar.classList.remove("tab-dragging");
  drag = null;
  if (moving && drop) {
    // Le clic qui suit le relâchement n'active pas l'onglet une seconde fois.
    swallowClick = true;
    window.setTimeout(() => {
      swallowClick = false;
    }, 0);
    setTabs(moveTab(state.tabs, id, index));
  }
}

export function initTabDrag() {
  tabBar.addEventListener("pointerdown", (event) => {
    if (drag) {
      endDrag(); // pressé puis relâché hors de la barre : jamais terminé
    }
    const item = event.target.closest("[data-tab]");
    if (!item || event.button !== 0 || event.target.closest("[data-close]")) {
      return;
    }
    const touch = event.pointerType !== "mouse";
    drag = {
      id: Number(item.dataset.tab),
      item,
      pointerId: event.pointerId,
      startX: event.clientX,
      armed: !touch,
      moving: false,
      timer: null,
      others: [],
      centers: [],
      index: 0,
    };
    if (touch) {
      drag.timer = window.setTimeout(() => {
        drag.armed = true;
        item.classList.add("tab-held");
      }, touchHold);
    }
  });

  tabBar.addEventListener("pointermove", (event) => {
    if (!drag || event.pointerId !== drag.pointerId) {
      return;
    }
    if (event.pointerType === "mouse" && event.buttons === 0) {
      // Bouton relâché hors de la barre (dans la page, par exemple) avant le
      // seuil : la barre n'a pas vu le relâchement.
      endDrag();
      return;
    }
    const dx = event.clientX - drag.startX;
    if (!drag.moving) {
      if (Math.abs(dx) <= dragThreshold) {
        return;
      }
      if (!drag.armed) {
        endDrag(); // doigt parti avant la tenue : la barre défile
        return;
      }
      startDrag();
    }
    drag.item.style.transform = `translateX(${dx}px)`;
    markDrop(dropIndex(drag.centers, event.clientX));
  });

  tabBar.addEventListener("pointerup", (event) => {
    if (drag && event.pointerId === drag.pointerId) {
      endDrag(true);
    }
  });
  tabBar.addEventListener("pointercancel", (event) => {
    if (drag && event.pointerId === drag.pointerId) {
      endDrag();
    }
  });
  // En phase de capture : le clic qui suit un glissement est arrêté avant
  // l'écouteur de la barre (tabs.js).
  tabBar.addEventListener(
    "click",
    (event) => {
      if (swallowClick) {
        swallowClick = false;
        event.stopPropagation();
      }
    },
    true,
  );
  // Onglet tenu au doigt : ni défilement, ni menu contextuel.
  tabBar.addEventListener(
    "touchmove",
    (event) => {
      if (drag?.armed) {
        event.preventDefault();
      }
    },
    { passive: false },
  );
  tabBar.addEventListener("contextmenu", (event) => {
    if (drag?.armed) {
      event.preventDefault();
    }
  });
}
