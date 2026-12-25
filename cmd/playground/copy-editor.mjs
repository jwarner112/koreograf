// Copies each installed package's module and license to the playground: @codemirror/view becomes codemirror-view.js.
import { copyFileSync, mkdirSync, readFileSync, rmSync } from "node:fs";
import { join } from "node:path";

const here = import.meta.dirname;
const out = join(here, "../../docs/guide/playground/codemirror");
const { packages } = JSON.parse(readFileSync(join(here, "package-lock.json")));
rmSync(out, { recursive: true, force: true });
mkdirSync(out, { recursive: true });
for (const path of Object.keys(packages)) {
  if (!path) continue; // this project itself
  const dir = join(here, path);
  const { name, exports, module } = JSON.parse(readFileSync(join(dir, "package.json")));
  const entry = exports?.["."] ?? exports;
  const file = typeof entry === "string" ? entry : (entry?.import?.default ?? entry?.import ?? module);
  const flat = name.replace("@", "").replace("/", "-");
  copyFileSync(join(dir, file), join(out, flat + ".js"));
  copyFileSync(join(dir, "LICENSE"), join(out, flat + ".LICENSE.txt"));
}
