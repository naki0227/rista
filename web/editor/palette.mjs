// The palette of the editor's text field (docs/adr/0017-spatial-editor.md, 段階 7c, D0017-8): keys for
// what a statement needs and a keyboard lacks. The marks ᛫ and ᚛᚜ and the space are always there; the
// letters are the alphabet of the drawing's pack, which its dictionary lists (dist/packs/<id>.json), so a
// pack in Latin letters has none. A circle's segment is one statement, so ᛬ is not needed.
//
// A key goes to the caret of the field, in place of what is selected. The focus: a mouse click ends in the
// field, to go on typing; a key press stays on its key, and a touch keeps the focus where it was, so that
// writing with the palette does not open the on-screen keyboard. The palette is one stop of Tab; ← → Home
// End move in it. Each key says what the field holds now to a screen reader.
import { close, insertAt, item, open } from "../examples.mjs";
import { loadDictionary } from "../dictionary.mjs";

// lettersOf returns the letters of a dictionary, [{rune, key}]: key is the Latin transliteration.
export function lettersOf(dict) {
  return (Array.isArray(dict?.letters) ? dict.letters : []).filter((l) => typeof l?.rune === "string" && typeof l?.key === "string");
}

// moveTo returns the index that a key moves to from i among n keys, or -1 when it does not move.
export function moveTo(key, i, n) {
  if (key === "ArrowRight") return (i + 1) % n;
  if (key === "ArrowLeft") return (i - 1 + n) % n;
  return key === "Home" ? 0 : key === "End" ? n - 1 : -1;
}

function letterButton({ rune, key }) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "letter";
  button.dataset.rune = rune;
  button.setAttribute("aria-label", `${rune} ルーン ${key}`);
  button.title = `ルーン ${rune}（翻字 ${key}）を欄に入れる`;
  const glyph = button.appendChild(document.createElement("span"));
  glyph.className = "runic";
  glyph.lang = "non-Runr";
  glyph.textContent = rune;
  button.appendChild(document.createElement("small")).textContent = key;
  return button;
}

// attachPalette wires the palette to a field, or to what a function gives as the field in use (the drawing's
// texts, web/recognize/draw.mjs, have one field each), and returns {show(pack)}, which puts in the letters of a pack.
// $ finds the elements of the panel by the end of their ID, as in view.mjs.
export function attachPalette($, given, load = loadDictionary) {
  const fieldNow = typeof given === "function" ? given : () => given;
  const bar = $("palette");
  const letters = $("letters");
  const buttons = () => [...bar.querySelectorAll("button")];
  let shown = 0; // counts show, so that a dictionary that comes late does not replace a newer pack's
  let toField = false; // whether the click that a pointer began ends in the field

  // One key of the palette is a stop of Tab: the last one used.
  function stop(at) {
    for (const button of buttons()) button.tabIndex = button === at ? 0 : -1;
  }

  // Taken before the browser moves the focus to the key; browsers differ in whether they do.
  bar.addEventListener("pointerdown", (event) => {
    toField = event.pointerType === "mouse" || document.activeElement === fieldNow();
  });
  bar.addEventListener("mousedown", (event) => event.preventDefault());
  bar.addEventListener("click", (event) => {
    const button = event.target.closest("button");
    const field = fieldNow();
    if (!button || !field) return;
    if (button === $("insert-string")) insertAt(field, open, close);
    else insertAt(field, button.dataset.rune ?? (button === $("insert-item") ? item : " "));
    stop(button);
    if (event.detail !== 0 && toField) field.focus(); // detail is 0 for a key press
    toField = false;
    $("palette-said").textContent = `${button.getAttribute("aria-label") ?? button.textContent}。欄: ${field.value}`;
  });
  bar.addEventListener("keydown", (event) => {
    const all = buttons();
    const to = moveTo(event.key, all.indexOf(document.activeElement), all.length);
    if (to < 0 || event.ctrlKey || event.metaKey || event.altKey) return;
    event.preventDefault();
    stop(all[to]);
    all[to].focus();
  });
  stop(buttons()[0]);

  return {
    async show(pack) {
      const mine = ++shown;
      let list = [];
      let note = "";
      // The drawing is in the new pack already: the letters of the old one would write wrong names.
      letters.replaceChildren();
      $("palette-note").textContent = "";
      stop(buttons()[0]);
      try {
        list = lettersOf(await load(pack));
      } catch (error) {
        note = `このパックの字母を読めません — ${error.message}`;
      }
      if (mine !== shown) return;
      letters.replaceChildren(...list.map(letterButton));
      $("palette-note").textContent = note;
      stop(buttons()[0]);
    },
  };
}
