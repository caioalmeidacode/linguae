import { S, $, $$, esc, icon, api, tried, saveSettings, loadLanguage, refreshState, toast, plural } from "./core.js";
import { modal, ask } from "./dialog.js";
import { play } from "./audio.js";

const choice = (name, value, options) => `<div class="seg" data-setting="${name}">${options.map(([v, label]) =>
  `<button data-value="${v}" class="${v === value ? "on" : ""}">${label}</button>`).join("")}</div>`;
const toggle = (name, value, label) => `<button class="switch" role="switch" data-toggle="${name}" aria-checked="${value}" aria-label="${label}"></button>`;
const line = (title, about, control) => `<div class="setting"><div><b>${title}</b>${about ? `<small>${about}</small>` : ""}</div>${control}</div>`;

const link = (url, text) => `<button class="link" data-link="${url}">${text}</button>`;
const CREDITS = `Voices by Kokoro (Latin, English, French) and ${link("https://voicevox.hiroshiba.jp/", "VOICEVOX Nemo")} (Japanese).
  Pictures from ${link("https://game-icons.net", "game-icons.net")} (Lorc, Delapouite and contributors, CC BY 3.0).
  Fonts Geist, Inter, Noto Sans JP and DotGothic16 (SIL Open Font License). Reviews follow the open FSRS schedule.`;

export function settings(changed) {
  const v = S.settings;
  const m = modal(`<div class="modal-head"><h2>Settings</h2><button class="btn icon ghost" data-dismiss aria-label="Close">${icon("close")}</button></div>
    <div class="modal-body settings">
      ${line("Meanings and notes in", "The English course always explains in Portuguese", choice("meanings", v.meanings || "pt", [["pt", "Português"], ["en", "English"]]))}
      ${line("Latin pronunciation", "As in Caesar's Rome, or as in the Church", choice("latin", v.latin, [["classical", "Classical"], ["church", "Church"]]))}
      ${line("Kana above kanji", "", toggle("kana", v.kana, "Kana above kanji"))}
      ${line("Rōmaji", "Japanese in Latin letters", toggle("romaji", v.romaji, "Rōmaji"))}
      ${line("Autoplay", "Says each word when it appears and when it is answered", toggle("autoplay", v.autoplay, "Autoplay"))}
      ${line("Voice speed", `<span id="speed">${Math.round(v.speed * 100)}%</span>`, `<input type="range" id="rate" min="60" max="120" step="5" value="${v.speed * 100}" style="--p:${(v.speed * 100 - 60) / 0.6}%">`)}
      ${line("Start over", "Forgets the words and tests of one language", `<select class="select" id="forget"><option value="">Choose</option>${S.languages.map(l => `<option value="${l.code}">${l.name}</option>`).join("")}</select>`)}
      ${line("Data folder", esc(S.dataDir), `<button class="btn icon" data-folder aria-label="Open the data folder">${icon("folder")}</button>`)}
      <p class="credits">${CREDITS}</p>
    </div>`);
  const apply = tried(async change => {
    await saveSettings(change);
    if ("latin" in change || "meanings" in change) await loadLanguage(S.code);
    changed();
  });
  m.el.addEventListener("click", tried(async event => {
    const el = event.target.closest("button");
    if (!el) return;
    if (el.dataset.value) {
      $$("button", el.parentElement).forEach(b => b.classList.toggle("on", b === el));
      await apply({ [el.parentElement.dataset.setting]: el.dataset.value });
    } else if (el.dataset.toggle) {
      const on = el.getAttribute("aria-checked") !== "true";
      el.setAttribute("aria-checked", on);
      await apply({ [el.dataset.toggle]: on });
    } else if ("folder" in el.dataset) await api("POST", "/api/open-data");
    else if (el.dataset.link) await api("POST", "/api/open-link", { url: el.dataset.link });
  }));
  $("#rate", m.el).addEventListener("input", event => {
    event.target.style.setProperty("--p", (event.target.value - 60) / 0.6 + "%");
    $("#speed").textContent = event.target.value + "%";
  });
  $("#rate", m.el).addEventListener("change", async event => {
    await apply({ speed: event.target.value / 100 });
    play([Object.values(S.data[S.code].voices)[0]]);
  });
  $("#forget", m.el).addEventListener("change", tried(async event => {
    const lang = S.languages.find(l => l.code === event.target.value);
    if (!lang) return;
    if (await ask(`Start ${lang.name} over?`, `${plural(lang.known, "word")} and the tests of this language will be forgotten. This cannot be undone.`, "Start over", "Keep")) {
      const { words } = await api("POST", "/api/forget", { lang: lang.code });
      await Promise.all([refreshState(), loadLanguage(lang.code)]);
      toast(`${plural(words, "word")} forgotten in ${lang.name}`);
      changed();
    }
  }));
}

export function welcome() {
  return new Promise(done => {
    const m = modal(`<div class="modal-head"><h2>Welcome to Linguae</h2></div>
      <div class="modal-body"><p>Which language should explain the words? You can change it later in Settings. The English course always explains in Portuguese.</p>
      <div class="two"><button class="play" data-value="pt"><span><b>Português</b></span></button><button class="play" data-value="en"><span><b>English</b></span></button></div></div>`, { locked: true });
    m.el.addEventListener("click", tried(async event => {
      const value = event.target.closest("[data-value]")?.dataset.value;
      if (!value) return;
      await saveSettings({ meanings: value });
      m.close();
      done();
    }));
  });
}
