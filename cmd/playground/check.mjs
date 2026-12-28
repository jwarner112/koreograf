// Checks that the built playground draws every example and guide as the command line did, so that an old
// or broken playground fails the build. Run it after examples/build.sh and build.sh, as the main build.sh does.
import { globSync, readFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dirname, "../..");
const out = join(root, "docs/guide/playground");
await import(join(out, "wasm_exec.js")); // defines Go
const go = new Go();
const { instance } = await WebAssembly.instantiate(readFileSync(join(out, "koreograf.wasm")), go.importObject);
go.run(instance); // defines koreograf, as in worker.js

// Processors may round differently, so compare numbers loosely. IDs depend on them, so ignore those.
const number = /-?\d+(?:\.\d+)?/g;
function same(a, b) {
  [a, b] = [a, b].map((svg) => svg.replace(/koreograf-[0-9a-f]{8}/g, "ID"));
  if (a.replace(number, "0") !== b.replace(number, "0")) return false;
  const wanted = b.match(number);
  return a.match(number).every((n, i) => Math.abs(n - wanted[i]) <= 0.01);
}

const files = globSync(["examples/*/*.kgf", "docs/guide/*/*.kgf"], { cwd: root });
const problems = [];
for (const file of files) {
  const { svg, problems: mistakes, error } = koreograf(readFileSync(join(root, file), "utf8"));
  if (error) problems.push(`${file}: ${error}`);
  else if (mistakes) problems.push(...mistakes.map((m) => `${file}:${m.line}:${m.column}: ${m.message}`));
  else if (!same(svg, readFileSync(join(root, file.replace(/kgf$/, "svg")), "utf8"))) problems.push(`${file}: the drawing differs`);
}
const wrong = koreograf("algorithm\na: array = [1\nstep \"x\" { swap }\n").problems ?? [];
if (wrong.map((m) => m.line).join() !== "3,3") problems.push(`two mistakes gave ${JSON.stringify(wrong)}`);
if (!files.length) problems.push("no files found");
for (const p of problems) console.error(`playground: ${p}`);
if (!problems.length) console.log(`playground: draws all ${files.length} files as the command line does`);
process.exit(problems.length ? 1 : 0); // koreograf would wait for more
