// What the playground's editor suggests: the notation's own words, and names the text has declared.
// It reads the notation only roughly, since the text is usually half written. The parser has the last word.

// The words that start a statement in each mode, outside a step and inside one.
export const words = {
  algorithm: {
    declare: "layout mark scenario step",
    act: "highlight mark unmark swap set point push pop insert new remove tidy layout",
    shapes: "array list tree stack queue heap graph hash matrix pointer",
  },
  system: {
    declare: "layout mark scenario step",
    act: "send set inspect close highlight mark unmark",
    shapes: "service database queue person message inspector group",
  },
  flowchart: {
    declare: "layout mark scenario step",
    act: "visit highlight mark unmark",
    shapes: "terminal process decision input output",
  },
};
export const layouts = "map at circle layers force";
export const colors = "teal red blue purple black";

// The kinds of structure that an action accepts. The others accept any.
const accepts = {
  push: "stack queue heap",
  pop: "stack queue heap",
  insert: "queue",
  tidy: "list",
  layout: "graph",
  point: "pointer",
  new: "list tree graph hash",
  remove: "list tree graph hash queue",
};
const structures = "array list tree stack queue heap graph hash matrix";
const joints = ["->", "=>", "-->", "..>", "-->>", "..>>", "<->", "<=>", "<-->", "<..>", "-", "==", "--", ".."];
const isName = /^[\p{L}_][\p{L}\p{N}_]*$/u;

// A list without brackets goes on in the next line after a comma, unless that starts a new action or step.
const actions = [...new Set(Object.values(words).flatMap(({ act }) => act.split(" ")))].join("|");
const anew = new RegExp(`^\\s*(?:(?:${actions})\\s+(?!(?:${colors.replaceAll(" ", "|")})(?![\\p{L}\\p{N}_]))(?:[\\p{L}_]|$)|(?:send|step|scenario)\\s*"|\\})`, "u");
export const goesOn = (first, last, rest) => last === "," && ["highlight", "mark", "unmark", "swap"].includes(first) && !anew.test(rest);

// Documents share nothing, so only the one around the cursor matters. A "---" goes between two.
export const separates = /^[^\S\n]*---[^\S\n]*(?:#.*)?$/u;

// documentAt returns where the document around a position starts and ends, or null on a line between two.
function documentAt(text, pos) {
  let start = 0;
  for (const { 0: line, index } of text.matchAll(new RegExp(separates, "gmu"))) {
    if (pos < index) return [start, index];
    if (pos <= index + line.length) return null;
    start = index + line.length;
  }
  return [start, text.length];
}

// scan splits text into statements, each a list of tokens. The last statement is the unfinished one.
// It is null if the text stops inside a string or comment.
function scan(text) {
  const token = /#.*|"(?:[^"\\\n]|\\.)*"?|-?\d+(?:\.\d+)?|[\p{L}_][\p{L}\p{N}_]*|<(?:-{1,2}|\.\.|=)>|(?:--|\.\.)>{0,2}|->|=>|==|\n|[^\s]/gu;
  const statements = [];
  let depth, current, inStep = false, afterStep = false, scenarios = false;
  const next = () => {
    const [first, name, more] = current?.tokens ?? [];
    if (!current?.inStep && first === "scenario" && name?.[0] === '"' && more !== ":") afterStep = scenarios = true;
    depth = 0;
    current = { tokens: [], inStep, afterStep, scenarios };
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
      if (t === "\n" && goesOn(tokens[0], tokens.at(-1), text.slice(index))) continue;
      if (!depth || inStep) next();
    } else if (t === "{" && !inStep && tokens[0] === "step" && tokens.length === 2) {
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

// unlabeled leaves out the label of a declaration, as in API "Order API": service.
const unlabeled = (t) => (t[1]?.[0] === '"' && t[2] === ":" ? [t[0], ...t.slice(2)] : t);

// declared finds each name's kind, and the nodes in it.
function declared(statements, mode) {
  const names = new Map();
  for (const { tokens, inStep } of statements) {
    const t = unlabeled(tokens);
    if (inStep) {
      if (t[0] === "new" && t[2] === "{" && (t[4] === "}" || t[4]?.[0] === '"')) names.get(t[1])?.nodes.add(t[3]);
      continue;
    }
    const [name, colon, kind] = t;
    if (colon !== ":" || !isName.test(name) || !kind) continue;
    const nodes = new Set();
    names.set(name, { kind, nodes });
    if (mode !== "algorithm" || !["list", "tree", "graph", "hash"].includes(kind)) continue;
    let depth = 0;
    const equals = t.indexOf("="); // a hash table's size comes first
    for (let i = equals + 1; equals > 0 && i < t.length; i++) {
      if ("[{".includes(t[i])) depth++;
      else if ("]}".includes(t[i])) depth--;
      else if (depth === (kind === "hash" ? 2 : 1) && ["{", ",", ...joints].includes(t[i - 1]) && !["_", ","].includes(t[i])) nodes.add(t[i]);
    }
  }
  return names;
}

// suggest returns what could be written at a position: where the word there starts, and the options.
// It returns null for nothing. Asked means that someone pressed the key for suggestions, and is not only typing.
export function suggest(text, pos, asked = false) {
  const document = documentAt(text, pos);
  if (!document) return null;
  const [start, end] = document;
  const found = suggestIn(text.slice(start, end), pos - start, asked);
  return found && { ...found, from: found.from + start };
}

function suggestIn(text, pos, asked) {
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
  const { tokens, inStep, afterStep, scenarios } = before.at(-1);
  const t = unlabeled(tokens);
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
  const parts = shapes.replace(/ message inspector group$/, "");

  if (!t.length) {
    if (inStep) return keywords(act);
    // Once there are steps, only a drawing that began with a scenario can have more of them.
    const options = keywords(afterStep ? (scenarios ? "scenario step" : "step") : declare);
    // A whole step or scenario, unless something already follows on this line.
    if (!/^[^\n]*\S/.test(text.slice(pos))) {
      options.at(-1).snippet = 'step "${caption}" {\n  ${}\n}';
      const scenario = options.find(({ label }) => label === "scenario");
      if (scenario) scenario.snippet = 'scenario "${name}"\n';
    }
    return afterStep || mode === "algorithm" ? options : [...options, ...named(parts)]; // a part may start a line
  }
  if (!inStep && t[1] === ":") {
    if (t.length === 2) return keywords(shapes);
    if (mode === "system" && t[2] === "group") return "{,".includes(last) ? named(parts) : [];
    if (mode !== "algorithm" || t[2] !== "pointer") return [];
    return [keywords("at"), named(structures), [], nodes(t[4])][last === "{" || t.length < 5 ? t.length - 3 : 2] ?? [];
  }
  if (first === "layout" && (!inStep || mode === "algorithm")) {
    const at = mode === "algorithm" ? 2 : 1; // an algorithm names the graph first
    if (t.length < at) return named(accepts.layout);
    if (t.length === at) return keywords(layouts);
    if (t[at] !== "layers") return [];
    if (t.length === at + 1) return keywords("from");
    return t.length === at + 2 ? (mode === "algorithm" ? nodes(t[1]) : named(parts)) : [];
  }
  const listed = last === first || last === ",";
  const emphasis = ["highlight", "mark", "unmark"].includes(first);

  if (mode === "algorithm") {
    const open = t.lastIndexOf("{");
    if (open > 0 && !t.includes("}", open)) {
      const all = nodes(t[open - 1]), inside = t.slice(open + 1);
      if (first === "new") return joints.includes(last) ? all : [];
      if (inside[0] === "from") return [[], all, keywords("to"), all][inside.length] ?? [];
      const edge = names.get(t[open - 1])?.kind === "graph" && (emphasis || first === "set" || first === "remove");
      return inside.length ? [] : edge ? [...all, ...keywords("from")] : all;
    }
    // A color follows a cell, a node, or the name of a whole structure.
    if (first === "mark" && (/[\]}]/.test(last) || (names.has(last) && ["mark", ","].includes(t.at(-2))))) return keywords(colors);
    if (first === "point" && t.length === 2) return keywords("at");
    if (first === "point" && t.length === 3) return named(structures);
    if (!inStep && first !== "mark") return [];
    if (emphasis || first === "swap") return listed ? named(structures) : [];
    if (t.length === 1) return named(accepts[first] ?? (first === "set" ? structures : ""));
    // Any value may be here, so do not guess while someone types one.
    const source = (first === "set" && last === "=") || (first === "push" && t.length === 2);
    return asked && source ? named(structures) : [];
  }

  if (!inStep && first !== "mark") {
    return t.length === 2 && joints.includes(last) ? named(parts) : [];
  }
  if (emphasis) {
    if (listed) return [...named(`${parts} message`), ...keywords("from")];
    const part = t.slice(Math.max(0, t.lastIndexOf(",")) + 1);
    if (part[0] === "from" && part.length < 4) return [named(parts), keywords("to"), named(parts)][part.length - 1];
    return first === "mark" && /^[\p{L}_"]/u.test(last) ? keywords(colors) : []; // which follow a whole part
  }
  if (first === "visit") return t.length === 1 ? named(parts) : [];
  if (first === "send") {
    const message = named("message"), route = [keywords("from"), named(parts), keywords("to"), named(parts)];
    if (t.length === 1) return [...message, ...route[0]];
    return (t[1] === "from" ? [...route, message] : [message, ...route])[t.length - 1] ?? [];
  }
  if (first === "set") return t.length === 1 ? named(`${parts} message`) : [];
  if (first === "close") return t.length === 1 ? named("inspector") : [];
  if (first === "inspect") {
    return [named(`${parts} message`), keywords("via"), named("inspector")][t.length - 1] ?? [];
  }
  return [];
}
