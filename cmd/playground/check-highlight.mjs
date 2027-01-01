// Checks how the playground's editor colors each mode, using CodeMirror's own parser.
import assert from "node:assert/strict";
import { globSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { StreamLanguage } from "@codemirror/language";
import { classHighlighter, highlightTree } from "@lezer/highlight";
import { highlighter } from "../../docs/guide/playground/highlight.js";

const { parser } = StreamLanguage.define(highlighter);

// colored lists each colored piece of a text with its kind, such as "API:name".
const short = { variableName: "name", typeName: "type", propertyName: "property", operator: "", punctuation: "" };
function colored(text) {
  const found = [];
  highlightTree(parser.parse(text), classHighlighter, (from, to, classes) => {
    const names = classes.split(" ").map((c) => c.replace("tok-", ""));
    const kind = names.includes("definition") ? "new" : (short[names[0]] ?? names[0]);
    if (kind) found.push({ from, to, text: text.slice(from, to), kind });
  });
  return found;
}

const system = "system\n";
const flowchart = "flowchart\n";
const algorithm = "algorithm\n";
const step = (action) => `step "x" {\n${action}\n}\n`;

// The text before, the text itself, and its colors in order.
const cases = [
  [system, "API: service", "API:new service:type"],
  [system, 'DB "Postgres": database {\n  rows: 41\n  "a b": "c"\n}\nLens: inspector', 'DB:new "Postgres":string database:type rows:property 41:number "a b":property "c":string Lens:new inspector:type'],
  [system, 'Order: message { status: "new"; service: 1 }', 'Order:new message:type status:property "new":string service:property 1:number'],
  [system, 'M: message {\n  a: 1\n  headers { mark: 2; "b c": "d" }\n  body {\n    e: 3\n  }\n}\nA: service', 'M:new message:type a:property 1:number headers:property mark:property 2:number "b c":property "d":string body:property e:property 3:number A:new service:type'],
  [system, step("mark M.headers.a red"), 'step:keyword "x":string mark:keyword M:name headers:property a:property red:atom'],
  [system, "step \"Q\": queue { mark: 1 }\nstep -> API: \"yes\"", 'step:new "Q":string queue:type mark:property 1:number step:name API:name "yes":string'],
  [system, "User <-> API\nA-B", "User:name API:name A:name B:name"],
  [system, 'G "All": group {\n  API, step,\n  mark }\nA: service', 'G:new "All":string group:type API:name step:name mark:name A:new service:type'],
  [system, "layout layers from User", "layout:keyword layers:keyword from:keyword User:name"],
  [system, "layout map { User API\n . DB }\nmark DB red", "layout:keyword map:keyword User:name API:name DB:name mark:keyword DB:name red:atom"],
  [system, step("send from API to DB Order; inspect Order via Lens"), 'step:keyword "x":string send:keyword from:keyword API:name to:keyword DB:name Order:name inspect:keyword Order:name via:keyword Lens:name'],
  [system, step('set Order.status = "ok"\nmark red, Order.blue purple'), 'step:keyword "x":string set:keyword Order:name status:property "ok":string mark:keyword red:name Order:name blue:property purple:atom'],
  [flowchart, 'Check "Ok?": decision\nCheck -> Done: "no"', 'Check:new "Ok?":string decision:type Check:name Done:name "no":string'],
  [flowchart, 'scenario "One"\nstep "x" { visit A }\nscenario: process', 'scenario:keyword "One":string step:keyword "x":string visit:keyword A:name scenario:new process:type'],
  [flowchart, "A: service", "A:new"], // a system's shape
  [flowchart, step("visit Done: \"no\"; mark from Check to Done"), 'step:keyword "x":string visit:keyword Done:name "no":string mark:keyword from:keyword Check:name to:keyword Done:name'],
  [algorithm, 'a: array = [5, -2,\n  _, "x"] # c\ni: pointer at a[0]\nj: pointer at s[top]', 'a:new array:type 5:number -2:number _:atom "x":string # c:comment i:new pointer:type at:keyword a:name 0:number j:new pointer:type at:keyword s:name top:atom'],
  [algorithm, 'g: graph = {A-B: 7, B->C}\ntop: list = {top: 1}\nstep: hash[2] = [0: {a: "b", 6}]', 'g:new graph:type A:name B:name 7:number B:name C:name top:new list:type top:name 1:number step:new hash:type 2:number 0:number a:name "b":string 6:number'],
  [algorithm, 'step "Steps": list = {a "first": 3}\np "here": pointer at step{a}', 'step:new "Steps":string list:type a:name "first":string 3:number p:new "here":string pointer:type at:keyword step:name a:name'],
  [algorithm, "layout g layers from A", "layout:keyword g:name layers:keyword from:keyword A:name"],
  [algorithm, step("highlight a[1..3], s[top]; set l{x}.next = l{y}"), 'step:keyword "x":string highlight:keyword a:name 1:number 3:number s:name top:atom set:keyword l:name x:name next:property l:name y:name'],
  [algorithm, step("push s \"x\"; push s a[0]; point i at _; mark a[0] red"), 'step:keyword "x":string push:keyword s:name "x":string push:keyword s:name a:name 0:number point:keyword i:name at:keyword _:atom mark:keyword a:name 0:number red:atom'],
  [algorithm, step("layout g map {\n A .\n top B\n}\ntidy l"), 'step:keyword "x":string layout:keyword g:name map:keyword A:name top:name B:name tidy:keyword l:name'],
  [algorithm, step("highlight g{from A to B}, h{to}; new g{A-->>C}"), 'step:keyword "x":string highlight:keyword g:name from:keyword A:name to:keyword B:name h:name to:name new:keyword g:name A:name C:name'],
  [system, step('send "hi" from A to to; send from from from to B; send from to to A M'), 'step:keyword "x":string send:keyword "hi":string from:keyword A:name to:keyword to:name send:keyword from:name from:keyword from:name to:keyword B:name send:keyword from:keyword to:name to:keyword A:name M:name'],
  [system, step("send from from A to B; highlight from A to B, to"), 'step:keyword "x":string send:keyword from:name from:keyword A:name to:keyword B:name highlight:keyword from:keyword A:name to:keyword B:name to:name'],
  [system, step("mark from red; mark from red to blue red; highlight from, from from to to"), 'step:keyword "x":string mark:keyword from:name red:atom mark:keyword from:keyword red:name to:keyword blue:name red:atom highlight:keyword from:name from:keyword from:name to:keyword to:name'],
  [algorithm, step("mark g{from}, g{from to to from} red; new g{from=>to}"), 'step:keyword "x":string mark:keyword g:name from:name g:name from:keyword to:name to:keyword from:name red:atom new:keyword g:name from:name to:name'],
  [system, "step => mark\nstep == mark\nstep <=> mark", "step:name mark:name step:name mark:name step:name mark:name"],
  [algorithm, step("highlight a[0], # c\n\n  g{from A to B}\nmark a[0],\n a[1] red\nswap a[0],\na[1]"), 'step:keyword "x":string highlight:keyword a:name 0:number # c:comment g:name from:keyword A:name to:keyword B:name mark:keyword a:name 0:number a:name 1:number red:atom swap:keyword a:name 0:number a:name 1:number'],
  [system, "mark A,\n from A to B,\n mark red", "mark:keyword A:name from:keyword A:name to:keyword B:name mark:name red:atom"],
  [algorithm, step("mark a[0],\npush s \"x\""), 'step:keyword "x":string mark:keyword a:name 0:number push:keyword s:name "x":string'], // a comma too many
  [algorithm, step("mark a red; unmark; unmark a\nunmark"), 'step:keyword "x":string mark:keyword a:name red:atom unmark:keyword unmark:keyword a:name unmark:keyword'],
  // Half written: a new step is still colored.
  [algorithm, 'a: array = [1,\nstep "y" { swap', 'a:new array:type 1:number step:keyword "y":string swap:keyword'],
  [system, 'A: service {\nstep "y" { send', 'A:new service:type step:keyword "y":string send:keyword'],
  [algorithm, "a: array = [x]\nl: list = {b: y}", "a:new array:type l:new list:type b:name"], // text needs quotes
  ["", "oops service", ""],
  // Each document has its own mode, even after one that is unfinished.
  [system, 'step "y" {\n  send\n---\n# next\nflowchart "F"\nA: decision\nstep "z" { visit A }', 'step:keyword "y":string send:keyword # next:comment flowchart:keyword "F":string A:new decision:type step:keyword "z":string visit:keyword A:name'],
];
for (const [before, text, want] of cases) {
  const got = colored(before + text).filter(({ from }) => from >= before.length);
  assert.equal(got.map(({ text, kind }) => `${text}:${kind}`).join(" "), want, text);
}

// Every word of every example has a color, whatever its mode.
const root = join(import.meta.dirname, "../..");
const files = globSync(["examples/*/*.kgf", "docs/guide/*/*.kgf"], { cwd: root });
assert(files.length, "no files found");
for (const file of files) {
  const text = readFileSync(join(root, file), "utf8");
  const pieces = colored(text);
  for (const { 0: word, index } of text.matchAll(/[\p{L}\p{N}_]+/gu)) {
    assert(pieces.some(({ from, to }) => from <= index && index + word.length <= to), `${file}: no color for ${word} at ${index}`);
  }
}
console.log(`playground: colors ${cases.length} cases and every word of ${files.length} files`);
