// Looking closer at the drawing of the page: a circle, or a statement on its ring.
import { BAND } from "./arc.mjs";
import { focus } from "./circle.mjs";

const SMALL_PX = 11; // letters smaller than this on the screen are brought closer, to
const CLOSE_PX = 15;

// attachPreview wires the presses on svg and the button that shows all. note tells the text of a pressed
// statement upright, for on the lower half of a ring the letters stand on their heads, until something else is
// pressed. It returns {zoom(id or null), again()}.
export function attachPreview(svg, zoomOut, note) {
  let said = null; // {text, before}: what note says of a statement, and what it said
  const quiet = () => {
    if (said && note.textContent === said.text) note.textContent = said.before;
    said = null;
  };
  let zoomed = null; // id of the circle shown close up, or null for all

  // zoom shows one circle close up, so the small inner circles can be read.
  function zoom(id) {
    zoomed = id !== null && focus(svg, id) ? id : null;
    if (zoomed === null) focus(svg, null);
    shown();
  }
  function shown() {
    svg.classList.toggle("zoomed", zoomed !== null);
    zoomOut.hidden = zoomed === null;
  }

  // closer brings the statement g to a size that can be read, when its letters are small on the screen.
  function closer(g) {
    const hit = g.querySelector(".hit");
    const letter = Number(hit.getAttribute("stroke-width")) / BAND;
    const px = letter * svg.getScreenCTM().a;
    if (px >= SMALL_PX) return;
    const b = hit.getBBox();
    const { width, height } = svg.getBoundingClientRect();
    const side = Math.max((Math.min(width, height) / CLOSE_PX) * letter, 1.2 * Math.max(b.width, b.height));
    svg.setAttribute("viewBox", `${b.x + (b.width - side) / 2} ${b.y + (b.height - side) / 2} ${side} ${side}`);
    zoomed = g.closest("g.circle").dataset.id;
    shown();
  }

  svg.addEventListener("click", (event) => {
    const circle = event.target.closest?.("g.circle");
    const own = event.target.closest?.(".anchor, g.text")?.dataset.id;
    const text = own === undefined ? null : [...circle.querySelectorAll("g.text")].find((g) => g.dataset.id === own);
    quiet();
    if (text) {
      said = { text: `文: ${text.getAttribute("aria-label")}`, before: note.textContent };
      note.textContent = said.text;
      return closer(text);
    }
    const id = circle?.dataset.id || null;
    // The outermost circle, or the one already close up, goes back to all.
    zoom(id === zoomed || circle === svg.querySelector("g.circle") ? null : id);
  });
  zoomOut.addEventListener("click", () => (quiet(), zoom(null)));
  return { zoom, again: () => zoom(zoomed) };
}
