import { el, show } from "./dom.js";
import { strip } from "./seam.js";
import { state } from "./state.js";

const word = (f) => (f.open ? `${f.open} open` : f.saved ? "saved" : f.findings ? `${f.findings} to check` : "settled");

export function files(main) {
  const s = state.session;
  show(main,
    el("h1", {}, s.title),
    s.hint && el("p", { class: "note" }, s.hint),
    el("p", {}, "Every file that both sides changed is one seam. A slit is a conflict that waits for you; crossed stitches are one that is settled."),
    el("ul", { class: "seams" }, s.files.map((f) => el("li", {},
      el("a", { href: "#/merge/" + encodeURIComponent(f.path) }, f.path),
      strip(f.seam),
      el("span", { class: "state " + (f.open ? "waits" : f.findings ? "look" : "done") }, word(f)),
      el("small", {}, f.note)))),
    !s.files.length && el("p", {}, "The merge has no file that needs a look."),
    el("p", { class: "legend" },
      el("span", {}, strip("o", 34), "ours changed it"), el("span", {}, strip("t", 34), "theirs did"), el("span", {}, strip("b", 34), "both, in the same way"),
      el("span", {}, strip("c", 34), "open"), el("span", {}, strip("d", 34), "settled")));
}
