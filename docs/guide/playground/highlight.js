// Colors koreograf's notation in the playground's editor, for CodeMirror's StreamLanguage. Like suggest.js, it reads the
// text only roughly, since it is usually half written. It returns CodeMirror's own names for kinds of token.
import { colors, goesOn, layouts, separates, words } from "./suggest.js";

const has = (list, word) => list.split(" ").includes(word);
const positions = "top front back last"; // in an index, as in s[top]

export const highlighter = {
  // A statement is a list of tokens, of which only the first and last and how many there are matter. Open holds what is
  // not closed yet: "step" and "props" have statements of their own inside, but "[" and "{" do not.
  startState: () => ({ mode: "", open: [], first: "", last: "", lastKind: "", count: 0, routeFirst: false, from: null, declares: false, type: "" }),

  token(stream, state) {
    const { open } = state;
    if (stream.sol()) {
      if (stream.match(separates, false)) { // another document follows, which shares nothing with this one
        Object.assign(state, highlighter.startState());
        stream.match(/^\s*---/);
        return "punctuation";
      }
      // Only a layout spans lines within a step, and a new step ends whatever someone has left open.
      if (stream.match(/^\s*(?:step|scenario)\s*"/, false)) open.length = 0;
      else if (open.includes("step") && state.first !== "layout") open.length = open.indexOf("step") + 1;
      if (separate(open) && !goesOn(state.first, state.last, stream.string)) begin(state);
    }
    if (stream.eatSpace()) return null;
    if (stream.match(/^#.*/)) return "comment";
    const before = stream.string[stream.pos - 1] ?? " ";
    return read(stream, state, before);
  },
  languageData: { commentTokens: { line: "#" } },
};

const separate = (open) => !open.length || ["step", "props"].includes(open.at(-1));

function begin(state) {
  state.first = state.last = state.lastKind = "";
  state.routeFirst = false;
  state.from = null;
  state.count = 0;
  state.declares = false;
  state.type = "";
}

function read(stream, state, before) {
  const { mode, open, count, last } = state;
  const inside = open.at(-1);
  const took = (token, kind) => {
    if (!count && (kind === "keyword" || token === "}")) state.first = token; // a part called step means nothing special
    state.last = token;
    state.lastKind = kind;
    state.count++;
    return kind;
  };

  if (stream.match(/^"(?:[^"\\]|\\.)*"?/)) {
    return took('"', inside === "props" && !count ? "propertyName" : "string");
  }
  if (stream.match(/^(?:<(?:-{1,2}|\.\.|=)>|(?:--|\.\.)>{0,2}|->|=>|==)/)) return took(stream.current(), "operator");
  // A "-" belongs to a number unless something comes just before it, as in A-1.
  if (stream.match(/^\d[\d_]*(?:\.(?!\.)\d*)?(?:[eE]\d[\d_]*)?/) || (!/[\p{L}\p{N}_"]/u.test(before) && stream.match(/^-\d[\d_]*(?:\.(?!\.)\d*)?(?:[eE]\d[\d_]*)?/))) {
    return took("0", "number");
  }
  const word = stream.match(/^[\p{L}_][\p{L}\p{N}_]*/u)?.[0];
  if (word) {
    const kind = wordKind(word, stream, state);
    if (!mode && !count && Object.hasOwn(words, word)) state.mode = word;
    return took(word, kind);
  }
  if (stream.match("-") || stream.match("=")) return took(stream.current(), "operator");

  const c = stream.next();
  if (c === ";" && separate(open)) {
    begin(state);
  } else if (c === "{" && state.first === "step" && last === '"' && !open.length) {
    open.push("step");
    begin(state);
  } else if (c === "{" && (inside === "props" || (state.declares && mode !== "algorithm" && state.type !== "group"))) {
    open.push("props");
    begin(state);
  } else if (c === "}" && separate(open)) {
    open.pop();
    begin(state);
    took(c); // only the end of the line may follow
  } else {
    if ("[{".includes(c)) open.push(c);
    if ("]}".includes(c)) open.pop();
    if (c === ":" && !open.length && (count === 1 || (count === 2 && last === '"'))) state.declares = true; // a label may come first
    took(c);
  }
  return ":,.".includes(c) ? "punctuation" : null;
}

const lineAhead = new RegExp(`^\\s+(?:[\\p{L}_][\\p{L}\\p{N}_]*\\s+to(?![\\p{L}\\p{N}_])|(?!(?:${colors.replaceAll(" ", "|")})(?![\\p{L}\\p{N}_]))[\\p{L}_])`, "u");

function wordKind(word, stream, state) {
  const { mode, open, first, last, lastKind, count, declares } = state;
  if (!mode) return !count && Object.hasOwn(words, word) ? "keyword" : null;
  const inside = open.at(-1);
  const inStep = open.includes("step");
  const { declare, act, shapes = "" } = words[mode];
  const algorithm = mode === "algorithm";
  if (word === "_") return "atom";
  if (inside === "props") return count ? null : "propertyName";

  if (!count) {
    // Words are not reserved, so a part can be called step.
    if (!inStep && stream.match(/^\s*(?:"(?:[^"\\]|\\.)*"\s*)?:/, false)) return "variableName.definition";
    if (!algorithm && !inStep && stream.match(/^\s*(?:<|-|\.\.|=[=>])/, false)) return "variableName";
    if (has(inStep ? act : declare, word)) return "keyword";
    return algorithm || inStep ? null : "variableName";
  }
  if (first === "}" || (["step", "scenario"].includes(first) && !inStep)) return null;
  if (declares) {
    if (!state.type) {
      state.type = word;
      return has(shapes, word) ? "typeName" : null;
    }
    if (!algorithm) return state.type === "group" && inside === "{" ? "variableName" : null;
    if (state.type === "pointer") {
      if (last === "pointer") return word === "at" ? "keyword" : null;
      return inside !== "[" ? "variableName" : has(positions, word) ? "atom" : null;
    }
    return inside === "{" && last !== ":" ? "variableName" : null; // text without quotes is a mistake
  }

  if (first === "layout") {
    const at = algorithm ? 2 : 1; // an algorithm names the graph first
    if (count === at && has(layouts, word)) return "keyword";
    if (last === "layers" && word === "from") return "keyword";
    return "variableName";
  }
  if (first === "mark" && count > 1 && has(colors, word) && !inside?.match(/[[{]/) && ![",", "."].includes(last) && lastKind !== "keyword") return "atom";

  if (!algorithm) {
    if (first === "send") {
      // Either way round: "hi" from A to B, or from A to B "hi". A message may itself be called from.
      if (count === 1) state.routeFirst = word === "from" && !stream.match(/^\s+from\s+(?!to\b)/, false);
      const at = state.routeFirst ? count : count - 1;
      return (at === 1 && word === "from") || (at === 3 && word === "to") ? "keyword" : "variableName";
    }
    // A line is from A to B. In "mark from red", a part called from gets a color.
    if (word === "from" && [first, ","].includes(last) && has("highlight mark unmark", first) && stream.match(lineAhead, false)) {
      state.from = count;
      return "keyword";
    }
    if (word === "to" && state.from === count - 2) return "keyword";
    if (first === "inspect" && count === 2 && word === "via") return "keyword";
    if (last === ".") return "propertyName";
    return last === ":" ? null : "variableName"; // text without quotes is a mistake
  }
  if (first === "point" && count === 2 && word === "at") return "keyword";
  if (inside) {
    if (inside === "[" && has(positions, word)) return "atom";
    if (inside === "{" && first !== "new") { // g{from A to B}, but not h{from}
      if (word === "from" && last === "{" && stream.match(/^\s*[^\s}]/, false)) {
        state.from = count;
        return "keyword";
      }
      if (word === "to" && state.from === count - 2) return "keyword";
    }
    if (inside !== "step") return inside === "{" ? "variableName" : null;
  }
  if (last === ".") return "propertyName"; // a node's link
  const value = last === "=" || (first === "push" && count === 2) || (first === "insert" && last === "]");
  return value && !stream.match(/^\s*[[{]/, false) ? null : "variableName";
}
