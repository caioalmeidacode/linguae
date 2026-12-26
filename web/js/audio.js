import { S } from "./core.js";

let playing = null;
let turn = 0;

export function stop() {
  turn++;
  playing?.pause();
  playing = null;
}

export async function play(paths, slow = false) {
  stop();
  const mine = turn;
  for (const path of paths || []) {
    if (!path || mine !== turn) return;
    const audio = new Audio("/" + path);
    audio.preservesPitch = true;
    audio.playbackRate = (S.settings.speed || 1) * (slow ? 0.65 : 1);
    playing = audio;
    try {
      await audio.play();
    } catch {
      return;
    }
    await new Promise(done => { audio.onended = audio.onpause = audio.onerror = done; });
  }
}
