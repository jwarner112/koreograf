// Compares every animated value the browser shows with the value written in the
// file, at each step and halfway through each movement. Returns the differences.
const root = document.documentElement;
const settle = root.dataset.settle.split(" ").map(Number);
const start = root.dataset.start.split(" ").map(Number);
const numbers = (s) => (s.match(/-?\d*\.?\d+(?:e-?\d+)?/g) ?? []).map(Number);
const list = (a, name) => a.getAttribute(name).split(";").map((s) => s.trim());

// The height at x of a CSS-style cubic curve from (0,0) to (1,1).
function ease([x1, y1, x2, y2], x) {
  const at = (a, b, u) => 3 * a * u * (1 - u) ** 2 + 3 * b * u * u * (1 - u) + u ** 3;
  let lo = 0, hi = 1;
  for (let i = 0; i < 40; i++) {
    const mid = (lo + hi) / 2;
    if (at(x1, x2, mid) < x) lo = mid; else hi = mid;
  }
  return at(y1, y2, lo);
}

function expected(a, time) {
  const values = list(a, "values"), times = list(a, "keyTimes").map(Number);
  const x = time / parseFloat(a.getAttribute("dur"));
  let i = 0;
  while (i < times.length - 2 && x >= times[i + 1]) i++;
  const curve = numbers(list(a, "keySplines")[i]);
  const f = ease(curve, (x - times[i]) / (times[i + 1] - times[i]));
  const from = numbers(values[i]), to = numbers(values[i + 1]);
  return from.map((v, n) => v + (to[n] - v) * f);
}

const box = (path) => { const b = path.getBBox(); return [b.x, b.y, b.width, b.height]; };

// Returns [shown, wanted] as lists of numbers.
function compare(a, time) {
  const el = a.parentElement, want = expected(a, time), name = a.getAttribute("attributeName");
  switch (name) {
    case "opacity": return [[Number(getComputedStyle(el).opacity)], want];
    case "stroke-dashoffset": return [[parseFloat(getComputedStyle(el).strokeDashoffset)], want];
    case "width": return [[el.width.animVal.value], want];
    case "transform": {
      const m = el.transform.animVal.getItem(0).matrix;
      return [[m.e, m.f], [want[0], want[1] ?? 0]];
    }
    case "d": {
      // Scripts cannot read an animated path back everywhere, so compare its bounds
      // with those of a still path drawn from the wanted numbers.
      const still = document.createElementNS(root.namespaceURI, "path");
      let n = 0;
      still.setAttribute("d", list(a, "values")[0].replace(/-?\d*\.?\d+(?:e-?\d+)?/g, () => want[n++]));
      root.append(still);
      const wanted = box(still);
      still.remove();
      return [box(el), wanted];
    }
  }
  throw new Error(`browsercheck does not know how to check an animated "${name}"`);
}

const problems = [];
let checked = 0;
root.pauseAnimations();
for (const time of settle.flatMap((s, k) => (k ? [(start[k] + s) / 2, s] : [s]))) {
  root.setCurrentTime(time);
  for (const a of root.querySelectorAll("animate, animateTransform")) {
    const [shown, wanted] = compare(a, time);
    checked++;
    if (shown.length === wanted.length && shown.every((v, i) => Math.abs(v - wanted[i]) <= 0.05)) continue;
    const el = a.parentElement, round = (l) => l.map((v) => +v.toFixed(2)).join(" ");
    problems.push(`at ${time.toFixed(2)}s, ${a.getAttribute("attributeName")} of <${el.tagName} class="${el.getAttribute("class") ?? ""}"> is ${round(shown)}, want ${round(wanted)}`);
  }
}
return { checked, problems };
