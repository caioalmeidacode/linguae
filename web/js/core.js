const query = new URLSearchParams(location.search);
const TOKEN = query.get("t") || sessionStorage.getItem("linguae_t") || "";
sessionStorage.setItem("linguae_t", TOKEN);
if (query.has("t")) history.replaceState(null, "", "/");

export async function api(method, path, body) {
  const options = { method, headers: { "X-Linguae": TOKEN } };
  if (body !== undefined) {
    options.body = JSON.stringify(body);
    options.headers["Content-Type"] = "application/json";
  }
  const response = await fetch(path, options);
  let data = null;
  try { data = await response.json(); } catch { }
  if (!response.ok) throw new Error((data && data.error) || `Error ${response.status}`);
  return data;
}

export function stayAlive() {
  new EventSource("/api/events?t=" + encodeURIComponent(TOKEN));
}

export const $ = (selector, el = document) => el.querySelector(selector);
export const $$ = (selector, el = document) => [...el.querySelectorAll(selector)];
export const esc = s => String(s ?? "").replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
export const plural = (n, one, many = one + "s") => `${n.toLocaleString("en-US")} ${n === 1 ? one : many}`;
export const percent = v => Math.round(v * 100) + "%";

const ICONS = {
  back: '<path d="m15 18-6-6 6-6"/>',
  close: '<path d="M18 6 6 18M6 6l12 12"/>',
  check: '<path d="m4 12 5 5L20 6"/>',
  sound: '<path d="M4 9v6h4l5 4V5L8 9Z"/><path d="M16.5 8.5a5 5 0 0 1 0 7M19.5 5.5a9 9 0 0 1 0 13"/>',
  play: '<path d="M7 4v16l13-8Z" fill="currentColor"/>',
  repeat: '<path d="M4 12a8 8 0 0 1 14-5l2 2M20 4v5h-5M20 12a8 8 0 0 1-14 5l-2-2M4 20v-5h5"/>',
  gear: '<path d="M4 7h10M18 7h2M4 17h2M10 17h10"/><path d="M14 4v6h4V4ZM6 14v6h4v-6Z"/>',
  exam: '<path d="M5 3h14v18H5ZM9 8h6M9 12h6M9 16h3"/>',
  search: '<circle cx="11" cy="11" r="6"/><path d="m20 20-4.5-4.5"/>',
  link: '<path d="M14 4h6v6M20 4l-9 9M18 14v6H4V6h6"/>',
  folder: '<path d="M3 6h6l2 3h10v10H3Z"/>',
};
export const icon = name => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square">${ICONS[name]}</svg>`;

export const S = { settings: {}, languages: [], voices: 0, dataDir: "", code: "la", data: {} };

export const summary = (code = S.code) => S.languages.find(l => l.code === code);
export const current = () => S.data[S.code];
export const entry = id => S.data[id.split(".")[0]]?.entries[id];
export const cardOf = id => S.data[id.split(".")[0]]?.cards[id];
export const voiceOf = id => S.data[id.split(".")[0]]?.voices[id];
export const moduleOf = id => current().language.modules.find(m => m.id === id);
const inPortuguese = lang => lang === "en" || S.settings.meanings !== "en";
export const gloss = (text, lang = S.code) => !text ? "" : (inPortuguese(lang) && text.pt) || text.en || text.pt || "";

export async function refreshState() {
  const state = await api("GET", "/api/state");
  Object.assign(S, { settings: state.settings, languages: state.languages, voices: state.voices, dataDir: state.dataDir });
  return state;
}

export async function loadLanguage(code) {
  const data = await api("GET", "/api/language/" + code);
  for (const m of data.language.modules) {
    m.sentences ||= [];
    m.guides ||= [];
  }
  S.data[code] = data;
  return data;
}

export async function saveSettings(change) {
  S.settings = await api("PUT", "/api/settings", { ...S.settings, ...change });
}

export function toast(message, kind = "") {
  const el = document.createElement("div");
  el.className = "toast " + kind;
  el.textContent = message;
  $("#toasts").append(el);
  setTimeout(() => el.classList.add("out"), 3800);
  setTimeout(() => el.remove(), 4100);
}

export const tried = fn => async (...args) => {
  try { return await fn(...args); } catch (e) { toast(e.message, "error"); }
};

export function moduleEntries(module) {
  const seen = new Set();
  return module.lessons.flatMap(l => l.items).filter(id => !seen.has(id) && seen.add(id)).map(entry);
}

export function standing(ids) {
  let known = 0, due = 0, recall = 0;
  for (const id of ids) {
    const card = cardOf(id);
    if (!card) continue;
    known++;
    recall += card.recall;
    if (card.in <= 0) due++;
  }
  return { total: ids.length, known, due, recall: ids.length ? recall / ids.length : 0 };
}

export function when(days) {
  if (days <= 0) return "today";
  if (days === 1) return "tomorrow";
  if (days < 60) return `in ${days} days`;
  if (days < 730) return `in ${Math.round(days / 30.4)} months`;
  return `in ${Math.round(days / 365)} years`;
}

export function hints(left, keys) {
  $("#hints").innerHTML = `<span>${esc(left)}</span>` + keys.map(([k, label]) =>
    `<div>${k.split(" ").map(x => `<kbd>${esc(x)}</kbd>`).join("")}${esc(label)}</div>`).join("");
}
