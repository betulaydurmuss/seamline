import { get } from "./api.js";
import { el, field, plural, show } from "./dom.js";
import { current, state, trouble } from "./state.js";

const versions = ["base", "ours", "theirs", "result"];
const choice = { from: "base", to: "result", algorithm: "histogram", space: "", context: "3" };

const select = (name, options, redraw) => el("select", { onchange: (e) => { choice[name] = e.target.value; redraw(); } },
  options.map(([v, t]) => el("option", { value: v, selected: choice[name] === v }, t)));

const cell = (no, parts, kind) => [el("td", { class: "no" }, no || ""), el("td", { class: kind }, el("code", {}, (parts ?? []).map((p) => (p.changed ? el("mark", {}, p.text) : p.text))))];

function row(r) {
  if (r.fold) return el("tr", { class: "folded" }, el("td", { colspan: "4" }, plural(r.fold, "equal line")));
  if (!r.new && r.a && r.b) return el("tr", {}, cell(r.a, r.old, ""), cell(r.b, r.old, ""));
  return el("tr", {}, cell(r.a, r.old, r.a ? "old" : "none"), cell(r.b, r.new, r.b ? "new" : "none"));
}

export async function diff(main) {
  if (!current()) return show(main, el("p", {}, "There is no file to compare."));
  const out = el("div", {});
  const draw = async () => {
    try {
      const { rows, moves } = await get("diff", { path: state.path, ...choice });
      const changed = rows.some((r) => !r.fold && !(r.a && r.b && !r.new));
      show(out,
        moves.map((m) => el("p", { class: "note" }, `${plural(m.a1 - m.a0, "line")} moved from line ${m.a0 + 1} to line ${m.b0 + 1}.`)),
        changed ? el("div", { class: "scroll" }, el("table", { class: "sides2" }, el("colgroup", {}, el("col", { class: "no" }), el("col"), el("col", { class: "no" }), el("col")), el("thead", {}, el("tr", {}, el("th", { colspan: "2" }, choice.from), el("th", { colspan: "2" }, choice.to))), el("tbody", {}, rows.map(row)))) : el("p", {}, "The two versions are equal."));
      trouble(null);
    } catch (err) {
      show(out);
      trouble(err);
    }
  };
  const names = versions.map((v) => [v, v === "result" ? "result" : `${v} (${state.session.names[v]})`]);
  show(main, el("h1", {}, state.path),
    el("div", { class: "fields" }, field("From", select("from", names, draw)), field("To", select("to", names, draw)),
      field("Method", select("algorithm", state.meta.algorithms.map((a) => [a, a]), draw)),
      field("Blanks", select("space", [["", "count"], ["end", "not at the end"], ["amount", "not how many"], ["all", "not at all"]], draw)),
      field("Around it", select("context", [["0", "nothing"], ["3", "3 lines"], ["10", "10 lines"], ["100000", "everything"]], draw))), out);
  await draw();
}
