import { toMiddle } from "./browser-engine.mjs";

// What scripts/check-arc-browser.mjs measures in a drawing with texts along its rings (web/arc.mjs, web/circle.mjs).

// lettersOf measures the drawing in svg, in the units of the drawing: what is wrong, and how many letters there are.
// Without a font for a character Firefox draws a box with its code, a whole letter wide. It is as wide as that of a
// code that no font has (U+0378), and such a box may lie on its neighbour; the rest is measured for it too.
export const lettersOf = (page, svg) => page.$eval(svg, (root) => {
  const wrong = [];
  const boxes = new Set();
  const boxWidth = (l) => { // at the same place: the box is made for the size on the screen
    const probe = l.parentNode.insertBefore(l.cloneNode(), l);
    probe.textContent = "\u0378";
    const width = probe.getComputedTextLength();
    probe.remove();
    return width;
  };
  let count = 0;
  for (const g of root.querySelectorAll("g.circle")) {
    const [line, outer] = g.querySelectorAll(":scope > .ring");
    const n = (e, k) => Number(e.getAttribute(k));
    const [cx, cy, r, far] = [n(line, "cx"), n(line, "cy"), n(line, "r"), n(outer, "r")];
    const angle = (x, y) => (Math.atan2(x - cx, cy - y) * 180) / Math.PI;
    const start = g.querySelector(".start");
    const at = angle(...["x", "y"].map((k) => n(start, k) * (start.transform.baseVal.consolidate()?.matrix.a ?? 1)));
    const from = (deg) => (((deg - at) % 360) + 360) % 360;
    const anchors = [...g.querySelectorAll(":scope > .anchor")].map((a) => from(angle(n(a, "cx"), n(a, "cy")))).sort((a, b) => a - b);
    for (const s of g.querySelectorAll(":scope > g.text")) {
      const a = [...g.querySelectorAll(":scope > .anchor")].find((e) => e.dataset.id === s.dataset.id);
      const mine = from(angle(n(a, "cx"), n(a, "cy")));
      const next = anchors.find((x) => x > mine + 1e-6) ?? 360;
      const all = [...s.querySelectorAll("text")];
      const said = all.map((l) => l.textContent).join("");
      const bad = (what) => wrong.push(`${g.dataset.id} ${s.dataset.id} ${s.getAttribute("aria-label")}: ${what}`);
      if (said !== s.getAttribute("aria-label").replace(/\s/g, "")) bad(`the letters are ${said}`);
      if (s.querySelector("title").textContent !== s.getAttribute("aria-label")) bad("the tooltip is another text");
      let last = mine;
      let before = null;
      for (const l of all) {
        count++;
        const m = l.transform.baseVal.consolidate().matrix;
        const deg = from(angle(m.e, m.f));
        const k = Math.hypot(m.a, m.b);
        const half = (parseFloat(getComputedStyle(l).fontSize) / 2) * k; // half a letter, as it is drawn
        // Fonts differ in width: two letters may share a third of one at most.
        const width = l.getComputedTextLength() * k;
        const apart = before ? Math.hypot(m.e - before.x, m.f - before.y) - (width + before.width) / 2 : 0;
        const none = l.textContent > "\u024f" ? boxWidth(l) * k : NaN;
        const box = Math.abs(none - width) < 1e-3 * none;
        if (box) boxes.add(l.textContent);
        if (apart < -0.35 * 2 * half && !box && !before.box) bad(`${l.textContent} is ${-apart} into the letter before, of ${2 * half}, widths ${before.width} and ${width}, a box ${none}`);
        before = { x: m.e, y: m.f, width, box };
        const d = Math.hypot(m.e - cx, m.f - cy);
        if (!(deg > last && deg < next)) bad(`${l.textContent} is at ${deg}°, after ${last}° and before ${next}°`);
        if (d - half < r || d + half > far) bad(`${l.textContent} is at ${d} ± ${half}, the band from ${r} to ${far}`);
        // The up of the letter is (b, -a)/k in the drawing: it points away from the centre.
        const up = (m.b * (m.e - cx) - m.a * (m.f - cy)) / (Math.hypot(m.a, m.b) * d);
        if (up < 0.999) bad(`${l.textContent} is turned by ${(Math.acos(up) * 180) / Math.PI}° from outward`);
        last = deg;
      }
      const b = s.getBBox();
      if (all.length && !(b.width > 0 && b.height > 0)) bad(`its box is ${b.width} × ${b.height}`);
    }
  }
  return { count, wrong: wrong.slice(0, 5), boxes: [...boxes].join("") };
});

// hitsOf is what the browser finds at the middle of every statement and of every ᛭, each circle brought close in turn
// (a press on the smallest needs the zoom, as on the page), where that is not the statement or the ᛭.
export const hitsOf = async (page, svg) => (await toMiddle(page, svg), page.$eval(svg, (root) => {
  const view = root.getAttribute("viewBox");
  const wrong = [];
  let count = 0;
  for (const g of root.querySelectorAll("g.circle")) {
    const [cx, cy, r] = ["cx", "cy", "r"].map((k) => Number(g.querySelector(".ring").getAttribute(k)));
    root.setAttribute("viewBox", `${cx - 1.4 * r} ${cy - 1.4 * r} ${2.8 * r} ${2.8 * r}`);
    const at = (e, x, y) => {
      count++;
      const p = new DOMPoint(x, y).matrixTransform(e.getScreenCTM());
      const hit = document.elementFromPoint(p.x, p.y);
      if (hit !== e) wrong.push(`${g.dataset.id} ${e.parentNode.dataset.id} .${e.getAttribute("class")} at ${p.x},${p.y} of ${innerWidth} × ${innerHeight}: ${hit?.outerHTML.slice(0, 120)}`);
    };
    for (const e of g.querySelectorAll(":scope > g.text > .hit")) {
      const m = e.getPointAtLength(e.getTotalLength() / 2);
      at(e, m.x, m.y);
    }
    const start = g.querySelector(":scope > .start");
    at(start, Number(start.getAttribute("x")), Number(start.getAttribute("y")));
  }
  root.setAttribute("viewBox", view);
  return { count, wrong: wrong.slice(0, 5) };
}));
