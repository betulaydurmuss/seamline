import { get } from "./api.js";
import { el, plural, show } from "./dom.js";
import { conflict } from "./conflict.js";
import { act, current, state } from "./state.js";

const context = 3;
const unfolded = new Set();

// line writes one line with its number in the result.
const line = (no, text) => el("div", { class: "line" }, el("span", { class: "no" }, no), el("code", {}, text || " "));

const rows = (lines, from) => lines.map((l, i) => line(from === null ? "" : from + i, l));

function even(chunk, id, from, first, last) {
  const lines = chunk.lines.ours, key = state.path + id;
  const head = first ? 0 : context, tail = last ? 0 : context;
  if (unfolded.has(key) || lines.length <= head + tail + 2) return el("section", { class: "chunk same" }, el("div", { class: "gutter" }), el("div", { class: "cloth" }, rows(lines, from)));
  const hidden = lines.length - head - tail;
  const box = el("div", { class: "cloth" });
  show(box, rows(lines.slice(0, head), from),
    el("button", { type: "button", class: "fold", onclick: () => { unfolded.add(key); show(box, rows(lines, from)); } }, `${plural(hidden, "equal line")}`),
    rows(lines.slice(lines.length - tail), from + lines.length - tail));
  return el("section", { class: "chunk same" }, el("div", { class: "gutter" }), box);
}

const who = { ours: "ours changed this", theirs: "theirs changed this", both: "both made this change" };

// change is a chunk that needs no decision. It can be refused.
function change(chunk, id, from) {
  const taken = chunk.pick?.take, refused = taken === "base";
  const other = refused ? "" : "base";
  return el("section", { class: `chunk change ${chunk.kind}`, id: "c" + id },
    el("div", { class: "gutter" }),
    el("div", { class: "cloth" },
      chunk.result.length ? rows(chunk.result, from) : el("p", { class: "nothing" }, refused ? "nothing was here before" : `${plural(chunk.lines.base.length, "line")} removed`),
      el("p", { class: "by" }, refused ? "refused: the base is kept " : who[chunk.kind] + " ",
        el("button", { type: "button", class: "link", onclick: () => act("pick", { path: state.path, chunk: id, take: other }) }, refused ? "take it after all" : "refuse"))));
}

function whole(view) {
  const take = (t) => act("pick", { path: view.path, chunk: 0, take: t });
  const choice = (t, title) => el("button", { type: "button", class: "whole " + t, "aria-pressed": String(view.pick?.take === t), onclick: () => take(view.pick?.take === t ? "" : t) },
    el("b", {}, title), view.versions[t].gone ? "the file does not exist" : `${view.versions[t].size} bytes`);
  return el("div", { class: "wholes" }, el("p", {}, view.note + ". It can only be taken as a whole."),
    el("div", {}, choice("ours", "Ours"), choice("theirs", "Theirs"), choice("base", "Base")),
    el("p", {}, el("a", { href: "#/diff/" + encodeURIComponent(view.path) }, "Compare the versions")));
}

export async function merge(main) {
  if (!current()) return show(main, el("p", {}, "The merge has no file that needs a look."));
  const view = await get("file", { path: state.path });
  if (view.whole) return show(main, el("h1", {}, view.path), whole(view));
  let from = 1;
  const last = view.chunks.length - 1;
  const parts = view.chunks.map((c, i) => {
    const at = from;
    if (c.kind === "same") {
      from += c.lines.ours.length;
      return even(c, i, at, i === 0, i === last);
    }
    if (from !== null) from += c.result?.length ?? 0;
    return c.kind === "conflict" ? conflict(view, c, i, at, rows) : change(c, i, at);
  });
  show(main, el("h1", {}, view.path),
    el("p", { class: "note" }, view.note + ". ", view.open ? "Keys: j and k go to the next and the previous open conflict, 1 takes ours, 2 theirs, 3 both." :
      ["Everything is settled. ", el("a", { href: "#/result/" + encodeURIComponent(view.path) }, view.checks.length ? `${plural(view.checks.length, "finding")} in the result` : "See the result"), "."]),
    el("div", { class: "sheet" }, parts, el("div", { class: "end" })));
}

// keys moves between open conflicts and decides the one that is reached.
let reached = null;
export function keys(e) {
  if (e.ctrlKey || e.metaKey || e.altKey || /^(TEXTAREA|INPUT|SELECT)$/.test(e.target.tagName)) return;
  const open = [...document.querySelectorAll(".conflict.open")];
  if (!open.length) return;
  const at = open.findIndex((n) => n.id === reached);
  if (e.key === "j" || e.key === "k") {
    const to = open[at < 0 ? 0 : (at + (e.key === "j" ? 1 : open.length - 1)) % open.length];
    reached = to.id;
    open.forEach((n) => n.classList.toggle("reached", n === to));
    to.scrollIntoView({ block: "center" });
  }
  const take = { 1: "ours", 2: "theirs", 3: "ours+theirs" }[e.key];
  if (take && at >= 0) act("pick", { path: state.path, chunk: Number(reached.slice(1)), take });
}
