import { S, esc, icon, entry, cardOf, voiceOf, gloss, current, api, when, percent, tried } from "./core.js";
import { wordHTML, reading, grammar, speaker, emblem, meaning, meter, ruby } from "./show.js";

const NAMES = { la: "Latin", en: "English", ja: "Japanese", fr: "French" };
const GROUPS = {
  te: "Te-waza", koshi: "Koshi-waza", ashi: "Ashi-waza", sutemi: "Sutemi-waza",
  osaekomi: "Osaekomi-waza", shime: "Shime-waza", kansetsu: "Kansetsu-waza",
};
const ORDINALS = ["", "1st", "2nd", "3rd", "4th"];

function table(e) {
  if (!e.table) return "";
  const { title, columns, rows } = e.table;
  return `<table class="forms">${title || columns ? `<thead><tr><th>${esc(title || "")}</th>${(columns || [""]).map(c => `<th>${esc(c)}</th>`).join("")}</tr></thead>` : ""}
    <tbody>${rows.map(r => `<tr><th>${esc(r.label)}</th>${r.cells.map(c =>
      `<td>${esc(c.text)}${c.kana && c.kana !== c.text && S.settings.kana ? `<small lang="ja">${esc(c.kana)}</small>` : ""}</td>`).join("")}</tr>`).join("")}</tbody></table>`;
}

function examples(e) {
  const list = current().language.modules.flatMap(m => m.sentences).filter(s => s.uses.includes(e.id)).slice(0, 2);
  return list.map(s => `<div class="example">${speaker(s.id, "Listen to the sentence")}
    <div><p>${sentenceHTML(s)}</p>${s.romaji && S.settings.romaji ? `<p class="romaji">${esc(s.romaji)}</p>` : ""}<p class="muted">${esc(gloss(s.meaning, s.lang))}</p>
    ${s.note ? `<p class="note">${esc(gloss(s.note, s.lang))}</p>` : ""}</div></div>`).join("");
}

export function sentenceHTML(s) {
  if (s.lang === "ja") return `<span lang="ja">${s.tokens.map(t => ruby(t.ruby)).join("")}</span>`;
  return esc(s.text);
}

function siblings(e) {
  const list = current().same[e.id];
  if (!list) return "";
  return `<h4>In the other languages</h4><div class="siblings">${list.map(o => `<div>
    ${o.voice ? `<button class="btn icon sm say" data-say="${esc(o.voice)}" title="Listen" aria-label="Listen">${icon("sound")}</button>` : "<i></i>"}
    <b>${wordHTML(o)}</b><span class="muted">${o.lang === "ja" && S.settings.romaji ? esc(o.romaji) + ", " : ""}${NAMES[o.lang]}</span></div>`).join("")}</div>`;
}

function technique(e) {
  if (!e.group) return "";
  return `<p class="facts"><span class="chip solid">${GROUPS[e.group]}</span>${e.kyo ? `<span class="chip">${ORDINALS[e.kyo]} kyo</span>` : ""}</p>`;
}

export function video(e) {
  if (!e.video) return "";
  return `<div class="video"><button class="btn" data-video="${esc(e.video)}">${icon("play")}Watch it${e.kodokan ? ", by the Kodokan" : ""}</button>
    <button class="btn ghost" data-link="https://www.youtube.com/watch?v=${esc(e.video)}">${icon("link")}Open on YouTube</button></div>`;
}

function questionHTML(e) {
  const q = e.question;
  return `<h2 class="ask">${esc(gloss(q.ask, e.lang))}</h2><p class="meaning">${esc(gloss(q.right, e.lang))}</p><p class="note">${esc(gloss(q.why, e.lang))}</p>`;
}

export function face(e) {
  if (e.question) return questionHTML(e);
  const path = voiceOf(e.id);
  return `<div class="word">${wordHTML(e)}</div>
    ${e.forms ? `<div class="other-forms">${e.forms.map(esc).join(", ")}</div>` : ""}
    <div class="reading">${reading(e, { pitch: true, kana: true, romaji: true })}</div>
    ${path ? `<div class="listen"><button class="btn say" data-say="${esc(path)}">${icon("sound")}Listen</button><button class="btn say ghost" data-say="${esc(path)}" data-slow>Slowly</button></div>` : ""}
    ${e.sign && meaning(e) === e.sign ? "" : `<p class="meaning">${esc(meaning(e))}</p>`}
    <p class="muted">${esc(grammar(e))}</p>
    ${technique(e)}
    ${e.note ? `<p class="note">${esc(gloss(e.note, e.lang))}</p>` : ""}`;
}

export function wordCard(id) {
  const e = entry(id), card = cardOf(id);
  const memory = card
    ? `<div class="memory">${meter(card.recall)}<p>Chance to recall it today: <b>${percent(card.recall)}</b>. It comes back ${when(card.in)}.${card.lapses ? ` Missed ${card.lapses === 1 ? "once" : card.lapses + " times"}.` : ""}</p></div>`
    : `<div class="memory">${meter(0)}<p>Not learned yet.</p></div>`;
  const own = e.question ? "" : `${video(e)}${examples(e)}${table(e)}${siblings(e)}`;
  return `<div class="wordcard">${emblem(e)}${face(e)}${own}${memory}</div>`;
}

export function wire(root, play) {
  root.addEventListener("click", tried(async event => {
    const say = event.target.closest("[data-say]");
    if (say) {
      event.stopPropagation();
      play([say.dataset.say], "slow" in say.dataset);
      return;
    }
    const watch = event.target.closest("[data-video]");
    if (watch) {
      watch.closest(".video").innerHTML = `<iframe src="https://www.youtube-nocookie.com/embed/${encodeURIComponent(watch.dataset.video)}?rel=0&autoplay=1"
        referrerpolicy="strict-origin-when-cross-origin" allow="autoplay; encrypted-media; picture-in-picture; fullscreen" allowfullscreen title="Video"></iframe>`;
      return;
    }
    const link = event.target.closest("[data-link]");
    if (link) await api("POST", "/api/open-link", { url: link.dataset.link });
  }));
}
