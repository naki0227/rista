// Undo and redo of the editor (docs/adr/0017-spatial-editor.md, 決定 7). It keeps whole diagrams: the
// operations (ops.mjs) never change one in place, so a kept diagram stays as it was. A commit with the
// same coalesce key as the one before replaces it, so that a drag or the typing of one text is one step.
// At most limit steps are kept; the oldest go first. No DOM.
export class History {
  #past = [];
  #future = [];
  #key = null;

  constructor(initial, { limit = 200 } = {}) {
    this.present = initial;
    this.limit = limit;
  }

  // commit makes next the present; label names the step (for a menu), coalesce merges steps.
  commit(next, { label = "", coalesce = null } = {}) {
    if (coalesce !== null && coalesce === this.#key && this.#past.length > 0) {
      this.present = next;
      this.#future = [];
      return next;
    }
    this.#past.push({ diagram: this.present, label });
    if (this.#past.length > this.limit) this.#past.shift();
    this.present = next;
    this.#future = [];
    this.#key = coalesce;
    return next;
  }

  get canUndo() {
    return this.#past.length > 0;
  }

  get canRedo() {
    return this.#future.length > 0;
  }

  // undo goes back one step and returns the present; with nothing to undo it returns it unchanged.
  undo() {
    const step = this.#past.pop();
    if (!step) return this.present;
    this.#future.push({ diagram: this.present, label: step.label });
    this.present = step.diagram;
    this.#key = null;
    return this.present;
  }

  redo() {
    const step = this.#future.pop();
    if (!step) return this.present;
    this.#past.push({ diagram: this.present, label: step.label });
    this.present = step.diagram;
    this.#key = null;
    return this.present;
  }
}
