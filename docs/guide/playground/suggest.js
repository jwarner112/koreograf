// What the playground's editor suggests: the notation's own words, and names the text has declared.
// It reads the notation only roughly, since the text is usually half written. The parser has the last word.

// The words that start a statement in each mode, outside a step and inside one.
export const words = {
  algorithm: {
    declare: "array list tree stack queue heap graph hash matrix pointer layout mark step",
    act: "highlight mark unmark swap set move push pop insert new remove tidy layout",
  },
  system: {
    declare: "layout mark step",
    act: "send set inspect close highlight mark unmark",
    shapes: "service database queue person message inspector",
  },
  flowchart: {
    declare: "layout mark step",
    act: "visit highlight mark unmark",
    shapes: "terminal process decision input output",
  },
};
const layouts = "map at circle layers force";
const colors = "teal red blue purple black";

// The kinds of structure that an action accepts. The others accept any.
const accepts = {
  push: "stack queue heap",
  pop: "stack queue heap",
  insert: "queue",
  tidy: "list",
  layout: "graph",
  move: "pointer",
  new: "list tree graph hash",
  remove: "list tree graph hash queue",
};
const structures = "array list tree stack queue heap graph hash matrix";
const joints = ["->", "<->", "-"];
const isName = /^[\p{L}_][\p{L}\p{N}_]*$/u;
const isValue = /^[\p{L}\p{N}_"]|^-\d/u;

// scan splits text into statements, each a list of tokens. The last statement is the unfinished one.
// It is null if the text stops inside a string or comment.
function scan(text) {
  const token = /#.*|"(?:[^"\\\n]|\\.)*"?|-?\d+(?:\.\d+)?|[\p{L}_][\p{L}\p{N}_]*|<->|->|\n|[^\s]/gu;
  const statements = [];
  let depth, current, inStep = false, afterStep = false;
  const next = () => {
    depth = 0;
    current = { tokens: [], inStep, afterStep };
    statements.push(current);
  };
  next();
  for (const { 0: t, index } of text.matchAll(token)) {
    const atEnd = index + t.length === text.length;
    if (atEnd && (t[0] === "#" || (t[0] === '"' && !/^"(?:[^"\\]|\\.)*"$/.test(t)))) return null;
    if (t[0] === "#") continue;
    const { tokens } = current;
    if (t === "\n" || t === ";") {
      // Outside a step, a list or map may span lines.
      if (!depth || inStep) next();
    } else if (t === "{" && !inStep && tokens[0] === "step") {
      inStep = afterStep = true;
      next();
    } else if (t === "}" && !depth && inStep) {
      inStep = false;
      next();
      current.tokens.push(t); // only the end of the line may follow
    } else {
      if ("[{".includes(t)) depth++;
      if ("]}".includes(t)) depth--;
      tokens.push(t);
    }
  }
  return statements;
}

const modeOf = (statements) => {
  const word = statements.find(({ tokens }) => tokens.length)?.tokens[0];
  return Object.hasOwn(words, word ?? "") ? word : null;
};

// declared finds each name's kind, and the nodes in it.
function declared(statements, mode) {
  const names = new Map();
  for (const { tokens: t, inStep } of statements) {
    if (mode !== "algorithm") {
      if (!inStep && t[1] === ":" && isName.test(t[0]) && t[2]) names.set(t[0], { kind: t[2], nodes: new Set() });
      continue;
    }
    if (inStep) {
      if (t[0] === "new" && t[2] === "{" && t[4] === "}") names.get(t[1])?.nodes.add(t[3]);
      continue;
    }
    const [kind, name] = t;
    if (!`${structures} pointer`.split(" ").includes(kind) || !isName.test(name ?? "")) continue;
    const nodes = new Set();
    names.set(name, { kind, nodes });
    if (!["list", "tree", "graph", "hash"].includes(kind)) continue;
    let depth = 0;
    const equals = t.indexOf("="); // a hash table's size comes first
    for (let i = equals + 1; equals > 0 && i < t.length; i++) {
      if (t[i] === "[") depth++;
      else if (t[i] === "]") depth--;
      else if (depth === (kind === "hash" ? 2 : 1) && t[i - 1] !== ":" && t[i] !== "_" && isValue.test(t[i])) nodes.add(t[i]);
    }
  }
  return names;
}

// suggest returns what could be written at a position: where the word there starts, and the options.
// It returns null for nothing. Asked means that someone pressed the key for suggestions, and is not only typing.
export function suggest(text, pos, asked = false) {
  const typed = text.slice(0, pos).match(/(?<![\p{L}\p{N}_])[\p{L}_][\p{L}\p{N}_]*$/u)?.[0] ?? "";
  if (!typed && !asked) return null;
  const from = pos - typed.length;
  const before = scan(text.slice(0, from));
  if (!before) return null;
  const options = expected(before, text, pos, asked);
  // A finished word needs no help, and Enter should then start a new line.
  if (!options.length || (!asked && options.some(({ label }) => label === typed))) return null;
  return { from, options };
}

function expected(before, text, pos, asked) {
  const { tokens: t, inStep, afterStep } = before.at(-1);
  const [first] = t;
  const last = t.at(-1);
  const keywords = (list) => list.split(" ").map((label) => ({ label, type: "keyword" }));
  const mode = modeOf(before);
  if (!mode) return before.some(({ tokens }) => tokens.length) ? [] : keywords(Object.keys(words).join(" "));

  const names = declared(scan(text) ?? scan(text + "\n"), mode);
  const named = (kinds) =>
    [...names].filter(([, { kind }]) => kinds.split(" ").includes(kind)).map(([label, { kind }]) => ({ label, detail: kind, type: "variable" }));
  const nodes = (name) => [...(names.get(name)?.nodes ?? [])].map((label) => ({ label, detail: "node", type: "variable" }));
  const { declare, act, shapes = "" } = words[mode];
  const parts = shapes.replace(/ message inspector$/, "");

  if (!t.length) {
    if (inStep) return keywords(act);
    const options = keywords(afterStep ? "step" : declare);
    // A whole step, unless something already follows on this line.
    if (!/^[^\n]*\S/.test(text.slice(pos))) options.at(-1).snippet = 'step "${caption}" {\n  ${}\n}';
    return afterStep ? options : [...options, ...named(parts)]; // a part may start a line
  }
  if (first === "layout" && (!inStep || mode === "algorithm")) {
    const at = mode === "algorithm" ? 2 : 1; // an algorithm names the graph first
    if (t.length < at) return named(accepts.layout);
    if (t.length === at) return keywords(layouts);
    if (t[at] !== "layers") return [];
    if (t.length === at + 1) return keywords("from");
    return t.length === at + 2 ? (mode === "algorithm" ? nodes(t[1]) : named(parts)) : [];
  }
  // A color follows a whole part.
  if (first === "mark" && t.length > 1 && (/[\]}]/.test(last) || (mode !== "algorithm" && isValue.test(last)))) {
    return keywords(colors);
  }
  const listed = last === first || last === ",";
  const emphasis = ["highlight", "mark", "unmark"].includes(first);

  if (mode === "algorithm") {
    const open = t.lastIndexOf("{");
    if (open > 0 && !t.includes("}", open)) {
      if (first === "new" && t.length === open + 1) return []; // a name nobody has used
      return t.length === open + 1 || joints.includes(last) ? nodes(t[open - 1]) : [];
    }
    if (["pointer", "move"].includes(first) && last === "->") return named(structures);
    if (!inStep && first !== "mark") return [];
    if (emphasis || first === "swap") return listed ? named(structures) : [];
    if (t.length === 1) return named(accepts[first] ?? (first === "set" ? structures : ""));
    // Any value may be here, so do not guess while someone types one.
    const source = (first === "set" && last === "=") || (first === "push" && t.length === 2);
    return asked && source ? named(structures) : [];
  }

  if (!inStep && first !== "mark") {
    if (t.length !== 2) return [];
    return last === ":" ? keywords(shapes) : joints.includes(last) ? named(parts) : [];
  }
  if (emphasis) return listed ? named(`${parts} message`) : joints.includes(last) ? named(parts) : [];
  if (first === "visit") return t.length === 1 ? named(parts) : [];
  if (first === "send") return t.length === 1 || last === "->" ? named(parts) : t.length === 4 ? named("message") : [];
  if (first === "set") return t.length === 1 ? named(`${parts} message`) : [];
  if (first === "close") return t.length === 1 ? named("inspector") : [];
  if (first === "inspect") {
    return [named(`${parts} message`), keywords("via"), named("inspector")][t.length - 1] ?? [];
  }
  return [];
}
