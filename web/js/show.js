import { S, esc, icon, gloss, voiceOf } from "./core.js";

const SMALL = "ゃゅょぁぃぅぇぉャュョァィゥェォ";

export const picture = name => `<svg class="picture" aria-hidden="true"><use href="img/pictures.svg#${name}"/></svg>`;

export const swatch = colors => `<i class="swatch" aria-hidden="true">${colors.map(c => `<b style="background:${c}"></b>`).join("")}</i>`;

export const meter = v => `<div class="meter"><i style="--v:${v}"></i></div>`;

export function ruby(parts, shown = S.settings.kana) {
  return parts.map(p => p.k && shown
    ? `<ruby>${esc(p.b)}<rt>${esc(p.k)}</rt></ruby>`
    : esc(p.b)).join("");
}

export function wordHTML(word, options = {}) {
  if (word.ruby?.length) return `<span lang="ja">${ruby(word.ruby, options.kana ?? S.settings.kana)}</span>`;
  return `<span>${esc(word.text ?? word.word)}</span>`;
}

function moras(kana) {
  const out = [];
  for (const c of kana) {
    if (SMALL.includes(c) && out.length) out[out.length - 1] += c;
    else out.push(c);
  }
  return out;
}

function pitch(e) {
  const list = moras(e.kana);
  const high = i => e.pitch === 0 ? i > 0 : e.pitch === 1 ? i === 0 : i > 0 && i < e.pitch;
  return `<span class="pitch" lang="ja" title="Pitch accent: the line marks the high part">${list.map((m, i) =>
    `<i class="${high(i) ? "high" : ""}${e.pitch === i + 1 ? " drop" : ""}">${esc(m)}</i>`).join("")}</span>`;
}

export function reading(e, options = {}) {
  const parts = [];
  if (e.lang === "ja") {
    if (e.pitch !== undefined && options.pitch) parts.push(pitch(e));
    else if (options.kana && e.kana !== e.word) parts.push(`<span lang="ja">${esc(e.kana)}</span>`);
    if (S.settings.romaji || options.romaji) parts.push(`<span class="romaji">${esc(e.romaji)}</span>`);
  } else {
    const ipa = e.lang === "la" && S.settings.latin === "church" ? e.church : e.ipa;
    if (ipa) parts.push(`<span class="ipa">/${esc(ipa)}/</span>`);
  }
  return parts.join("");
}

const GENDERS = { "m.": "masculine", "f.": "feminine", "n.": "neuter", "pl.": "plural", "indecl.": "does not change" };
const KINDS = { noun: "noun", verb: "verb", adj: "adjective", adv: "adverb", pron: "pronoun", phrase: "expression", num: "number", technique: "technique" };

export function grammar(e) {
  const kind = KINDS[e.kind] || "";
  const details = (e.grammar || "").split(" ").filter(Boolean).map(x => GENDERS[x] || x);
  const text = details.length > 1 && details[0] === "masculine" && details[1] === "feminine" ? "masculine or feminine" : details.join(", ");
  return [kind, text].filter(Boolean).join(", ");
}

export function speaker(id, label = "Listen") {
  const path = voiceOf(id);
  return path ? `<button class="btn icon sm say" data-say="${esc(path)}" title="${label}" aria-label="${label}">${icon("sound")}</button>` : "";
}

export function meaning(e) {
  return gloss(e.question ? e.question.ask : e.meaning, e.lang);
}

export const digits = sign => /^\d+$/.test(sign) ? Number(sign).toLocaleString(S.settings.meanings === "en" ? "en-US" : "pt-BR") : sign;

export function emblem(e) {
  if (e.sign) return `<div class="emblem sign">${esc(digits(e.sign))}</div>`;
  if (e.colors) return `<div class="emblem">${swatch(e.colors)}</div>`;
  if (e.picture) return `<div class="emblem">${picture(e.picture)}</div>`;
  return "";
}
