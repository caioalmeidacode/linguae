import { $, esc, icon, plural, percent, summary, current, moduleEntries, standing, cardOf, gloss, hints, when } from "./core.js";
import { picture, meter } from "./show.js";
import { testRow } from "./result.js";

export function nextLesson() {
  const modules = current().language.modules.map(m => ({ m, s: standing(moduleEntries(m).map(e => e.id)) })).filter(x => x.s.known < x.s.total);
  const started = modules.find(x => x.s.known > 0 && x.m.id !== "judo") || modules.find(x => x.m.id !== "judo") || modules[0];
  if (!started) return null;
  const index = started.m.lessons.findIndex(l => l.items.some(id => !cardOf(id)));
  return { module: started.m, index, lesson: started.m.lessons[index] };
}

function nextReview() {
  const days = Object.values(current().cards).map(c => c.in);
  if (!days.length) return "";
  const soon = Math.min(...days);
  return `${plural(days.filter(d => d === soon).length, "word")} ${when(soon)}`;
}

function lastTest(scope, mode) {
  return current().tests.find(t => t.scope === scope && t.mode === mode);
}

const dueChip = s => s.due ? `<span class="chip solid">${s.due} due</span>` : "";

function moduleCard(m) {
  const s = standing(moduleEntries(m).map(e => e.id));
  const test = lastTest(m.id, "test");
  return `<button class="module cut" data-module="${m.id}">
    ${picture(m.picture)}
    <span class="module-name"><b>${esc(m.title.en)}</b><small>${esc(m.about.en)}</small></span>
    ${dueChip(s)}
    <span class="module-foot">${meter(s.recall)}<span class="mono">${s.known} of ${s.total}</span>${test ? `<span class="mono result-of" title="Last test">${percent(test.right / test.total)}</span>` : ""}</span>
  </button>`;
}

function examCard() {
  const test = lastTest("", "exam");
  return `<button class="module exam cut" data-start="exam">
    ${icon("exam")}
    <span class="module-name"><b>Exam</b><small>Forty questions, corrected only at the end</small></span>
    <span class="module-foot">${test ? `<span>Last time</span><span class="mono result-of">${percent(test.right / test.total)}</span>` : "<span>Not taken yet</span>"}</span>
  </button>`;
}

function judoBand(m) {
  const s = standing(moduleEntries(m).map(e => e.id));
  const belts = current().language.belts;
  return `<button class="module judo cut" data-module="judo">
    ${picture(m.picture)}
    <span class="module-name"><b><span lang="ja">柔道</span> Judo</b><small>${esc(m.about.en)}</small></span>
    <span class="belts">${belts.map(b => `<i style="background:${b.colors.length > 1 ? `linear-gradient(90deg, ${b.colors[0]} 50%, ${b.colors[1]} 50%)` : b.colors[0]}"></i>`).join("")}</span>
    ${dueChip(s)}
    <span class="module-foot">${meter(s.recall)}<span class="mono">${s.known} of ${s.total}</span></span>
  </button>`;
}

function standfirst(s, language, entries) {
  const facts = Object.values(entries).filter(e => e.question).length;
  if (s.known) return `${s.known} of ${plural(s.words, "word")} learned. Asked about all of them today, you would get about ${percent(s.recall)} right.`;
  return `${plural(s.words - facts, "word")}${facts ? ` and ${facts} questions of judo theory` : ""} in ${language.modules.length} modules. Know some already? A test on a module skips what you get right.`;
}

export function home() {
  const s = summary(), { language, tests, entries } = current();
  const next = nextLesson();
  const judo = language.modules.find(m => m.id === "judo");
  const others = language.modules.filter(m => m !== judo);
  const learn = next && `<b>${s.known ? "Next lesson" : "First lesson"}</b><small>${esc(next.module.title.en)}: ${esc(next.lesson.title.en)}</small>`;
  $("#main").innerHTML = `<div class="home">
    <section class="hero">
      <div class="hero-name">
        <h1${s.code === "ja" ? ' lang="ja"' : ""}>${esc(s.native)}</h1>
        <p>${standfirst(s, language, entries)}</p>
        ${meter(s.recall)}
      </div>
      <div class="hero-do">
        ${s.due ? `<button class="play" data-start="review">${icon("repeat")}<span><b>Review</b><small>${plural(s.due, "word")} due</small></span></button>` : ""}
        ${next ? `<button class="${s.due ? "btn lg next" : "play"}" data-start="next">${s.due ? "" : icon("play")}<span>${learn}</span></button>` : ""}
        ${s.known > 3 ? `<button class="btn" data-start="practice">Practice the weakest words</button>` : ""}
      </div>
    </section>
    ${judo ? judoBand(judo) : ""}
    <section class="modules">${others.map(moduleCard).join("")}${examCard()}</section>
    ${tests.length ? `<section class="record"><h2>Tests and exams</h2>${tests.slice(0, 8).map(testRow).join("")}</section>` : ""}
  </div>`;
  const left = s.due ? `${plural(s.due, "word")} to review today` : s.known ? `Nothing to review. Next: ${nextReview()}` : gloss({ en: "Nothing learned yet" });
  hints(left, [["Q E", "Language"], ["R", "Review"], ["L", "Next lesson"], ["Enter", "Open"]]);
}
