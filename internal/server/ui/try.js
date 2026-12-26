import { el, field, show } from "./dom.js";
import { act } from "./state.js";

const start = {
  name: "scarf.txt",
  base: "length = 120\nwidth = 20\ncolour = red\n",
  ours: "length = 140\nwidth = 20\ncolour = red\n",
  theirs: "length = 120\nwidth = 25\ncolour = red\n",
};
const area = (id, rows) => el("textarea", { rows, spellcheck: "false", "data-id": id });

export function tryout(main) {
  const name = el("input", { value: start.name, spellcheck: "false" });
  const t = { ours: area("ours", 9), base: area("base", 9), theirs: area("theirs", 9) }, marked = area("marked", 10);
  for (const [k, n] of Object.entries(t)) n.value = start[k];
  const go = async (body) => {
    const out = await act("paste", { name: name.value.trim(), ...body });
    if (out) location.hash = "#/merge/" + encodeURIComponent(out.path);
  };
  show(main, el("h1", {}, "Try your own"),
    el("p", {}, "The text stays on the machine that runs seamline, and is forgotten when it stops. Some rules look at the name of the file."),
    field("Name", name),
    el("h2", {}, "Three versions"),
    el("div", { class: "three" }, field("Ours", t.ours), field("Base", t.base), field("Theirs", t.theirs)),
    el("p", {}, el("button", { type: "button", class: "main", onclick: () => go({ ours: t.ours.value, base: t.base.value, theirs: t.theirs.value }) }, "Merge them")),
    el("h2", {}, "Or a file with conflicts in it"),
    field("With lines of <<<<<<<, ======= and >>>>>>>", marked),
    el("p", {}, el("button", { type: "button", onclick: () => go({ marked: marked.value || " " }) }, "Open it")));
}
