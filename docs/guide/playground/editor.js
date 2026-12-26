// The playground's text editor: CodeMirror, with koreograf's notation in color and a mark where an error is.
import { EditorState, StateEffect, StateField } from "@codemirror/state";
import { Decoration, EditorView, keymap, lineNumbers } from "@codemirror/view";
import { HighlightStyle, StreamLanguage, syntaxHighlighting } from "@codemirror/language";
import { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
import { tags } from "@lezer/highlight";

// The words that can start a statement. Anywhere else they are ordinary names.
export const keywords = new Set(
  ("algorithm system step pointer array list tree stack queue heap graph hash matrix layout " +
    "highlight mark unmark swap set move push pop insert new remove tidy send inspect close").split(" "),
);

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

const setError = StateEffect.define(); // a position, or null for none
const errorMark = StateField.define({
  create: () => Decoration.none,
  update(marks, tr) {
    marks = marks.map(tr.changes);
    for (const e of tr.effects) {
      if (!e.is(setError)) continue;
      if (e.value === null) {
        marks = Decoration.none;
        continue;
      }
      const line = tr.state.doc.lineAt(e.value);
      const rest = line.text.slice(e.value - line.from);
      const length = rest.match(/^(?:[\p{L}\p{N}_]+|"[^"]*"?|[^])/u)?.[0].length ?? 0;
      const ranges = [Decoration.line({ class: "error-line" }).range(line.from)];
      if (length) ranges.push(Decoration.mark({ class: "error-mark" }).range(e.value, e.value + length));
      marks = Decoration.set(ranges);
    }
    return marks;
  },
  provide: (field) => EditorView.decorations.from(field),
});

// Tab keeps its usual job of moving to the next control, so that nobody using a keyboard is stuck in the editor.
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
        errorMark,
        EditorView.contentAttributes.compute([errorMark], (state) => ({
          "aria-labelledby": labelID,
          "aria-invalid": String(state.field(errorMark).size > 0),
        })),
      ],
    }),
  });
  return {
    text: () => view.state.doc.toString(),
    focus: () => view.focus(),
    clearError: () => view.dispatch({ effects: setError.of(null) }),
    // The compiler counts columns in whole characters, and CodeMirror in UTF-16 units.
    showError(line, column) {
      if (line > view.state.doc.lines) return;
      const { from, text } = view.state.doc.line(line);
      const at = from + [...text].slice(0, column - 1).join("").length;
      view.dispatch({ effects: [setError.of(at), EditorView.scrollIntoView(at)] });
    },
  };
}
