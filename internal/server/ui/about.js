import { el, show } from "./dom.js";
import { state } from "./state.js";

export function about(main) {
  show(main, el("h1", {}, "About"),
    el("p", {}, "seamline merges two versions of a text that come from the same base. Where only one side changed something it takes the change. Where both did, it asks its rules whether there is a reason to prefer one outcome, says which, and leaves the rest to you."),
    el("h2", {}, "In a repository"),
    el("p", {}, "When git stops with conflicts, open them here. Files are written when you press Save, and only if nobody changed them in the meantime; adding them with git add is up to you."),
    el("pre", {}, "seamline serve -repo ."),
    el("h2", {}, "As the merge driver of git"),
    el("p", {}, "Git can call seamline for every file, so that sure conflicts do not come up at all. This prints what to set:"),
    el("pre", {}, "seamline setup"),
    el("h2", {}, "What it does not know"),
    el("p", {}, "It reads lines and words, not programs. The checks find some merges that broke something without a conflict, but tests find more."),
    el("p", { class: "note" }, "Version " + state.meta.version));
}
