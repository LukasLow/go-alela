"use strict";

const navigation = document.querySelector("#navigation");
const mobile = document.querySelector(".mobile");
const shade = document.querySelector(".shade");
const narrow = matchMedia("(max-width: 980px)");
const live = document.querySelector("#live");
let pending = "";
let refreshing = false;
let drag = null;

document.documentElement.classList.add("enhanced");

function showNavigation(show) {
  navigation.classList.toggle("show", show);
  navigation.inert = narrow.matches && !show;
  mobile.setAttribute("aria-expanded", String(show));
  mobile.setAttribute("aria-label", show ? "Navigation schließen" : "Navigation öffnen");
  shade.hidden = !show;
}

showNavigation(false);
narrow.addEventListener("change", () => showNavigation(false));
mobile.addEventListener("click", () => {
  const opening = mobile.getAttribute("aria-expanded") !== "true";
  showNavigation(opening);
  if (opening) navigation.querySelector("a").focus();
});
function closeNavigation() {
  showNavigation(false);
  mobile.focus();
}
shade.addEventListener("click", closeNavigation);
document.addEventListener("keydown", event => {
  if (event.key === "Escape" && mobile.getAttribute("aria-expanded") === "true") closeNavigation();
});

function connection(label, online) {
  live.textContent = label;
  live.parentElement.classList.toggle("offline", !online);
}

async function refreshBoard() {
  if (!pending || refreshing || drag || document.activeElement?.matches("[data-refresh]:is(select,input,textarea)")) return;
  const requested = pending;
  pending = "";
  refreshing = true;
  try {
    const response = await fetch(location.pathname + location.search, { cache: "no-store" });
    if (!response.ok) throw new Error(String(response.status));
    const page = new DOMParser().parseFromString(await response.text(), "text/html");
    if (drag || document.activeElement?.matches("[data-refresh]:is(select,input,textarea)")) {
      pending ||= requested;
      return;
    }
    for (const liveNode of document.querySelectorAll("[data-refresh]")) {
      const replacement = page.getElementById(liveNode.id);
      if (replacement) liveNode.replaceWith(replacement);
    }
    document.title = page.title;
    if (pending === document.querySelector("#board").dataset.revision) pending = "";
    connection("Live", true);
  } catch {
    pending ||= requested;
    connection("Aktualisierung ausstehend", false);
    return;
  } finally {
    refreshing = false;
  }
  if (pending) queueMicrotask(refreshBoard);
}

if (typeof EventSource !== "undefined") {
  connection("Verbinde …", false);
  const events = new EventSource("/api/events");
  events.onopen = () => connection("Live", true);
  events.onerror = () => connection("Verbindung unterbrochen", false);
  events.onmessage = event => {
    const update = JSON.parse(event.data);
    if (update.board && update.board !== document.querySelector("#board").dataset.revision) {
      pending = update.board;
    }
    refreshBoard();
  };
}

document.addEventListener("focusout", () => queueMicrotask(refreshBoard));

document.addEventListener("dragstart", event => {
  const card = event.target.closest("article[data-id]");
  if (!card || !event.dataTransfer) return;
  drag = card;
  event.dataTransfer.setData("text/plain", card.dataset.id);
  event.dataTransfer.effectAllowed = "move";
});

function clearDropTargets() {
  document.querySelectorAll("[data-col].over").forEach(column => column.classList.remove("over"));
}

document.addEventListener("dragover", event => {
  const column = event.target.closest("[data-col]");
  if (!column || !drag || column.dataset.col === drag.dataset.status) return;
  event.preventDefault();
  clearDropTargets();
  column.classList.add("over");
  event.dataTransfer.dropEffect = "move";
});

document.addEventListener("dragleave", event => {
  const column = event.target.closest("[data-col]");
  if (column && !column.contains(event.relatedTarget)) column.classList.remove("over");
});

document.addEventListener("dragend", () => {
  drag = null;
  clearDropTargets();
  refreshBoard();
});

document.addEventListener("drop", async event => {
  const column = event.target.closest("[data-col]");
  if (!column || !drag) return;
  event.preventDefault();
  const card = drag;
  drag = null;
  clearDropTargets();
  if (column.dataset.col === card.dataset.status) return;
  const body = new URLSearchParams({
    action: "move", id: card.dataset.id, version: card.dataset.version, status: column.dataset.col,
  });
  const notice = document.querySelector("#notice");
  notice.textContent = "";
  try {
    const response = await fetch("/api/action", {method: "POST", body, headers: {Accept: "application/json"}});
    if (!response.ok) {
      notice.textContent = response.status === 409 ? await response.text() : "Aufgabe konnte nicht verschoben werden.";
    }
  } catch {
    notice.textContent = "Aufgabe konnte nicht verschoben werden.";
  }
  pending ||= "move";
  refreshBoard();
});
