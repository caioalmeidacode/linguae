const TAU = Math.PI * 2;
const still = matchMedia("(prefers-reduced-motion: reduce)");

const LETTER = [[[-18, 20], [0, -20], [18, 20]], [[-11, 7], [11, 7]]];
const KANJI = [[[0, -23], [0, -15]], [[-20, -12], [20, -12]], [[11, -10], [1, 7], [-20, 21]], [[-11, -10], [-1, 7], [20, 21]]];

function box(c, x, y, half, strokes) {
  const cut = half * 0.36;
  const shape = grow => {
    const h = half + grow;
    c.beginPath();
    c.moveTo(x - h + cut, y - h); c.lineTo(x + h, y - h); c.lineTo(x + h, y + h - cut);
    c.lineTo(x + h - cut, y + h); c.lineTo(x - h, y + h); c.lineTo(x - h, y - h + cut);
    c.closePath();
  };
  c.fillStyle = "#000"; shape(9); c.fill();
  c.fillStyle = "#fff"; shape(0); c.fill();
  c.strokeStyle = "#000"; c.lineWidth = 9; c.lineCap = c.lineJoin = "round";
  for (const line of strokes) {
    c.beginPath();
    line.forEach(([px, py], i) => c[i ? "lineTo" : "moveTo"](x + px, y + py));
    c.stroke();
  }
}

function draw(c, size, t) {
  c.setTransform(size / 256, 0, 0, size / 256, 0, 0);
  c.clearRect(0, 0, 256, 256);
  const spin = t * 0.45;
  for (const half of [0, Math.PI]) {
    const start = -Math.PI * 0.42 + half - t * 0.6;
    for (let i = 0; i < 26; i++) {
      c.strokeStyle = `rgba(255,255,255,${0.1 + 0.9 * (i / 25)})`;
      c.lineWidth = 12;
      c.beginPath();
      c.arc(128, 128, 104, start - (i / 26) * 2, start - ((i + 1.3) / 26) * 2, true);
      c.stroke();
    }
    const a = start - 2.05, x = 128 + 104 * Math.cos(a), y = 128 + 104 * Math.sin(a);
    c.save();
    c.translate(x, y); c.rotate(a - Math.PI / 2);
    c.fillStyle = "#fff";
    c.beginPath(); c.moveTo(-3, -19); c.lineTo(-3, 19); c.lineTo(26, 0); c.closePath(); c.fill();
    c.restore();
  }
  c.fillStyle = "#fff";
  c.beginPath(); c.arc(128, 128, 74, 0, TAU); c.fill();
  c.strokeStyle = "rgba(0,0,0,.42)"; c.lineWidth = 7;
  c.beginPath(); c.moveTo(54, 128); c.lineTo(202, 128); c.stroke();
  for (let i = 0; i < 3; i++) {
    const w = 74 * Math.sin(spin + i * Math.PI / 3);
    c.beginPath(); c.ellipse(128, 128, Math.abs(w), 74, 0, w > 0 ? -Math.PI / 2 : Math.PI / 2, w > 0 ? Math.PI / 2 : Math.PI * 1.5); c.stroke();
  }
  box(c, 196, 62, 42, LETTER);
  box(c, 60, 194, 42, KANJI);
}

const all = new Set();
let looping = false;

function loop(now) {
  let alive = false;
  for (const logo of all) {
    if (!logo.canvas.isConnected) { all.delete(logo); continue; }
    alive = true;
    logo.t += Math.min(50, now - (logo.last || now)) / 1000 * logo.speed;
    logo.last = now;
    logo.speed += ((logo.fast ? 3 : 0.55) - logo.speed) * 0.05;
    draw(logo.c, logo.canvas.width, logo.t);
  }
  looping = alive && !still.matches;
  if (looping) requestAnimationFrame(loop);
}

export function attach(canvas) {
  const size = Math.round((canvas.clientWidth || 38) * (window.devicePixelRatio || 1));
  canvas.width = canvas.height = size;
  const logo = { canvas, c: canvas.getContext("2d"), t: 1.2, speed: 0.55, fast: false, last: 0 };
  canvas.parentElement.onmouseenter = () => { logo.fast = true; };
  canvas.parentElement.onmouseleave = () => { logo.fast = false; };
  draw(logo.c, size, logo.t);
  all.add(logo);
  if (!looping && !still.matches) { looping = true; requestAnimationFrame(loop); }
}
