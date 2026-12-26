import { S, $, $$, esc, icon, api, tried, entry, gloss, hints, loadLanguage, refreshState, current, summary as standingOf, plural } from "./core.js";
import { wordHTML, ruby, picture, swatch, digits, meaning, emblem } from "./show.js";
import { face, video, sentenceHTML } from "./card.js";
import { result } from "./result.js";
import { nextLesson } from "./home.js";
import { play, stop } from "./audio.js";
import { ask } from "./dialog.js";

const run = { active: false };
const TARGET = ["meaning", "picture", "reading", "kanji", "sense", "form", "gender", "group", "kyo", "series", "digits", "sum"];
const QUIET = ["test", "exam", "belt"];
const NAMES = { lesson: "Lesson", review: "Review", practice: "Practice", test: "Test", exam: "Exam", belt: "Belt exam", drill: "Drill" };

export const inSession = () => run.active;
export const inResult = () => Boolean(run.finished);

function frame() {
  const quiet = QUIET.includes(run.request.mode);
  $("#app").className = "in-session";
  $("#bar").innerHTML = `<button class="back" data-leave>${icon("close")}${NAMES[run.request.mode]}</button>
    <div class="meter progress"><i style="--v:${run.total ? run.done / run.total : 0}"></i></div>
    <span class="mono count">${quiet ? `${Math.min(run.done + 1, run.total)} of ${run.total}` : plural(run.total - run.done, "step") + " left"}</span>`;
}

function promptWord(p, x) {
  const target = TARGET.includes(x.type);
  const kana = x.type !== "reading" && S.settings.kana;
  const text = p.ruby?.length ? `<span lang="ja">${ruby(p.ruby, kana)}</span>` : target && S.code === "ja" ? `<span lang="ja">${esc(p.text)}</span>` : esc(p.text);
  const long = (p.text || "").length > 34 ? " long" : "";
  const sub = [
    target && p.romaji && S.settings.romaji && x.type !== "reading" ? `<span class="romaji">${esc(p.romaji)}</span>` : "",
    p.gloss ? `<span class="muted">${esc(p.gloss)}</span>` : "",
  ].join("");
  return `<div class="prompt-text${target ? " target" : ""}${long}">${text}</div>${sub ? `<div class="prompt-sub">${sub}</div>` : ""}`;
}

function gapSentence(p) {
  const glue = S.code === "ja" ? "" : " ";
  return `<div class="prompt-text target gapline"${S.code === "ja" ? ' lang="ja"' : ""}>${p.tokens.map((t, i) =>
    i === p.gap ? `<i class="gap"></i>${esc(t.text)}` : t.ruby ? ruby(t.ruby) : esc(t.text)).join(glue)}</div><p class="muted">${esc(p.text)}</p>`;
}

function promptHTML(x) {
  const p = x.prompt;
  const sound = p.audio && `<div class="sound"><button class="btn icon lg" data-hear title="Listen (Space)" aria-label="Listen">${icon("sound")}</button><button class="btn lg ghost" data-hear="slow">Slowly</button></div>`;
  if (p.hidden) return `<div class="prompt hidden-word"><button class="ear" data-hear title="Listen (Space)" aria-label="Listen">${icon("sound")}</button><button class="btn ghost" data-hear="slow">Slowly</button></div>`;
  if (p.gap !== undefined) return `<div class="prompt">${gapSentence(p)}</div>`;
  if (x.type === "sense") return `<div class="prompt"><div class="prompt-text target long">${sentenceHTML({ lang: S.code, tokens: p.tokens, text: p.text })}</div>
    ${p.romaji && S.settings.romaji ? `<div class="prompt-sub"><span class="romaji">${esc(p.romaji)}</span></div>` : ""}${sound || ""}</div>`;
  const plainSign = p.sign && /^\d+$/.test(p.sign);
  const mark = p.sign ? `<div class="emblem sign">${esc(digits(p.sign))}</div>` : p.colors ? `<div class="emblem">${swatch(p.colors)}</div>` : p.picture ? `<div class="emblem">${picture(p.picture)}</div>` : "";
  return `<div class="prompt">${mark}${p.text && !plainSign ? promptWord(p, x) : ""}${sound || ""}</div>`;
}

function optionHTML(o, i) {
  const face = o.picture ? picture(o.picture)
    : o.sign ? `<b class="digits">${esc(digits(o.sign))}</b>`
    : `${o.colors ? swatch(o.colors) : ""}<b>${o.ruby ? `<span lang="ja">${ruby(o.ruby)}</span>` : S.code === "ja" && /[\u3040-\u9fff]/.test(o.text) ? `<span lang="ja">${esc(o.text)}</span>` : esc(o.text)}</b>${o.romaji && S.settings.romaji ? `<small class="romaji">${esc(o.romaji)}</small>` : o.kana && S.settings.kana && o.kana !== o.text && !o.ruby ? `<small lang="ja">${esc(o.kana)}</small>` : ""}`;
  return `<button class="option cut${o.picture ? " pictured" : ""}" data-choice="${i}"><kbd>${i + 1}</kbd>${face}</button>`;
}

function chooseHTML(x) {
  const pictured = x.options.some(o => o.picture);
  const long = x.options.some(o => (o.text || "").length > 42);
  return `<div class="options${pictured ? " pictures" : long ? " long" : ""}">${x.options.map(optionHTML).join("")}</div>`;
}

function typeHTML(x) {
  const numeric = x.mode === "digits";
  return `<form class="typing"><input class="input big" id="typed" autocomplete="off" autocapitalize="off" spellcheck="false" ${numeric ? 'inputmode="numeric" placeholder="Digits"' : 'placeholder="Type here"'}>
    <button class="btn lg primary">Check</button></form>
    <div class="keys">${(x.keys || []).map(k => `<button class="btn sm" data-key="${k}">${k}</button>`).join("")}</div>`;
}

function tileHTML(o, i) {
  return `<button class="tile" data-tile="${i}">${o.ruby ? `<span lang="ja">${ruby(o.ruby)}</span>` : esc(o.text)}</button>`;
}

function tilesHTML(x) {
  return `<div class="line" id="line"></div><div class="bank" id="bank">${x.options.map(tileHTML).join("")}</div>
    <div class="row center"><button class="btn lg primary" data-check disabled>Check</button></div>`;
}

function pairsHTML(x) {
  const right = x.pairs.map((p, i) => ({ p, i })).sort((a, b) => (a.p.match.text + a.p.match.sign > b.p.match.text + b.p.match.sign ? 1 : -1));
  const face = o => o.sign ? `<b class="digits">${esc(digits(o.sign))}</b>` : `${o.colors ? swatch(o.colors) : ""}<b>${o.ruby ? `<span lang="ja">${ruby(o.ruby)}</span>` : esc(o.text)}</b>`;
  return `<div class="pairs"><div>${x.pairs.map((p, i) => `<button class="option cut" data-left="${i}"><kbd>${i + 1}</kbd>${face(p.word)}</button>`).join("")}</div>
    <div>${right.map(({ p, i }, n) => `<button class="option cut" data-right="${i}"><kbd>${(n + 1 + x.pairs.length) % 10}</kbd>${face(p.match)}</button>`).join("")}</div></div>`;
}

function cardHTML(x) {
  const e = entry(x.entry);
  const s = !e.question && current().language.modules.flatMap(m => m.sentences || []).find(s => s.uses.includes(e.id));
  const mark = emblem(e);
  return `<div class="wordcard teach${mark ? " marked" : ""}">${mark}<div>${face(e)}${video(e)}
    ${s ? `<div class="example"><div><p>${sentenceHTML(s)}</p>${s.romaji && S.settings.romaji ? `<p class="romaji">${esc(s.romaji)}</p>` : ""}<p class="muted">${esc(gloss(s.meaning, s.lang))}</p></div></div>` : ""}</div></div>`;
}

function footer(html = "", kind = "") {
  $("#hints").className = "verdict " + kind;
  $("#hints").innerHTML = html;
}

function idleFooter(x) {
  if (x.mode === "card") return footer(`<span class="muted">New ${entry(x.entry).question ? "fact" : "word"}</span><button class="play" data-go><span><b>Got it</b></span></button>`);
  const skip = x.mode === "pairs" ? "" : `<button class="btn" data-skip>I don't know</button>`;
  const keys = x.mode === "choose" ? `1 ${x.options.length === 2 ? "or" : "to"} ${x.options.length} to answer` : x.mode === "pairs" ? "Pick one on each side" : x.mode === "tiles" ? "Click the words, Backspace takes one back" : "Enter to check";
  footer(`<span class="muted">${x.again ? "Once more. " : ""}${keys}${x.prompt.audio ? `, ${x.mode === "type" || x.mode === "digits" ? "Ctrl+Space" : "Space"} to hear it again` : ""}</span>${skip}`);
}

function show(x) {
  Object.assign(run, { exercise: x, phase: "ask", order: [], left: null, matched: 0, missed: new Set() });
  frame();
  const parts = { choose: chooseHTML, type: typeHTML, digits: typeHTML, tiles: tilesHTML, pairs: pairsHTML };
  $("#main").innerHTML = x.mode === "card"
    ? `<div class="stage">${cardHTML(x)}</div>`
    : `<div class="stage"><p class="ask-line">${esc(x.ask)}</p>${x.mode === "pairs" ? "" : promptHTML(x)}${parts[x.mode](x)}</div>`;
  $("#main").scrollTop = 0;
  idleFooter(x);
  $("#typed")?.focus();
  if (!$("#typed")) $("#main").focus();
  if (x.prompt.audio && (x.prompt.hidden || S.settings.autoplay)) play(x.prompt.audio);
}

const SLIPS = {
  accent: a => `Right, but mind the accents: <b>${esc(a.text)}</b>`,
  article: a => `Right. Learn it with its article: <b>${esc(a.text)}</b>`,
  long: a => `Right, but mind the long vowels: <b>${esc(a.romaji)}</b>`,
  typo: a => `Almost. It is written <b>${esc(a.romaji && S.code === "ja" ? a.romaji : a.text)}</b>`,
  order: a => `Right. The usual order: <b>${esc(a.text)}</b>`,
};

function chosenHint(x, given) {
  const o = x.options?.[given.choice];
  const e = o?.entry && entry(o.entry);
  if (!e || e.question) return "";
  return `<span class="muted">You chose ${wordHTML(e)}: ${esc(e.sign ? digits(e.sign) : meaning(e))}.</span>`;
}

function verdict(x, given, r) {
  const a = r.answer || {};
  const e = x.entry && entry(x.entry);
  const word = a.text ? `<b class="solution"${S.code === "ja" && /[\u3040-\u9fff]/.test(a.text) ? ' lang="ja"' : ""}>${esc(a.text)}</b>` : "";
  const extra = [
    a.romaji && a.romaji !== a.text ? `<span class="romaji">${esc(a.romaji)}</span>` : "",
    a.gloss && a.gloss !== a.text ? `<span>${esc(a.gloss)}</span>` : "",
    a.why ? `<span>${esc(a.why)}</span>` : "",
  ].filter(Boolean).join("");
  const note = !r.right && e?.note ? `<p class="note">${esc(gloss(e.note, e.lang))}</p>` : "";
  const title = r.right ? (r.slip && SLIPS[r.slip] ? SLIPS[r.slip](a) : "Right.") : given.skip ? "It is:" : "Not quite. It is:";
  footer(`<div class="told"><h3>${title}</h3><p>${r.slip ? "" : word}${extra}</p>${r.right ? "" : chosenHint(x, given)}${note}</div>
    ${a.audio ? `<button class="btn icon lg" data-answer-audio title="Listen (Space)" aria-label="Listen">${icon("sound")}</button>` : ""}
    <button class="play" data-go><span><b>Continue</b></span></button>`, r.right ? "right" : "wrong");
}

function mark(x, given, r) {
  if (x.mode === "choose") {
    $$(".option").forEach((el, i) => {
      el.disabled = true;
      if (i === r.choice) el.classList.add("good");
      else if (i === given.choice) el.classList.add("bad");
      else el.classList.add("faded");
    });
  }
  const typed = $("#typed");
  if (typed) { typed.disabled = true; typed.classList.add(r.right ? "good" : "bad"); }
  $$(".tile, [data-check], .typing .btn, .keys .btn").forEach(el => { el.disabled = true; });
}

const answer = tried(async given => {
  if (run.phase !== "ask") return;
  run.phase = "wait";
  const x = run.exercise;
  let r;
  try {
    r = await api("POST", "/api/session/answer", { n: x.n, ...given });
  } catch (e) {
    run.phase = "ask";
    throw e;
  }
  Object.assign(run, { done: r.done, total: r.total, next: r.next, summary: r.summary });
  if (r.quiet || x.mode === "card" || x.mode === "pairs") return forward();
  run.phase = "told";
  run.told = r.answer?.audio;
  frame();
  mark(x, given, r);
  verdict(x, given, r);
  if (r.answer?.audio && S.settings.autoplay) play(r.answer.audio);
});

const forward = tried(async () => {
  stop();
  if (run.summary) return finish();
  show(run.next);
});

function followUp() {
  const mode = run.request.mode;
  if (mode === "lesson") {
    const next = nextLesson();
    if (next) return { label: "Next lesson", detail: `${next.module.title.en}, ${next.lesson.title.en}`, request: { mode: "lesson", module: next.module.id, lesson: next.index } };
  }
  const due = standingOf()?.due;
  if (mode === "review" && due) return { label: "Go on", detail: `${plural(due, "word")} still due`, request: { mode: "review" } };
  return null;
}

async function finish() {
  const { request, summary, before } = run;
  await Promise.all([refreshState(), loadLanguage(S.code)]);
  run.active = false;
  run.finished = true;
  run.follow = followUp();
  $("#app").className = "in-result";
  $("#hints").className = "";
  $("#bar").innerHTML = `<button class="back" data-close>${icon("close")}${NAMES[request.mode]}</button><span></span>`;
  result(summary, request, before, run.follow);
  $("#main").scrollTop = 0;
  $("#main").focus();
}

export const start = tried(async request => {
  request = { lang: S.code, ...request };
  const state = await api("POST", "/api/session", request);
  const scope = request.belt || request.module || "";
  open(state, current().tests.find(t => t.mode === request.mode && t.scope === scope));
});

export function open(state, before) {
  Object.assign(run, { active: true, finished: false, request: state.request, done: state.done, total: state.total, summary: null, before });
  show(state.exercise);
}

let leaveTo = () => {};
export const onLeave = fn => { leaveTo = fn; };

const leave = tried(async () => {
  const proof = QUIET.includes(run.request.mode);
  const sure = run.done === 0 || await ask(proof ? "Leave the test?" : "Leave now?", proof ? "It will not count, and nothing you answered is kept." : "The words you finished are saved. The others wait for the next time.", "Leave", "Stay");
  if (!sure) { $("#typed")?.focus(); return; }
  stop();
  await api("DELETE", "/api/session");
  await Promise.all([refreshState(), loadLanguage(S.code)]);
  close();
});

function close() {
  const request = run.request;
  Object.assign(run, { active: false, finished: false });
  $("#app").className = "";
  $("#hints").className = "";
  leaveTo(request);
}

function insert(letter) {
  const el = $("#typed");
  const { selectionStart: a, selectionEnd: b, value } = el;
  el.value = value.slice(0, a) + letter + value.slice(b);
  el.focus();
  el.setSelectionRange(a + letter.length, a + letter.length);
}

function drawLine() {
  const x = run.exercise;
  $("#line").innerHTML = run.order.map(i => tileHTML(x.options[i], i)).join("");
  $$("#bank .tile").forEach((el, i) => el.classList.toggle("used", run.order.includes(i)));
  $("[data-check]").disabled = run.order.length === 0;
}

function toggleTile(i) {
  const at = run.order.indexOf(i);
  if (at >= 0) run.order.splice(at, 1);
  else run.order.push(i);
  drawLine();
}

function pick(side, i) {
  const x = run.exercise;
  const el = $(`[data-${side}="${i}"]`);
  if (!el || el.disabled) return;
  if (side === "left") play(x.pairs[i].audio);
  if (!run.left || run.left.side === side) {
    $$(".pairs .on").forEach(o => o.classList.remove("on"));
    el.classList.add("on");
    run.left = { side, i, el };
    return;
  }
  const other = run.left;
  run.left = null;
  other.el.classList.remove("on");
  if (other.i === i) {
    for (const o of [el, other.el]) { o.disabled = true; o.classList.add("done"); }
    if (++run.matched === x.pairs.length) setTimeout(() => answer({ missed: [...run.missed] }), 350);
    return;
  }
  run.missed.add(x.pairs[side === "left" ? i : other.i].entry);
  for (const o of [el, other.el]) {
    o.classList.add("wrong");
    setTimeout(() => o.classList.remove("wrong"), 420);
  }
}

export function wireSession(root) {
  root.addEventListener("submit", event => {
    event.preventDefault();
    const text = $("#typed").value.trim();
    if (text) answer({ text });
  });
  root.addEventListener("click", event => {
    const el = event.target.closest("button");
    if (!el || !(run.active || run.finished)) return;
    const d = el.dataset;
    if ("leave" in d) leave();
    else if ("close" in d) close();
    else if ("next" in d) start(run.follow.request);
    else if ("again" in d) start(run.request);
    else if ("go" in d) advance();
    else if ("skip" in d) answer({ skip: true });
    else if ("hear" in d) play(run.exercise.prompt.audio, d.hear === "slow");
    else if ("answerAudio" in d) play(run.told);
    else if (d.choice) answer({ choice: Number(d.choice) });
    else if (d.key) insert(d.key);
    else if (d.tile) toggleTile(Number(d.tile));
    else if ("check" in d) answer({ order: run.order });
    else if (d.left) pick("left", Number(d.left));
    else if (d.right) pick("right", Number(d.right));
  });
}

function advance() {
  if (run.phase === "told") forward();
  else if (run.exercise.mode === "card") answer({});
}

export function sessionKey(event) {
  const { key, ctrlKey } = event;
  if (run.finished) {
    if (key === "Enter") run.follow ? start(run.follow.request) : close();
    else if (key === "Escape") close();
    else return false;
    return true;
  }
  if (!run.active) return false;
  if (key === "Escape") { leave(); return true; }
  const x = run.exercise, typing = document.activeElement?.id === "typed";
  if (key === " " && (!typing || ctrlKey)) {
    if (run.phase === "told") play(run.told);
    else if (x.mode === "card" || x.prompt.audio) play(x.prompt.audio, event.shiftKey);
    return true;
  }
  if (key === "Enter") {
    if (run.phase === "told" || x.mode === "card") { advance(); return true; }
    if (x.mode === "tiles" && run.order.length) { answer({ order: run.order }); return true; }
    return !typing;
  }
  if (typing || run.phase !== "ask") return false;
  if (key === "Backspace" && x.mode === "tiles") { run.order.pop(); drawLine(); return true; }
  if (/^\d$/.test(key)) {
    const i = (Number(key) + 9) % 10;
    if (x.mode === "choose" && i < x.options.length) answer({ choice: i });
    else if (x.mode === "tiles") {
      const free = x.options.map((_, n) => n).filter(n => !run.order.includes(n));
      if (free[i] !== undefined) toggleTile(free[i]);
    } else if (x.mode === "pairs") {
      const n = x.pairs.length;
      if (i < n) pick("left", i);
      else {
        const el = $$("[data-right]")[i - n];
        if (el) pick("right", Number(el.dataset.right));
      }
    }
    return true;
  }
  return false;
}
