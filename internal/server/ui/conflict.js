import { el, plural, show } from "./dom.js";
import { slit } from "./seam.js";
import { act, state } from "./state.js";

const names = { ours: "ours", theirs: "theirs", base: "the base", "ours+theirs": "both, ours first", "theirs+ours": "both, theirs first", edit: "edited by hand" };

const piece = (p) => (p.changed ? el("mark", {}, p.text) : p.text);

// side shows the lines of one version, with the words that it changed.
function side(which, name, lines, marks, from) {
  return el("div", { class: "side " + which },
    el("h3", {}, el("b", {}, which), " ", name),
    lines.length ? lines.map((l, i) => el("div", { class: "line" }, el("span", { class: "no" }, from + i + 1), el("code", {}, marks?.[i]?.map(piece) ?? l, !l && " "))) : el("p", { class: "nothing" }, "removed here"));
}

function editor(box, chunk, take) {
  const start = chunk.result ?? chunk.offers?.[0]?.lines ?? [...chunk.lines.ours, ...chunk.lines.theirs];
  const area = el("textarea", { rows: Math.min(20, start.length + 2), spellcheck: "false", "aria-label": "Lines of the result" });
  area.value = start.join("\n");
  show(box, area, el("p", {},
    el("button", { type: "button", class: "main", onclick: () => take({ take: "edit", lines: area.value === "" ? [] : area.value.split("\n") }) }, "Use these lines"),
    el("button", { type: "button", onclick: () => show(box) }, "Leave it")));
  area.focus();
}

function offer(a, take) {
  return el("li", {},
    el("button", { type: "button", onclick: () => take({ take: "rule", rule: a.rule }) }, "Take this"),
    el("div", {}, el("a", { href: "#/rules/" + a.rule }, a.rule), ` ${a.title} `, el("small", { class: a.level }, a.level),
      el("pre", {}, a.lines.join("\n") || "(no lines)")));
}

const said = (pick) => (pick.take === "rule" ? ["settled by ", el("a", { href: "#/rules/" + pick.rule }, pick.rule)] : [pick.take === "edit" ? "" : "taken: ", names[pick.take]]);

export function conflict(view, chunk, id, from, rows) {
  const take = (pick) => act("pick", { path: state.path, chunk: id, ...pick });
  const button = (what, title) => el("button", { type: "button", class: what, onclick: () => take({ take: what }) }, title);
  const box = el("div", { class: "editor" });
  const edit = el("button", { type: "button", class: chunk.pick ? "link" : null, onclick: () => editor(box, chunk, take) }, "Edit");
  if (chunk.pick) {
    return el("section", { class: "chunk conflict settled", id: "c" + id }, el("div", { class: "gutter" }),
      el("div", { class: "cloth" }, chunk.result.length ? rows(chunk.result, from) : el("p", { class: "nothing" }, "no lines are kept"),
        el("p", { class: "by" }, said(chunk.pick), " ", el("button", { type: "button", class: "link", onclick: () => take({ take: "" }) }, "open it again"), " ", edit), box));
  }
  const { ours, theirs, base } = chunk.lines, n = state.session.names;
  return el("section", { class: "chunk conflict open", id: "c" + id }, slit(),
    el("div", { class: "cloth" },
      chunk.hints?.map((h) => el("p", { class: "hint" }, h.text)),
      el("div", { class: "both" }, side("ours", n.ours, ours, chunk.marks?.ours, chunk.ours.from), side("theirs", n.theirs, theirs, chunk.marks?.theirs, chunk.theirs.from)),
      !chunk.blind && el("details", {}, el("summary", {}, base.length ? `The base had ${plural(base.length, "line")} here` : "The base had nothing here"), base.length > 0 && el("pre", {}, base.join("\n"))),
      el("p", { class: "takes" }, button("ours", "Ours"), button("theirs", "Theirs"),
        ours.length > 0 && theirs.length > 0 && [button("ours+theirs", "Both, ours first"), button("theirs+ours", "Both, theirs first")], !chunk.blind && button("base", "Neither"), edit),
      box,
      chunk.offers?.length > 0 && el("ul", { class: "offers" }, chunk.offers.map((a) => offer(a, take)))));
}
