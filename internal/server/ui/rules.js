import { el, show } from "./dom.js";
import { state } from "./state.js";

const levels = {
  sure: "Settled without asking: nothing that either side meant is lost.",
  likely: "What most people would do. Settled when you ask for it; look at the outcome.",
  ask: "Only offered beside the conflict.",
};

const cloth = (which, text) => el("div", {}, el("b", {}, which), el("pre", { class: which }, text.replace(/\n$/, "") || " "));

const rule = (r) => el("article", { id: r.id }, el("h3", {}, el("span", {}, r.id), " ", r.title), el("p", {}, r.why),
  r.example && el("div", { class: "example" }, cloth("ours", r.example.ours), cloth("base", r.example.base), cloth("theirs", r.example.theirs), cloth("result", r.example.result)));

export function rules(main, arg) {
  const { rules: all, checks } = state.meta;
  show(main, el("h1", {}, "Rules"),
    Object.entries(levels).map(([level, text]) => [el("h2", {}, level), el("p", {}, text), all.filter((r) => r.level === level).map(rule)]),
    el("h2", {}, "checks"), el("p", {}, "They look at a file when everything in it is settled, for what broke without a conflict."), checks.map(rule));
  document.getElementById(arg)?.scrollIntoView();
}
