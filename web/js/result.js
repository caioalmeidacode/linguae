import { S, $, esc, icon, plural, percent, current, entry, gloss, when, hints, moduleOf } from "./core.js";
import { wordHTML, reading, meaning, digits } from "./show.js";

const SKILLS = { read: "Reading", listen: "Listening", write: "Writing", grammar: "Grammar", theory: "Theory" };

function scopeName(test) {
  if (test.mode === "exam") return "Exam of everything";
  if (test.mode === "belt") {
    const belt = current().language.belts?.find(b => b.id === test.scope);
    return belt ? `${belt.name.en} belt` : "Belt exam";
  }
  return moduleOf(test.scope)?.title.en || test.scope;
}

function skillBars(skills) {
  return `<div class="skills">${Object.keys(SKILLS).filter(k => skills[k]?.[1]).map(k =>
    `<div><span>${SKILLS[k]}</span><div class="meter"><i style="--v:${skills[k][0] / skills[k][1]}"></i></div><span class="mono">${skills[k][0]} of ${skills[k][1]}</span></div>`).join("")}</div>`;
}

export function testRow(test) {
  const date = new Date(test.at).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" });
  return `<div class="test"><b>${esc(scopeName(test))}</b><span class="muted">${date}</span><span class="hatch"></span>
    <span class="mono">${test.right} of ${test.total}</span><span class="score">${percent(test.right / test.total)}</span></div>`;
}

function clock(seconds) {
  const m = Math.floor(seconds / 60), s = seconds % 60;
  return m ? `${m} min ${s} s` : `${s} s`;
}

const MEANINGS = ["meaning", "picture", "sense"];

function asked(x) {
  const p = x.prompt, e = x.entry && entry(x.entry);
  if (p.hidden) return `<span class="muted">heard</span>`;
  if (p.gap !== undefined) return esc(p.text);
  if (p.sign) return `<span class="digits">${esc(digits(p.sign))}</span>`;
  if (p.ruby?.length && e) return wordHTML(e);
  return esc(p.text);
}

function solution(x, a) {
  const meant = MEANINGS.includes(x.type) && a.gloss;
  const other = meant ? a.romaji && S.settings.romaji ? a.romaji : "" : [S.settings.romaji && a.romaji !== a.text ? a.romaji : "", a.gloss !== x.prompt.text ? a.gloss : ""].filter(Boolean).join(", ");
  return `<b>${esc(meant ? a.gloss : a.text)}</b>${other ? `<small>${esc(other)}</small>` : ""}${a.why ? `<small>${esc(a.why)}</small>` : ""}`;
}

function mistakes(list) {
  if (!list?.length) return "";
  return `<section class="mistakes"><h2>What to look at again</h2>${list.map(m => `<div class="mistake">
    <div><small>${esc(m.exercise.ask)}</small><b>${asked(m.exercise)}</b></div>
    <div><small>You answered</small>${m.given ? `<s>${esc(m.given)}</s>` : `<span class="muted">nothing</span>`}</div>
    <div><small>It is</small>${solution(m.exercise, m.answer)}</div></div>`).join("")}</section>`;
}

function words(list) {
  if (!list?.length) return "";
  return `<section class="learned"><h2>${plural(list.length, "word")}, and when they come back</h2>${list.map(w => {
    const e = entry(w.entry);
    if (!e) return "";
    return `<div><b>${e.question ? esc(gloss(e.question.ask, e.lang)) : wordHTML(e)}</b><span class="reading">${e.question ? "" : reading(e)}</span>
      <span class="muted">${esc(e.question ? gloss(e.question.right, e.lang) : meaning(e))}</span><span class="mono${w.clean ? "" : " missed"}">${when(w.days)}</span></div>`;
  }).join("")}</section>`;
}

function verdict(mode, ratio, list) {
  if (mode === "drill") return "";
  if (mode === "lesson") return `${plural(list.length, "word")} learned. The first review is ${when(Math.min(...list.map(w => w.days)))}.`;
  if (mode === "review" || mode === "practice") return `${plural(list.length, "word")} reviewed.`;
  if (ratio >= 0.9) return "You know this.";
  if (ratio >= 0.7) return "Good, with a few holes to fill.";
  return "Not there yet. What you missed goes back to review.";
}

const TITLES = { lesson: "Lesson done", review: "Review done", practice: "Practice done", drill: "Drill done" };

export function result(summary, request, before, next) {
  const ratio = summary.total ? summary.right / summary.total : 1;
  const proof = ["test", "exam", "belt"].includes(request.mode);
  const title = proof ? scopeName({ mode: request.mode, scope: request.belt || request.module }) : TITLES[request.mode];
  const last = proof && before ? `Last time, ${percent(before.right / before.total)}.` : "";
  $("#main").innerHTML = `<div class="result">
    <section class="result-head">
      <div><h1>${esc(title)}</h1><p class="muted">${esc([verdict(request.mode, ratio, summary.words || []), last].filter(Boolean).join(" "))}</p></div>
      <div class="big">${percent(ratio)}</div>
      <p class="mono">${summary.right} of ${summary.total}${proof ? "" : " at the first try"}, in ${clock(summary.seconds)}</p>
      ${skillBars(summary.skills)}
      <div class="row">
        ${next ? `<button class="play" data-next>${icon("play")}<span><b>${esc(next.label)}</b><small>${esc(next.detail)}</small></span></button>` : ""}
        <button class="${next ? "btn lg" : "play"}" data-close>${next ? "" : icon("check")}<span>${next ? "Finish" : "<b>Finish</b>"}</span></button>
        ${request.mode === "drill" || proof ? `<button class="btn lg" data-again>Once more</button>` : ""}
      </div>
    </section>
    ${mistakes(summary.mistakes)}
    ${words(summary.words)}
  </div>`;
  hints("", next ? [["Enter", next.label], ["Esc", "Finish"]] : [["Enter", "Finish"]]);
}
