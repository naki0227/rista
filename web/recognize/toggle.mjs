// A button that is on or off (web/recognize/view.mjs): told by aria-pressed, and by "●" before its words when on.
export function createToggle(button, changed) {
  const isOn = () => button.getAttribute("aria-pressed") === "true";
  function set(on) {
    button.setAttribute("aria-pressed", String(on));
    button.textContent = `${on ? "● " : ""}${button.textContent.replace("● ", "")}`;
  }
  button.addEventListener("click", () => {
    set(!isOn());
    changed();
  });
  return { isOn, set };
}
