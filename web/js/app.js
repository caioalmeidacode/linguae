import { S, $, $$, esc, icon, summary, refreshState, loadLanguage, saveSettings, stayAlive, tried, toast } from "./core.js";
import { attach } from "./logo.js";
import { home, nextLesson } from "./home.js";
import { showModule, openModule, step, speak, wireModule, firstLesson } from "./module.js";
import { start, open, inSession, inResult, onLeave, wireSession, sessionKey } from "./session.js";
import { settings, welcome } from "./settings.js";
import { dialogOpen, dismiss } from "./dialog.js";
import { wire } from "./card.js";
import { play, stop } from "./audio.js";

let view = "home";

function bar() {
  $("#bar").innerHTML = `<div class="mark"><canvas></canvas><b>Linguae</b></div>
    <nav id="nav"><kbd>Q</kbd>${S.languages.map(l => `<button data-lang="${l.code}"${l.code === S.code ? ' aria-current="page"' : ""}>${esc(l.name)}${l.due ? `<i>${l.due}</i>` : ""}</button>`).join("")}<kbd>E</kbd></nav>
    <div class="bar-end"><button class="btn" data-settings>${icon("gear")}Settings</button></div>`;
  attach($("#bar canvas"));
}

function draw() {
  bar();
  if (view === "module") showModule(openModule());
  else home();
}

const change = tried(async code => {
  stop();
  S.code = code;
  if (!S.data[code]) await loadLanguage(code);
  view = "home";
  draw();
  $("#main").scrollTop = 0;
  await saveSettings({ language: code });
});

function turn(by) {
  const at = S.languages.findIndex(l => l.code === S.code);
  change(S.languages[(at + by + S.languages.length) % S.languages.length].code);
}

function goHome() {
  stop();
  view = "home";
  draw();
  $("#main").scrollTop = 0;
}

function goModule(id) {
  view = "module";
  showModule(id);
}

function begin(what) {
  if (what === "next") {
    const next = nextLesson();
    if (next) start({ mode: "lesson", module: next.module.id, lesson: next.index });
  } else start({ mode: what });
}

document.addEventListener("click", event => {
  const el = event.target.closest("button");
  if (!el || inSession() || inResult()) return;
  const d = el.dataset;
  if (d.lang) change(d.lang);
  else if ("settings" in d) settings(draw);
  else if ("home" in d) goHome();
  else if (d.module) goModule(d.module);
  else if (d.start) begin(d.start);
});

document.addEventListener("keydown", event => {
  if (dialogOpen()) {
    if (event.key === "Escape") dismiss();
    return;
  }
  if (inSession() || inResult()) {
    if (sessionKey(event)) event.preventDefault();
    return;
  }
  const field = event.target.closest("input, select, textarea");
  if (event.key === "Escape") {
    if (field) field.blur();
    else if (view === "module") goHome();
    return;
  }
  if (field || event.ctrlKey || event.altKey || event.metaKey) {
    if (field?.id === "find" && (event.key === "ArrowDown" || event.key === "Enter")) { field.blur(); step(1); event.preventDefault(); }
    return;
  }
  const key = event.key.toLowerCase();
  if (view === "module") {
    const actions = {
      arrowdown: () => step(1), arrowup: () => step(-1), " ": speak,
      l: () => start({ mode: "lesson", module: openModule(), lesson: firstLesson() }),
      t: () => openModule() !== "judo" && start({ mode: "test", module: openModule() }),
      "/": () => $("#find")?.focus(),
    };
    if (actions[key]) { event.preventDefault(); actions[key](); return; }
  } else {
    if (key === "r" && summary().due) return begin("review");
    if (key === "l") return begin("next");
    if (key.startsWith("arrow")) {
      const cards = $$(".module, .hero-do button"), at = cards.indexOf(document.activeElement);
      const by = { arrowright: 1, arrowleft: -1, arrowdown: 4, arrowup: -4 }[key];
      const next = at < 0 ? $$(".module")[0] : cards[Math.min(cards.length - 1, Math.max(0, at + by))];
      next?.focus();
      event.preventDefault();
      return;
    }
  }
  if (key === "q") turn(-1);
  else if (key === "e") turn(1);
});

onLeave(request => {
  if (request.module) goModuleAgain(request);
  else goHome();
});

function goModuleAgain(request) {
  view = "module";
  bar();
  showModule(request.module, request.mode === "belt" ? { tab: "belts", belt: request.belt } : request.mode === "drill" ? { tab: "drill" } : {});
}

wire(document.body, play);
wireModule($("#main"), start);
wireSession(document.body);

(async () => {
  try {
    const state = await refreshState();
    S.code = state.session?.request.lang || S.settings.language || "la";
    await loadLanguage(S.code);
    stayAlive();
    draw();
    if (!S.settings.meanings) {
      await welcome();
      draw();
    } else if (state.session) open(state.session);
  } catch (e) {
    toast(e.message, "error");
  }
})();
