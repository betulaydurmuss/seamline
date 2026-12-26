// The bar under the tape: which file, whose sides, and what can be done.
import { el, plural, show } from "./dom.js";
import { act, current, state } from "./state.js";

const withFile = ["merge", "diff", "result"];

function sides({ ours, theirs }) {
  return el("span", { class: "sides" }, el("i", { class: "swatch ours" }), "ours ", el("b", {}, ours), el("i", { class: "swatch theirs" }), "theirs ", el("b", {}, theirs));
}

export function bar(node, page, go) {
  const s = state.session, file = current();
  if (!["files", "log", ...withFile].includes(page)) {
    show(node);
    return;
  }
  const one = withFile.includes(page);
  const open = one ? file?.open ?? 0 : s.files.reduce((n, f) => n + f.open, 0);
  const path = one ? state.path : "";
  const pick = one && file && el("select", { "aria-label": "File", onchange: (e) => go(page, e.target.value) },
    s.files.map((f) => el("option", { value: f.path, selected: f.path === state.path }, f.path + (f.open ? ` (${f.open} open)` : ""))));
  const ready = one ? file?.target && !file.open && !file.saved : s.files.some((f) => f.target && !f.open && !f.saved);
  show(node,
    pick,
    sides(s.names),
    el("span", { class: open ? "waits" : null }, open ? `${plural(open, "conflict")} open` : "nothing open"),
    el("span", { class: "acts" },
      el("button", { type: "button", disabled: !open, title: "Rules that lose nothing", onclick: () => act("auto", { path, level: "sure" }) }, "Settle what is sure"),
      el("button", { type: "button", disabled: !open, title: "Also what most people would do; look at it afterwards", onclick: () => act("auto", { path, level: "likely" }) }, "and what is likely"),
      el("button", { type: "button", disabled: !s.undo, onclick: () => act("undo") }, "Undo"),
      el("button", { type: "button", disabled: !s.redo, onclick: () => act("redo") }, "Redo"),
      s.files.some((f) => f.target) && el("button", { type: "button", class: "main", disabled: !ready, onclick: () => act("save", { path }) }, one ? (file?.saved ? "Saved" : "Save file") : "Save all that is settled")));
}
