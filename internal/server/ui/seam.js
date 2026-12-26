// The seam: a dashed thread where the versions hold together, and an open
// slit with a pin where they do not.
import { el, svg } from "./dom.js";

const words = { o: "changed by ours", t: "changed by theirs", b: "the same change on both sides", d: "a conflict that is settled", c: "a conflict that is open" };

// strip draws a whole file as one seam from left to right.
export function strip(seam, width = 340) {
  const n = seam.length, step = Math.min(34, width / Math.max(n, 1));
  const used = n * step, x0 = 10;
  const parts = [];
  let from = 0;
  for (let i = 0; i < n; i++) {
    const c = seam[i], x = x0 + i * step, mid = x + step / 2, r = Math.min(12, step / 2 - 1);
    if (c === "c") {
      parts.push(svg("line", { x1: from, x2: mid - r, y1: 13, y2: 13, class: "thread" }));
      from = mid + r;
      parts.push(svg("path", { d: `M${mid - r} 13Q${mid} 1 ${mid + r} 13`, class: "slit ours" }), svg("path", { d: `M${mid - r} 13Q${mid} 25 ${mid + r} 13`, class: "slit theirs" }));
    } else if (c === "d") {
      parts.push(svg("path", { d: `M${mid - 4} 8l8 10m0 -10l-8 10`, class: "cross" }));
    } else {
      parts.push(svg("rect", { x: mid - 4, y: 6, width: 8, height: 14, rx: 1, class: "patch " + { o: "ours", t: "theirs", b: "both" }[c] }));
    }
  }
  parts.unshift(svg("line", { x1: from, x2: Math.max(used + 20, 60), y1: 13, y2: 13, class: "thread" }));
  const counts = Object.entries(words).map(([c, w]) => [seam.split(c).length - 1, w]).filter(([k]) => k).map(([k, w]) => `${k} times ${w}`);
  return svg("svg", { class: "strip", viewBox: `0 0 ${width + 24} 26`, width: width + 24, height: 26, role: "img", "aria-label": counts.join(", ") || "no changes" }, parts);
}

// slit is the open seam beside a conflict. It is drawn again when the
// conflict grows or shrinks.
export function slit() {
  const node = el("div", { class: "slitbox", "aria-hidden": "true" });
  new ResizeObserver(([entry]) => {
    const h = Math.round(entry.contentRect.height), bend = Math.min(46, h / 2);
    if (h < 10) return;
    const side = (x) => `M30 0C30 ${bend / 2} ${x} ${bend / 2} ${x} ${bend}V${h - bend}C${x} ${h - bend / 2} 30 ${h - bend / 2} 30 ${h}`;
    const mid = Math.min(h / 2, 90);
    node.replaceChildren(svg("svg", { width: 60, height: h, viewBox: `0 0 60 ${h}` },
      svg("path", { d: side(8) + side(52), class: "hole" }),
      svg("path", { d: side(8), class: "slit ours" }), svg("path", { d: side(52), class: "slit theirs" }),
      svg("line", { x1: 2, x2: 50, y1: mid + 9, y2: mid - 7, class: "pin" }), svg("circle", { cx: 51, cy: mid - 7.5, r: 4.5, class: "head" })));
  }).observe(node);
  return node;
}
