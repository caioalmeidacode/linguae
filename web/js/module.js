import { S, $, $$, esc, icon, percent, current, moduleOf, moduleEntries, standing, entry, cardOf, voiceOf, gloss, hints, api, tried } from "./core.js";
import { wordHTML, reading, meaning, meter, digits, swatch } from "./show.js";
import { wordCard, sentenceHTML } from "./card.js";
import { play } from "./audio.js";

const place = { id: "", tab: "words", word: "", find: "", section: "", belt: "", drill: { what: "read", max: 100 } };
export const openModule = () => place.id;

const plain = s => String(s || "").normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();

function tabs(m) {
  const list = [["words", "Words"]];
  if (m.id === "judo") list.push(["belts", "Belt exams"]);
  if (m.id === "numbers") list.push(["drill", "Drill"]);
  if (m.sentences?.length) list.push(["sentences", "Sentences"]);
  if (m.guides?.length) list.push(["notes", "Notes"]);
  return list;
}

function sections(m) {
  return [...new Set(m.lessons.map(l => l.section?.en).filter(Boolean))];
}

function wordRow(id) {
  const e = entry(id), card = cardOf(id);
  const first = e.question ? `<b class="q">${esc(gloss(e.question.ask, e.lang))}</b>` : `<b>${wordHTML(e)}</b><span class="reading">${reading(e)}</span>`;
  const mark = e.sign ? digits(e.sign) : meaning(e);
  return `<button class="wordrow${id === place.word ? " on" : ""}" data-word="${esc(id)}">
    ${first}<span class="gloss">${e.colors ? swatch(e.colors) : ""}${esc(e.question ? gloss(e.question.right, e.lang) : mark)}</span>
    <span class="strength" title="${card ? `Recall ${percent(card.recall)}` : "Not learned yet"}">${card ? meter(card.recall) : ""}${card && card.in <= 0 ? "<i></i>" : ""}</span></button>`;
}

function matches(id) {
  if (!place.find) return true;
  const e = entry(id), wanted = plain(place.find);
  return [e.word, e.kana, e.romaji, e.meaning?.pt, e.meaning?.en, e.question?.ask.pt, e.question?.ask.en].some(x => plain(x).includes(wanted));
}

function wordList(m) {
  const only = place.section;
  return m.lessons.map((l, i) => {
    if (only && l.section?.en !== only) return "";
    const items = l.items.filter(matches);
    if (!items.length) return "";
    const s = standing(l.items);
    return `<section class="lesson"><header><h3>${esc(l.title.en)}</h3>${l.about ? `<span class="muted">${esc(l.about.en)}</span>` : ""}<span class="hatch"></span>
      <span class="mono">${s.known} of ${s.total}</span>
      <button class="btn sm${s.known < s.total ? " primary" : ""}" data-lesson="${i}">${s.known === 0 ? "Learn" : s.known < s.total ? "Go on" : "Repeat"}</button></header>
      ${items.map(wordRow).join("")}</section>`;
  }).join("") || `<p class="nothing">No word matches “${esc(place.find)}”.</p>`;
}

function sentenceList(m) {
  return m.sentences.map(s => `<div class="sentence">${voiceOf(s.id) ? `<button class="btn icon say" data-say="${esc(voiceOf(s.id))}" title="Listen" aria-label="Listen">${icon("sound")}</button>` : ""}
    <div><p class="line">${sentenceHTML(s)}</p>${s.romaji && S.settings.romaji ? `<p class="romaji">${esc(s.romaji)}</p>` : ""}<p class="muted">${esc(gloss(s.meaning, s.lang))}</p>
    ${s.note ? `<p class="note">${esc(gloss(s.note, s.lang))}</p>` : ""}</div></div>`).join("");
}

function notes(m) {
  return `<div class="notes">${m.guides.map(g => `<article><h3>${esc(gloss(g.title))}</h3><p>${esc(gloss(g.body))}</p></article>`).join("")}</div>`;
}

const beltName = b => `${b.name.en} belt`;

function beltList() {
  const { language, tests } = current();
  return `<div class="beltlist">${language.belts.map(b => {
    const test = tests.find(t => t.mode === "belt" && t.scope === b.id);
    return `<button class="wordrow belt${b.id === place.belt ? " on" : ""}" data-belt="${b.id}">${swatch(b.colors)}<b>${esc(beltName(b))}</b>
      <span class="muted">${b.grade}th kyu</span><span class="score">${test ? percent(test.right / test.total) : ""}</span></button>`;
  }).join("").replaceAll("3th", "3rd").replaceAll("2th", "2nd").replaceAll("1th kyu", "1st kyu").replaceAll("11st", "11th")}</div>`;
}

function beltCard() {
  const b = current().language.belts.find(x => x.id === place.belt);
  const judo = moduleEntries(moduleOf("judo"));
  const throws = judo.filter(e => e.kyo === b.kyo), holds = judo.filter(e => e.group === "osaekomi");
  const line = e => `<button class="wordrow" data-word="${esc(e.id)}"><b>${wordHTML(e)}</b><span class="reading">${reading(e)}</span><span class="gloss">${esc(meaning(e))}</span></button>`;
  const program = list => `<ul>${list.map(p => `<li>${esc(gloss(p, "ja"))}</li>`).join("")}</ul>`;
  return `<div class="wordcard beltcard">
    <div class="emblem">${swatch(b.colors)}</div>
    <h2>${esc(beltName(b))}</h2>
    <button class="play" data-start-belt="${b.id}">${icon("exam")}<span><b>Take the exam</b><small>20 questions</small></span></button>
    <h4>What the CBJ asks for</h4>${program(b.program)}
    ${b.extra ? `<h4>In your academy's handout</h4>${program(b.extra)}` : ""}
    <h4>${["", "1st", "2nd", "3rd", "4th"][b.kyo]} kyo${b.throws < 8 ? `: choose ${b.throws}` : ""}</h4>${throws.map(line).join("")}
    <h4>Holds: ${b.holds} of your choice</h4>${holds.map(line).join("")}
  </div>`;
}

const DRILLS = () => [
  ["read", "Read", "See the words, write the digits"],
  ["write", "Write", "See the digits, write the words"],
  ["listen", "Listen", "Hear the number, write the digits"],
  ["sums", "Sums", "Solve a sum written in words"],
  ...(S.code === "la" ? [["signs", "Roman numerals", "Turn XIV into 14"]] : []),
  ...(S.code === "ja" ? [["signs", "Kanji", "Turn 十四 into 14"]] : []),
];

function drillPanel() {
  const { what, max } = place.drill;
  const kinds = DRILLS().filter(([k]) => k !== "listen" || S.voices);
  return `<div class="drill">
    <h3>What to train</h3>
    <div class="choices">${kinds.map(([k, name, about]) => `<button class="choice cut${k === what ? " on" : ""}" data-drill="${k}"><b>${name}</b><small>${about}</small></button>`).join("")}</div>
    <h3>Up to</h3>
    <div class="seg">${[20, 100, 1000, 10000].map(n => `<button data-max="${n}" class="${n === max ? "on" : ""}">${n.toLocaleString("en-US")}</button>`).join("")}</div>
    <button class="play" data-start-drill>${icon("play")}<span><b>Start</b><small>12 questions</small></span></button>
  </div>`;
}

const NAMES = { la: "Latin", en: "English", ja: "Japanese", fr: "French" };

function converter() {
  return `<div class="wordcard converter"><h2>Any number</h2><p class="muted">Type a number up to 999,999 to see how it is said.</p>
    <input class="input big" id="number" inputmode="numeric" maxlength="9" placeholder="1987" autocomplete="off"><div id="spoken"></div></div>`;
}

const convert = tried(async () => {
  const digits = $("#number").value.replace(/\D/g, "");
  if (!digits) { $("#spoken").innerHTML = ""; return; }
  const list = await api("GET", "/api/number/" + Number(digits));
  if (!$("#spoken")) return;
  $("#spoken").innerHTML = list.map(n => `<div class="spoken">${n.voice ? `<button class="btn icon sm say" data-say="${esc(n.voice)}" title="Listen" aria-label="Listen">${icon("sound")}</button>` : ""}<span class="muted">${NAMES[n.lang]}</span><p${n.lang === "ja" ? ' lang="ja"' : ""}>${esc(n.text)}</p>
    ${n.kana ? `<small lang="ja">${esc(n.kana)}</small>` : ""}${n.romaji ? `<small class="romaji">${esc(n.romaji)}</small>` : ""}${n.roman ? `<small class="mono">${n.roman}</small>` : ""}</div>`).join("");
});

function body(m) {
  if (place.tab === "sentences") return sentenceList(m);
  if (place.tab === "notes") return notes(m);
  if (place.tab === "belts") return beltList();
  if (place.tab === "drill") return drillPanel();
  return wordList(m);
}

function side(m) {
  if (place.tab === "belts") return beltCard();
  if (place.tab === "drill") return converter();
  return place.word ? wordCard(place.word) : "";
}

export function showModule(id, options = {}) {
  const m = moduleOf(id);
  if (place.id !== id || place.lang !== S.code) Object.assign(place, { id, lang: S.code, tab: "words", word: "", find: "", section: sections(m)[0] || "", belt: "" });
  Object.assign(place, options);
  if (!place.word) place.word = m.lessons[0].items[0];
  if (place.tab === "belts" && !place.belt) place.belt = current().language.belts.at(-2).id;
  const s = standing(moduleEntries(m).map(e => e.id));
  const list = sections(m);
  $("#main").innerHTML = `<div class="modulepage">
    <header class="pagebar"><button class="back" data-home>${icon("back")}${esc(current().language.name)}</button>
      <h1>${esc(m.title.en)}</h1><span class="muted">${s.known} of ${s.total} learned</span><span class="hatch"></span>
      ${s.known > 3 ? `<button class="btn" data-start-module="practice">Practice</button>` : ""}
      ${s.due ? `<button class="btn" data-start-module="review">Review ${s.due}</button>` : ""}
      ${m.id === "judo" ? "" : `<button class="btn" data-start-module="test">${icon("exam")}Test</button>`}
      ${s.known < s.total ? `<button class="btn primary" data-start-module="lesson">${icon("play")}Learn</button>` : ""}
    </header>
    <div class="columns">
      <div class="list">
        <div class="tools"><div class="seg">${tabs(m).map(([k, name]) => `<button data-tab="${k}" class="${k === place.tab ? "on" : ""}">${name}</button>`).join("")}</div>
          ${place.tab === "words" ? `<label class="find">${icon("search")}<input class="input" id="find" placeholder="Find a word" value="${esc(place.find)}" autocomplete="off" spellcheck="false"></label>` : ""}</div>
        ${place.tab === "words" && list.length ? `<div class="sections">${list.map(x => `<button data-section="${esc(x)}" class="${x === place.section ? "on" : ""}">${esc(x)}</button>`).join("")}</div>` : ""}
        <div id="list">${body(m)}</div>
      </div>
      <aside class="detail" id="detail">${side(m)}</aside>
    </div></div>`;
  const listed = place.tab === "words" || place.tab === "belts";
  hints(m.about.en, [...(listed ? [["↑ ↓", "Choose"]] : []), ...(place.tab === "words" ? [["Space", "Listen"]] : []), ["L", "Learn"],
    ...(m.id === "judo" ? [] : [["T", "Test"]]), ["Esc", "Back"]]);
  $(".wordrow.on")?.scrollIntoView({ block: "nearest" });
}

function choose(id, speak = true) {
  if (!entry(id)) return;
  place.word = id;
  if (place.tab !== "words") return;
  $$(".wordrow", $("#list")).forEach(row => row.classList.toggle("on", row.dataset.word === id));
  $(".wordrow.on")?.scrollIntoView({ block: "nearest" });
  $("#detail").innerHTML = wordCard(id);
  $("#detail").scrollTop = 0;
  if (speak && S.settings.autoplay) play([voiceOf(id)]);
}

export function step(by) {
  const rows = $$(".wordrow", $("#list")), at = rows.findIndex(r => r.classList.contains("on"));
  const row = rows[Math.min(rows.length - 1, Math.max(0, at + by))];
  if (!row) return;
  if (row.dataset.belt) showModule(place.id, { belt: row.dataset.belt });
  else choose(row.dataset.word);
}

export const speak = () => play([voiceOf(place.word)]);

export function firstLesson() {
  const m = moduleOf(place.id);
  const index = m.lessons.findIndex(l => l.items.some(id => !cardOf(id)));
  return index < 0 ? 0 : index;
}

export function wireModule(root, start) {
  root.addEventListener("click", event => {
    const el = event.target.closest("button");
    if (!el || !$(".modulepage")) return;
    const d = el.dataset, id = place.id;
    if (d.word) {
      if (place.tab === "words") choose(d.word);
      else showModule(id, { tab: "words", word: d.word, find: "", section: moduleOf(id).lessons.find(l => l.items.includes(d.word))?.section?.en || "" });
    } else if (d.tab) showModule(id, { tab: d.tab });
    else if (d.section) showModule(id, { section: d.section, find: "" });
    else if (d.belt) showModule(id, { belt: d.belt });
    else if (d.drill) showModule(id, { drill: { ...place.drill, what: d.drill } });
    else if (d.max) showModule(id, { drill: { ...place.drill, max: Number(d.max) } });
    else if ("startDrill" in d) start({ mode: "drill", module: id, drill: place.drill });
    else if (d.startBelt) start({ mode: "belt", belt: d.startBelt, module: "judo" });
    else if (d.lesson) start({ mode: "lesson", module: id, lesson: Number(d.lesson) });
    else if (d.startModule === "lesson") start({ mode: "lesson", module: id, lesson: firstLesson() });
    else if (d.startModule) start({ mode: d.startModule, module: id });
  });
  root.addEventListener("input", event => {
    if (event.target.id === "find") {
      place.find = event.target.value;
      const m = moduleOf(place.id);
      if (place.find && place.section) {
        const kept = place.section;
        place.section = "";
        $("#list").innerHTML = wordList(m);
        place.section = kept;
      } else $("#list").innerHTML = wordList(m);
    } else if (event.target.id === "number") convert();
  });
}
