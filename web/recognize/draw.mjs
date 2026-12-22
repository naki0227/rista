// From pen to reading (ADR 0020, 段階 3, 試案): a person draws a magic circle, the recognizer finds its elements,
// the person types the text of each, and the reading goes to the confirmation screen (view.mjs), where every
// element is confirmed before it runs (D0020-1). No letter is recognized (D0020-3). Nothing is sent or stored.
//
// The panel either takes strokes or takes texts. It takes texts only when everything drawn was read; a press on
// the paper then goes to the field of what is pressed, and draws nothing. Any change of the strokes drops the
// reading and what the confirmation screen has of it. The texts stay with their strokes (found.mjs).
import { attachPalette } from "../editor/palette.mjs";
import { LEFTOVER, createFound } from "./found.mjs";
import { foundItem, leftoverItem, note } from "./items.mjs";
import { createPaper, cutOut } from "./paper.mjs";
import { attachPen } from "./pen.mjs";
import { numbered } from "./row.mjs";
import { MAX_POINTS, MAX_STROKES, SIZE, createStrokes, pathOf } from "./strokes.mjs";

const TOO_MUCH = `これ以上は描けません（線 ${MAX_STROKES} 本、点 ${MAX_POINTS} 個まで）。「1 つ戻す」か「全部消す」で減らしてください。`;
const UNREADABLE = {
  "too-complex": "線が多すぎるか、込み入りすぎていて読めません。線を減らして描いてください。",
  "too-large": TOO_MUCH,
};
const CHECKING = "下の「読み取った魔法陣を確かめてから実行する」で検査しています…";
const WENT_ON = "下の「読み取った魔法陣を確かめてから実行する」に進みました。要素を 1 つずつ確かめてください。";

// attachDrawing wires the panel root. gate reads strokes (gate.mjs), and confirmation is the screen of view.mjs.
export function attachDrawing({ root, gate, confirmation }) {
  const $ = (id) => root.querySelector(`#draw-${id}`);
  const [paper, status, undo, clear, read, more, panel, title, notes, tools, list, left, next] =
    ["paper", "status", "undo", "clear", "read", "more", "found", "title", "notes", "tools", "rows", "left", "next"].map($);
  const strokes = createStrokes();
  const shown = createPaper($("canvas"));
  const texts = new Map(); // what was typed, by the strokes it was typed for
  let found = null; // what was read from the present strokes
  let chosen = null; // the ID of the element in use
  let fields = new Map(); // ID -> its item in the list, {item, input}
  let field = null; // the one that the palette writes to
  let turn = 0; // only the last reading asked for is shown

  const writing = () => found !== null && !found.blocked; // texts are taken, not strokes

  function tell(text, error = false) {
    status.textContent = text;
    status.classList.toggle("error", error);
  }

  const drawMarks = () => shown.found(found, chosen);

  function buttons() {
    undo.disabled = !strokes.canUndo;
    clear.disabled = strokes.items.length === 0;
    more.hidden = !writing();
    paper.classList.toggle("writing", writing());
  }

  // forget drops the reading. While a stroke is being drawn the panel keeps its height, so that the page does
  // not get shorter and move the paper under the pen; a button gives the room back.
  function forget() {
    confirmation.close("描いた線が変わったので、確認をやめました。何も実行していません。");
    if (!strokes.current) panel.style.minHeight = "";
    if (!found) return;
    if (strokes.current) panel.style.minHeight = `${panel.offsetHeight}px`;
    found = null;
    chosen = null;
    field = null;
    fields = new Map();
    for (const part of [notes, list]) part.replaceChildren();
    title.textContent = "";
    tools.hidden = true;
    drawMarks();
    buttons();
  }

  // changed shows the strokes after a button changed them.
  function changed(text) {
    forget();
    shown.strokes(strokes.items);
    buttons();
    tell(text);
  }

  attachPen(paper, strokes, {
    open: () => !writing(),
    began() {
      forget();
      shown.current(strokes.current);
    },
    drew: () => shown.current(strokes.current),
    ended() {
      shown.ended(strokes.items.at(-1));
      buttons();
      tell("");
    },
    cancelled() {
      shown.strokes(strokes.items);
      tell("描いている途中で止められたので、その線は消しました。もう一度描いてください。");
    },
    full: () => tell(TOO_MUCH, true),
  });

  function choose(id) {
    if (chosen === id) return;
    fields.get(chosen)?.item.classList.remove("chosen");
    chosen = id;
    fields.get(id)?.item.classList.add("chosen");
    drawMarks();
  }

  // goTo gives the element's field the focus, or its item when it has none.
  function goTo(id) {
    const { item, input } = fields.get(id);
    (input ?? item).focus({ preventScroll: true });
    item.scrollIntoView({ block: "center" });
  }

  function erase(ids, name) {
    strokes.remove(ids);
    changed(`${name} の線を消しました。「1 つ戻す」で戻せます。描き直してから、もう一度読み取ってください。`);
    read.focus({ preventScroll: true });
    paper.scrollIntoView({ block: "nearest" });
  }

  const drawn = (ids) => strokes.items.filter((s) => ids.includes(s.id));

  function typed() {
    const blanks = found.blanks();
    next.disabled = blanks.length > 0;
    left.textContent = blanks.length ? `文がまだ空です: ${blanks.map(numbered).join("、")}。すべて入れるまで、先へは進めません。` : "文がそろいました。次の画面で、要素を 1 つずつ確かめてから実行します。";
  }

  function addRow(row) {
    const parts = foundItem(row, {
      picture: cutOut(drawn(row.strokes), row.box),
      text: found.hasField(row) ? found.textOf(row) : null,
      typed(text) {
        confirmation.close("描いた所の文が変わったので、確認をやめました。何も実行していません。");
        found.setText(row.id, text);
        typed();
      },
      choose: () => choose(row.id),
      entered() {
        const blank = found.blanks()[0];
        if (blank) goTo(blank.id);
      },
      show() {
        choose(row.id);
        paper.scrollIntoView({ block: "center" });
      },
      erase: () => erase(row.strokes, numbered(row)),
    });
    parts.input?.addEventListener("focus", () => (field = parts.input));
    parts.item.classList.toggle("chosen", row.id === chosen);
    fields.set(row.id, parts);
    return parts.item;
  }

  // mended takes a text that was changed on the confirmation screen at once, so that none is lost however that
  // screen is left. A circle that gets a text there gets a field here.
  function mended(id, text) {
    found.setText(id, text);
    const { item, input } = fields.get(id);
    if (input) input.value = text;
    else item.replaceWith(addRow(found.rowOf(id)));
    typed();
  }

  // show puts what was found on the screen: the texts to type, or what to mend first.
  function show() {
    panel.style.minHeight = "";
    const count = (kind) => found.rows.filter((r) => r.kind === kind).length;
    title.textContent = `円 ${count("circle")} 個と文 ${count("segment")} 個を見つけました`;
    fields = new Map();
    notes.replaceChildren(
      ...found.problems.map((t) => note(t, "stop")),
      ...found.leftovers.map((l, i) => leftoverItem(`!${i + 1}`, LEFTOVER, cutOut(drawn(l.strokes), l.box), () => erase(l.strokes, `!${i + 1}`))),
      ...found.notes.map((t) => note(t, "look")),
      ...found.plain.map((t) => note(t, "plain")),
      // Where nothing can be typed yet, the doubts have no rows to be in.
      ...(found.blocked ? found.rows.flatMap((r) => r.doubts.map((d) => note(`${numbered(r)}: ${d.text}`, "look"))) : []),
    );
    tools.hidden = !writing();
    if (writing()) {
      list.replaceChildren(...found.rows.map(addRow));
      field = [...fields.values()].find((f) => f.input)?.input ?? null;
      typed();
    }
    buttons();
    drawMarks();
  }

  async function readStrokes() {
    const mine = ++turn;
    const asked = strokes.revision;
    if (strokes.items.length === 0) return tell("まだ何も描いていません。");
    const { items } = strokes;
    tell("読み取っています…（最初は読み取り用の WASM を読み込みます）");
    await new Promise((done) => setTimeout(done, 20)); // let the page show it: reading holds the page
    let answer;
    try {
      answer = await gate.read(items.map((s) => s.points));
    } catch (error) {
      if (mine === turn) tell(`読み取り用の WASM を使えません — ${error.message}。線はそのままです。もう一度押すと、やり直します。`, true);
      return;
    }
    if (mine !== turn) return;
    if (strokes.revision !== asked || strokes.current) return tell("読み取っている間に線が変わったので、その読み取りは使いません。描き終えてから、もう一度読み取ってください。");
    if (answer.error) return tell(UNREADABLE[answer.kind] ?? `読み取れませんでした — ${answer.error}`, true);
    confirmation.close("読み取り直したので、前の確認をやめました。何も実行していません。");
    chosen = null;
    found = createFound(answer, items, texts);
    show();
    const kept = found.rows.filter((r) => r.kept).length;
    if (found.blocked) return tell("まだ先へは進めません。「✕」と「!」の所を直して、もう一度読み取ってください。続けて描けます。", true);
    tell(`${kept ? `線が同じ要素 ${kept} 個に、前に入れた文を入れました。` : ""}図の番号と見比べて、文を入れてください。文字は読み取っていません。拾われていない文があれば、「描き足す」で描き直します。`);
    if ([read, document.body, null].includes(document.activeElement)) title.focus({ preventScroll: true });
  }

  // comeBack shows this panel again, also when it was closed meanwhile.
  function comeBack(text) {
    root.open = true;
    tell(text);
  }

  // toConfirmation hands the filled reading over. What is changed there comes back at once (mended).
  async function toConfirmation() {
    const reading = writing() ? found.fill() : null;
    if (!reading) return;
    const opened = confirmation.open({
      reading, ink: pathOf(strokes.items), notes: found.tableNotes, pressed: next,
      changed: mended,
      gone: () => [CHECKING, WENT_ON].includes(status.textContent) && tell(""), // it is not true any more
      back() {
        comeBack("描いた所に戻りました。線と文はそのままです。");
        title.focus({ preventScroll: true });
        root.scrollIntoView();
      },
      cancelled() {
        comeBack("確認を取り消しました。線と文はそのままです。文を直すか、もう一度「次へ」を押してください。");
        (next.disabled ? title : next).focus();
      },
    });
    tell(CHECKING); // after open, which first leaves the reading before
    const { shown: there, why } = await opened;
    if (why) tell(why, true);
    else if (there) tell(WENT_ON);
  }

  read.addEventListener("click", readStrokes);
  next.addEventListener("click", toConfirmation);
  more.addEventListener("click", () => {
    changed("描き足せます。終わったら、もう一度読み取ってください。同じ線の文は残っています。");
    read.focus({ preventScroll: true });
    paper.scrollIntoView({ block: "nearest" });
  });
  undo.addEventListener("click", () => {
    const what = { stroke: "最後の線を消しました", clear: "消した線を全部戻しました", remove: "消した線を戻しました" }[strokes.undo()];
    if (what) changed(`${what}。線は ${strokes.items.length} 本です。`);
    if (undo.disabled) read.focus({ preventScroll: true }); // a button that goes off loses the focus
  });
  clear.addEventListener("click", () => {
    strokes.clear();
    changed("全部消しました。「1 つ戻す」で戻せます。");
    undo.focus({ preventScroll: true });
  });
  paper.addEventListener("click", (event) => {
    if (!writing()) return;
    const box = paper.getBoundingClientRect();
    const row = found.at(((event.clientX - box.left) / box.width) * SIZE, ((event.clientY - box.top) / box.height) * SIZE);
    if (row) goTo(row.id);
  });
  for (const button of root.querySelectorAll("[data-open]")) {
    button.addEventListener("click", () => {
      const other = document.getElementById(button.dataset.open);
      other.open = true;
      other.querySelector("summary").focus();
      other.scrollIntoView();
    });
  }
  attachPalette($, () => field);
  window.addEventListener("resize", drawMarks); // the strokes scale with the paper, the marks keep their size
  read.disabled = false;
  buttons();
}
