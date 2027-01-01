// Checks what the playground's editor suggests. In each case, "|" is where the cursor is.
import assert from "node:assert/strict";
import { suggest, words } from "../../docs/guide/playground/suggest.js";

const algorithm = `algorithm "Test"
a: array = [1, 2]
s: stack = []
q: queue = [1]
l "The list": list = {x "ex": 1, y: "z"}
g: graph = {A-B: 7, C "Sea"}
h: hash[2] = [0: {k: 5, 6}]
p: pointer at a[0]
`;
const system = `system
API "The API": service {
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
  [algorithm, "b: array st|", ""],
  [algorithm, "b: array = [st|", ""],
  [algorithm, "b: z|", words.algorithm.shapes],
  [algorithm, "r: pointer z|", "at"],
  [algorithm, "r: pointer at z|", all],
  [algorithm, "r: pointer at a z|", ""],
  [algorithm, "r: pointer at l{z|", "x y"],
  [algorithm, "layout: z|", words.algorithm.shapes],
  [algorithm, 'step: list = {w: 1}\nr: pointer at step{z|', "w"],
  [algorithm, "layout z|", "g"],
  [algorithm, "layout g z|", "map at circle layers force"],
  [algorithm, "layout g layers f|", "from"],
  [algorithm, "layout g layers from z|", 'A B C'],
  [algorithm, step("h|"), words.algorithm.act],
  [algorithm, step("highlight a[0]; h|"), words.algorithm.act],
  [algorithm, step("highlight z|"), all],
  [algorithm, step("highlight a[0], z|"), all],
  [algorithm, step("highlight a[0],\n    z|"), all],
  [algorithm, step("mark a[0],\n    a[1] z|"), "teal red blue purple black"],
  [algorithm, step("swap a[0],\n    a[1]\n  h|"), words.algorithm.act],
  [algorithm, step("highlight a[0],\n  tidy z|"), "l"], // a comma too many
  [algorithm, step("highlight a|"), ""], // finished, so Enter starts a new line
  [algorithm, step("?highlight a|"), all],
  [algorithm, step("highlight g{z|"), 'A B C from'],
  [algorithm, step("highlight g{A z|"), ""],
  [algorithm, step("highlight g{from z|"), 'A B C'],
  [algorithm, step("highlight g{from A z|"), "to"],
  [algorithm, step("highlight g{from A to B z|"), ""],
  [algorithm, step("new g{A=>z|"), 'A B C'],
  [algorithm, step("highlight g{from A to z|"), 'A B C'],
  [algorithm, step("new g{A-->z|"), 'A B C'],
  [algorithm, step("highlight l{z|"), "x y"],
  [algorithm, step("highlight h{z|"), "k 6"],
  [algorithm, step("new l{w} = 3\n  highlight l{z|"), "x y w"],
  [algorithm, step("new l{w \"W\"} = 3\n  highlight l{z|"), "x y w"],
  [algorithm, 'b "B": z|', words.algorithm.shapes],
  [algorithm, step("new l{z|"), ""],
  [algorithm, step("mark a[0] z|"), "teal red blue purple black"],
  [algorithm, step("mark a z|"), "teal red blue purple black"],
  [algorithm, step("mark a[0], g z|"), "teal red blue purple black"],
  [algorithm, step("unmark a z|"), ""],
  [algorithm, step("push z|"), "s q"],
  [algorithm, step("push s z|"), ""], // any value
  [algorithm, step("?push s |"), all],
  [algorithm, step("insert z|"), "q"],
  [algorithm, step("tidy z|"), "l"],
  [algorithm, step("point z|"), "p"],
  [algorithm, step("point p at z|"), all],
  [algorithm, step("point p z|"), "at"],
  [algorithm + step("swap a[0], a[1]"), "z|", "step"],
  [algorithm + 'scenario "One"\n', "z|", "scenario step"],
  [algorithm + 'scenario "One"\n' + step("swap a[0], a[1]"), "z|", "scenario step"],
  [system, 'scenario "One": service\nz|', "layout mark scenario step API DB scenario"],
  [algorithm, 'step "x" { } z|', ""],
  [system, "z|", "layout mark scenario step API DB"],
  [system, "Web: z|", words.system.shapes],
  [system, 'Web "The web": z|', words.system.shapes],
  [system, "API -> z|", "API DB"],
  [system, "G: group { z|", "API DB"],
  [system, 'G "The group": group { API,\n  z|', "API DB"],
  [system, "G: group { API z|", ""],
  [system, "G: group { API }\nz|", "layout mark scenario step API DB"],
  [system, "layout z|", "map at circle layers force"],
  [system, step("z|"), words.system.act],
  [system, step("send z|"), "Order from"],
  [system, step('send "hi" z|'), "from"],
  [system, step("send Order from z|"), "API DB"],
  [system, step("send Order from API z|"), "to"],
  [system, step("send Order from API to z|"), "API DB"],
  [system, step("send Order from API to DB z|"), ""],
  [system, step("send from z|"), "API DB"],
  [system, step("send from API to z|"), "API DB"],
  [system, step("send from API to DB z|"), "Order"],
  [system, step("highlight API z|"), ""],
  [system, step("highlight from z|"), "API DB"],
  [system, step("mark API, from API z|"), "to"],
  [system, "API => z|", "API DB"],
  [system, "API <=> z|", "API DB"],
  [algorithm, step("new g{A==z|"), 'A B C'],
  [system, step("highlight from API to z|"), "API DB"],
  [system, step("highlight from API to DB z|"), ""],
  [system, step("mark from API to DB z|"), "teal red blue purple black"],
  [system, "API ..>> z|", "API DB"],
  [system, step("inspect z|"), "API DB Order"],
  [system, step("inspect Order z|"), "via"],
  [system, step("inspect Order via z|"), "Lens"],
  [system, step("close z|"), "Lens"],
  [system, step("mark API z|"), "teal red blue purple black"],
  [flowchart, "Box: z|", words.flowchart.shapes],
  [flowchart, step("z|"), words.flowchart.act],
  [flowchart, step("visit z|"), "Start Check"],
  [flowchart, step("highlight from Start to z|"), "Start Check"],
  ["", "oops\nz|", ""],
  // Each document starts afresh, whatever is unfinished in the others.
  [`${system}---\n`, "al|", "algorithm system flowchart"],
  [`${system}step "x" {\n---\n${flowchart}`, "z|", "layout mark scenario step Start Check"],
  [`${system + step("send Order from API to DB")}---\n# next\n${flowchart}`, step("visit z|"), "Start Check"],
  [flowchart, `${step("visit z|")}---\n${system}`, "Start Check"],
  [system, "---|", ""],
  [system, "?---|\nsystem", ""],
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
const twoDocuments = `${system}---\nsys`;
assert.equal(suggest(twoDocuments, twoDocuments.length).from, twoDocuments.length - 3);
console.log(`playground: suggests the right words in ${cases.length} places`);
