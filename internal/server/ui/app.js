import { bar } from "./bar.js";
import { el, show } from "./dom.js";
import { load, onchange, state, trouble } from "./state.js";
import { files } from "./files.js";
import { keys, merge } from "./merge.js";
import { diff } from "./diff.js";
import { result } from "./result.js";
import { log } from "./log.js";
import { tryout } from "./try.js";
import { rules } from "./rules.js";
import { about } from "./about.js";

const pages = {
  files: ["Files", files],
  merge: ["Merge", merge],
  diff: ["Compare", diff],
  result: ["Result", result],
  log: ["Log", log],
  try: ["Try", tryout],
  rules: ["Rules", rules],
  about: ["About", about],
};
const withFile = ["merge", "diff", "result"];

const main = document.getElementById("main");
const nav = document.getElementById("nav");
const link = (name, path) => `#/${name}${withFile.includes(name) && path ? "/" + encodeURIComponent(path) : ""}`;
const go = (name, path) => { location.hash = link(name, path); };

let shown = "";

async function draw() {
  const [name, arg = ""] = location.hash.replace(/^#\/?/, "").split("/");
  const page = pages[name] ? name : "files", at = decodeURIComponent(arg);
  if (withFile.includes(page) && at) state.path = at;
  const top = shown === page + at ? scrollY : 0;
  try {
    await load();
    show(nav, Object.entries(pages).map(([id, [title]]) => el("a", { href: link(id, state.path), "aria-current": id === page ? "page" : null }, title)));
    bar(document.getElementById("bar"), page, go);
    document.title = pages[page][0] + " - seamline";
    main.dataset.page = page;
    await pages[page][1](main, at);
  } catch (err) {
    trouble(err);
  }
  if (page !== "rules" || !at) scrollTo(0, top);
  shown = page + at;
}

onchange(draw);
addEventListener("hashchange", () => { trouble(null); draw(); });
addEventListener("keydown", (e) => { if (main.dataset.page === "merge") keys(e); });
draw();
