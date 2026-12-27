// Checks what the playground's editor suggests. In each case, "|" is where the cursor is.
import assert from "node:assert/strict";
import { suggest, words } from "../../docs/guide/playground/suggest.js";

const algorithm = `algorithm "Test"
array a = [1, 2]
stack s = []
queue q = [1]
list l = [x: 1, y]
graph g = [A-B: 7, "C D"]
hash h[2] = [0: [k: 5]]
pointer p -> a[0]
`;
const system = `system
API: service "The API" {
  port: 80
}
DB: database
Order: message { status: "new" }
Lens: inspector
`;
const flowchart = "flowchart\nStart: terminal\nCheck: decision\n";
const all = "a s q l g h";
const step = (action) => `step "x" {\n  ${action}\n}\n`;

// Before the cursor's text, the text itself, and the labels wanted. "?" first means that someone asked.
const cases = [
  ["", "al|", "algorithm system flowchart"],
  ["", 'algorithm "al|"', ""],
  ["", "algorithm # al|", ""],
  [algorithm, "st|", words.algorithm.declare],
  [algorithm, "array st|", ""],
  [algorithm, "array b = [st|", ""],
  [algorithm, "pointer r -> z|", all],
  [algorithm, "layout z|", "g"],
  [algorithm, "layout g z|", "map at circle layers force"],
  [algorithm, "layout g layers f|", "from"],
  [algorithm, "layout g layers from z|", 'A B "C D"'],
  [algorithm, step("h|"), words.algorithm.act],
  [algorithm, step("highlight a[0]; h|"), words.algorithm.act],
  [algorithm, step("highlight z|"), all],
  [algorithm, step("highlight a[0], z|"), all],
  [algorithm, step("highlight a|"), ""], // finished, so Enter starts a new line
  [algorithm, step("?highlight a|"), all],
  [algorithm, step("highlight g{z|"), 'A B "C D"'],
  [algorithm, step("highlight g{A-z|"), 'A B "C D"'],
  [algorithm, step("highlight l{z|"), "x y"],
  [algorithm, step("highlight h{z|"), "k"],
  [algorithm, step("new l{w}\n  highlight l{z|"), "x y w"],
  [algorithm, step("new l{z|"), ""],
  [algorithm, step("mark a[0] z|"), "teal red blue purple black"],
  [algorithm, step("push z|"), "s q"],
  [algorithm, step("push s z|"), ""], // any value
  [algorithm, step("?push s |"), all],
  [algorithm, step("insert z|"), "q"],
  [algorithm, step("tidy z|"), "l"],
  [algorithm, step("move z|"), "p"],
  [algorithm, step("move p -> z|"), all],
  [algorithm + step("swap a[0], a[1]"), "z|", "step"],
  [algorithm, 'step "x" { } z|', ""],
  [system, "z|", "layout mark step API DB"],
  [system, "Web: z|", words.system.shapes],
  [system, "API -> z|", "API DB"],
  [system, "layout z|", "map at circle layers force"],
  [system, step("z|"), words.system.act],
  [system, step("send z|"), "API DB"],
  [system, step("send API -> z|"), "API DB"],
  [system, step("send API -> DB z|"), "Order"],
  [system, step("inspect z|"), "API DB Order"],
  [system, step("inspect Order z|"), "via"],
  [system, step("inspect Order via z|"), "Lens"],
  [system, step("close z|"), "Lens"],
  [system, step("mark API z|"), "teal red blue purple black"],
  [flowchart, "Box: z|", words.flowchart.shapes],
  [flowchart, step("z|"), words.flowchart.act],
  [flowchart, step("visit z|"), "Start Check"],
  [flowchart, step("highlight Start -> z|"), "Start Check"],
  ["", "oops\nz|", ""],
];
for (const [before, at, want] of cases) {
  const asked = at.includes("?");
  const text = before + at.replace("?", "");
  const pos = text.indexOf("|");
  const found = suggest(text.replace("|", ""), pos, asked);
  assert.equal((found?.options ?? []).map(({ label }) => label).sort().join(), (want.match(/"[^"]*"|\w+/g) ?? []).sort().join(), at);
}

// A new step comes whole, unless the rest of it is already there.
const snippet = (text) => suggest(text.replace("|", ""), text.indexOf("|")).options.find(({ label }) => label === "step").snippet;
assert.match(snippet(algorithm + "st|\n"), /^step "/);
assert.equal(snippet(algorithm + 'st| "x" {\n}'), undefined);
console.log(`playground: suggests the right words in ${cases.length} places`);
