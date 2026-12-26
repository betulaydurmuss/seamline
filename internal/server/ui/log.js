import { get } from "./api.js";
import { el, show } from "./dom.js";
import { state } from "./state.js";

const words = { "": "opened again", ours: "took ours", theirs: "took theirs", base: "kept the base", "ours+theirs": "took both, ours first", "theirs+ours": "took both, theirs first", edit: "edited by hand" };

export async function log(main) {
  const list = await get("log");
  const title = (id) => state.meta.rules.find((r) => r.id === id)?.title ?? "";
  show(main, el("h1", {}, "Log"),
    el("p", {}, list.length ? "Every decision, the last one at the bottom. Undo takes them back from there." : "Nothing was decided yet."),
    list.length > 0 && el("ol", { class: "log" }, list.map((e) => el("li", {},
      el("a", { href: `#/merge/${encodeURIComponent(e.path)}` }, e.path),
      el("span", {}, e.take === "rule" ? [el("a", { href: "#/rules/" + e.rule }, e.rule), " ", title(e.rule)] : words[e.take])))));
}
