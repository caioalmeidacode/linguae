import { $, esc } from "./core.js";

let close = null;

export const dialogOpen = () => Boolean(close);
export const dismiss = () => close?.();

export function modal(html, { locked = false } = {}) {
  close?.();
  const el = document.createElement("div");
  el.className = "overlay";
  el.innerHTML = `<div class="modal" role="dialog" aria-modal="true">${html}</div>`;
  document.body.append(el);
  close = locked ? () => { } : () => { el.remove(); close = null; el.dispatchEvent(new Event("closed")); };
  el.addEventListener("click", event => {
    if (event.target === el || event.target.closest("[data-dismiss]")) close?.();
  });
  $("button, input", el)?.focus();
  return { el, close: () => { el.remove(); close = null; } };
}

export function ask(title, text, yes, no) {
  return new Promise(done => {
    const m = modal(`<div class="modal-head"><h2>${esc(title)}</h2></div><div class="modal-body"><p>${esc(text)}</p></div>
      <div class="modal-foot"><button class="btn" data-no>${esc(no)}</button><button class="btn primary" data-yes>${esc(yes)}</button></div>`);
    const end = value => { m.close(); done(value); };
    $("[data-yes]", m.el).onclick = () => end(true);
    $("[data-no]", m.el).onclick = () => end(false);
    m.el.addEventListener("closed", () => done(false));
    $("[data-yes]", m.el).focus();
  });
}
