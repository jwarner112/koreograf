// The playground's text editor: CodeMirror, with koreograf's notation in color, suggestions, and a mark where an error is.
import { autocompletion, snippetCompletion } from "@codemirror/autocomplete";
import { EditorState, StateEffect, StateField } from "@codemirror/state";
import { Decoration, EditorView, keymap, lineNumbers } from "@codemirror/view";
import { HighlightStyle, StreamLanguage, syntaxHighlighting } from "@codemirror/language";
import { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
import { tags } from "@lezer/highlight";
import { suggest, words } from "./suggest.js";

// The words that can start a statement. Anywhere else they are ordinary names.
const keywords = new Set(Object.entries(words).flatMap(([mode, { declare, act }]) => [mode, ...`${declare} ${act}`.split(" ")]));

const notation = StreamLanguage.define({
  startState: () => ({ start: true, caption: false }), // at the start of a statement? just after a string?
  token(stream, state) {
    if (stream.sol()) state.start = true;
    if (stream.eatSpace()) return null;
    if (stream.match(/^#.*/)) return "comment";
    const { start, caption } = state;
    state.start = state.caption = false;
    if (stream.match(/^"(?:[^"\\]|\\.)*"?/)) {
      state.caption = true;
      return "string";
    }
    if (stream.match(/^\d+(?:\.\d+)?/)) return "number";
    const word = stream.match(/^[\p{L}_][\p{L}\p{N}_]*/u);
    // Before a colon it is a name, as in a system's "queue: service" or a property.
    if (word) return start && keywords.has(word[0]) && !stream.match(/^\s*:/, false) ? "keyword" : null;
    const c = stream.next();
    // A step's brace follows its caption. Others hold a node's name or a map.
    state.start = (c === "{" && caption) || c === ";";
    return null;
  },
});

const colors = HighlightStyle.define([
  { tag: tags.keyword, color: "var(--accent)" },
  { tag: tags.string, color: "var(--string)" },
  { tag: tags.number, color: "var(--number)" },
  { tag: tags.comment, color: "var(--muted)" },
]);

const suggestions = autocompletion({
  icons: false,
  override: [
    ({ state, pos, explicit }) => {
      const found = suggest(state.doc.toString(), pos, explicit);
      return found && {
        from: found.from,
        options: found.options.map(({ snippet, ...option }) => (snippet ? snippetCompletion(snippet, option) : option)),
      };
    },
  ],
});

const setErrors = StateEffect.define(); // a position, or null for none
const errorMarks = StateField.define({
  create: () => Decoration.none,
  update(marks, tr) {
    marks = marks.map(tr.changes);
    for (const e of tr.effects) {
      if (!e.is(setErrors)) continue;
      if (e.value === null) {
        marks = Decoration.none;
        continue;
      }
      const ranges = [];
      for (const at of e.value) {
        const line = tr.state.doc.lineAt(at);
        const rest = line.text.slice(at - line.from);
        const length = rest.match(/^(?:[\p{L}\p{N}_]+|"[^"]*"?|[^])/u)?.[0].length ?? 0;
        ranges.push(Decoration.line({ class: "error-line" }).range(line.from));
        if (length) ranges.push(Decoration.mark({ class: "error-mark" }).range(at, at + length));
      }
      marks = Decoration.set(ranges, true);
    }
    return marks;
  },
  provide: (field) => EditorView.decorations.from(field),
});

// Tab keeps its usual job of moving to the next control, so that nobody using a keyboard is stuck in the editor.
// Enter accepts a suggestion. Only while filling in a new step does Tab move within the text.
export function createEditor(parent, text, labelID) {
  const view = new EditorView({
    parent,
    state: EditorState.create({
      doc: text,
      extensions: [
        lineNumbers(),
        history(),
        keymap.of([...defaultKeymap, ...historyKeymap]),
        EditorState.tabSize.of(2),
        notation,
        syntaxHighlighting(colors),
        suggestions,
        errorMarks,
        EditorView.contentAttributes.compute([errorMarks], (state) => ({
          "aria-labelledby": labelID,
          "aria-invalid": String(state.field(errorMarks).size > 0),
        })),
      ],
    }),
  });
  return {
    text: () => view.state.doc.toString(),
    replace: (text) => view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: text }, selection: { anchor: 0 }, scrollIntoView: true }),
    focus: () => view.focus(),
    clearErrors: () => view.dispatch({ effects: setErrors.of(null) }),
    // The compiler counts columns in whole characters, and CodeMirror in UTF-16 units.
    showErrors(problems, scroll) {
      const at = problems.filter(({ line }) => line <= view.state.doc.lines).map(({ line, column }) => {
        const { from, text } = view.state.doc.line(line);
        return from + [...text].slice(0, column - 1).join("").length;
      });
      if (!at.length) return;
      const effects = [setErrors.of(at)];
      if (scroll) effects.push(EditorView.scrollIntoView(at[0]));
      view.dispatch({ effects });
    },
  };
}
