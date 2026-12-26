import { get } from "./api.js";
import { copyButton, el, plural, show } from "./dom.js";
import { current, state } from "./state.js";

const marker = /^(<{7}|\|{7}|={7}|>{7})( |$)/;

export async function result(main) {
  if (!current()) return show(main, el("p", {}, "There is no result."));
  const path = state.path;
  let out;
  const view = await get("file", { path });
  try {
    out = await get("result", { path });
  } catch (err) {
    return show(main, el("h1", {}, path), el("p", {}, view.pick ? `The version that was taken cannot be shown: ${err.message}.` : "Nothing was taken yet."));
  }
  const notes = Map.groupBy(view.checks, (f) => f.line);
  const why = (id) => state.meta.checks.find((c) => c.id === id)?.why;
  show(main, el("h1", {}, path),
    el("p", { class: "note" }, view.whole ? `${view.note}. It is taken as a whole.` : out.open ? `${plural(out.open, "conflict")} still open. They stand between markers, as git writes them.` :
      view.checks.length ? `Everything is settled, but ${plural(view.checks.length, "place")} should be looked at.` : "Everything is settled, and the checks have nothing against it.",
    view.end && ` Lines end with ${view.end}.`, view.saveTo && ` It is saved to ${view.saveTo}.`),
    el("p", {}, copyButton("Copy", () => out.text)),
    el("div", { class: "text" }, out.lines.map((l, i) => [
      el("div", { class: "line" + (marker.test(l) ? " marker" : "") + (notes.has(i + 1) ? " found" : "") }, el("span", { class: "no" }, i + 1), el("code", {}, l || " ")),
      notes.get(i + 1)?.map((f) => el("p", { class: "finding" }, el("a", { href: "#/rules/" + f.rule }, f.rule), " " + f.text + ". ", el("small", {}, why(f.rule)))),
    ])),
    !out.lines.length && el("p", {}, view.whole && !view.pick ? "Nothing was taken yet." : "The result has no lines."));
}
