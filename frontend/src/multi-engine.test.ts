import assert from "node:assert/strict";
import { test } from "node:test";
import {
  addVertical,
  apply,
  backspace,
  closestOffset,
  columnSelect,
  cursor,
  deleteForward,
  deleteToLineStart,
  deleteWordBackward,
  firstWhere,
  lineAt,
  moveHorizontal,
  moveVertical,
  normalize,
  offsetNear,
  replaceEach,
  scrollTarget,
  selectAllMatches,
  duplicateLines,
  selectedText,
  single,
  typeEach,
  typeText,
  visibleSpan,
  type Grid,
  type Selection,
} from "./multi-engine.ts";

const CELL = 10;
const LINE = 28;

interface Layout {
  wrap?: number;
  width?: (character: string) => number;
}

function gridOf(text: string, layout: Layout = {}): Grid {
  const wrap = layout.wrap ?? Infinity;
  const width = layout.width ?? (() => CELL);
  const points: { x: number; y: number }[] = [];
  let line = 0;
  let x = 0;
  for (let at = 0; at <= text.length; at += 1) {
    const character = text[at];
    if (character === undefined) {
      points.push({ x, y: line * LINE + LINE / 2 });
      break;
    }
    if (character === "\n") {
      points.push({ x, y: line * LINE + LINE / 2 });
      line += 1;
      x = 0;
      continue;
    }
    const advance = character === "\t" ? CELL * (4 - ((x / CELL) % 4)) : width(character);
    if (x > 0 && x + advance > wrap * CELL) {
      line += 1;
      x = 0;
    }
    points.push({ x, y: line * LINE + LINE / 2 });
    x += advance;
  }
  return { length: text.length, gap: LINE / 2, probe: (offset) => points[offset] ?? { x: 0, y: 0 } };
}

const heads = (selection: Selection): number[] => selection.ranges.map((range) => range.head);
const spans = (selection: Selection): number[][] => selection.ranges.map((range) => [range.anchor, range.head]);

test("a caret added below lands on the same pixel column even when a tab is in the way", () => {
  const text = "a\tb\nabcdefgh";
  const grid = gridOf(text);
  const edit = addVertical(grid, single(cursor(2)), 1);
  assert.deepEqual(heads(edit), [2, 8]);
  assert.notEqual(heads(edit)[1], 6);
});

test("a caret added above a tabbed line also follows the pixels", () => {
  const text = "abcdefgh\na\tb";
  const grid = gridOf(text);
  assert.deepEqual(heads(addVertical(grid, single(cursor(11)), -1)), [4, 11]);
});

test("a caret added below keeps its goal x and clamps to short lines", () => {
  const text = "abcdef\nab\nabcdef";
  const grid = gridOf(text);
  let selection = single(cursor(5));
  selection = addVertical(grid, selection, 1);
  selection = addVertical(grid, selection, 1);
  assert.deepEqual(heads(selection), [5, 9, 15]);
});

test("a caret added above the first line or below the last changes nothing", () => {
  assert.deepEqual(heads(addVertical(gridOf("ab\ncd"), single(cursor(1)), -1)), [1]);
  assert.deepEqual(heads(addVertical(gridOf("ab\ncd"), single(cursor(4)), 1)), [4]);
});

test("each press adds one caret in the direction pressed, never a fan out", () => {
  const grid = gridOf("aaaa\nbbbb\ncccc\ndddd");
  let selection = single(cursor(7));
  selection = addVertical(grid, selection, 1);
  assert.deepEqual(heads(selection), [7, 12]);
  selection = addVertical(grid, selection, -1);
  assert.deepEqual(heads(selection), [2, 7, 12]);
  selection = addVertical(grid, selection, -1);
  assert.deepEqual(heads(selection), [2, 7, 12]);
});

test("proportional text lands on the closest pixel, not the same character count", () => {
  const widths: Record<string, number> = { i: 4, W: 20 };
  const text = "WWWW\niiiiiiiiiiii";
  const grid = gridOf(text, { width: (character) => widths[character] ?? CELL });
  const below = addVertical(grid, single(cursor(2)), 1);
  assert.deepEqual(heads(below), [2, 5 + 10]);
});

test("wrapped lines count as visual lines when moving vertically", () => {
  const text = "abcdefghij";
  const grid = gridOf(text, { wrap: 5 });
  let selection = moveVertical(grid, single(cursor(2)), 1, false);
  assert.deepEqual(heads(selection), [7]);
  selection = moveVertical(grid, selection, 1, false);
  assert.deepEqual(heads(selection), [10]);
  selection = moveVertical(grid, selection, -1, false);
  assert.deepEqual(heads(selection), [2]);
  assert.deepEqual(heads(moveVertical(grid, selection, -1, false)), [0]);
});

test("moving vertically keeps each caret's goal x through a short line", () => {
  const grid = gridOf("abcdef\nab\nabcdef");
  let selection = single(cursor(5));
  selection = moveVertical(grid, selection, 1, false);
  assert.deepEqual(heads(selection), [9]);
  selection = moveVertical(grid, selection, 1, false);
  assert.deepEqual(heads(selection), [15]);
});

test("moving vertically past the first or last line goes to the start or the end", () => {
  const grid = gridOf("abc\ndef");
  assert.deepEqual(heads(moveVertical(grid, single(cursor(1)), -1, false)), [0]);
  assert.deepEqual(heads(moveVertical(grid, single(cursor(5)), 1, false)), [7]);
});

test("extending vertically keeps the anchor", () => {
  const grid = gridOf("abcd\nefgh");
  const selection = moveVertical(grid, single(cursor(2)), 1, true);
  assert.deepEqual(spans(selection), [[2, 7]]);
});

test("a tie between two columns picks the earlier one", () => {
  const grid = gridOf("abcd");
  assert.equal(closestOffset(grid, { from: 0, to: 4 }, 25), 2);
  assert.equal(closestOffset(grid, { from: 0, to: 4 }, 26), 3);
});

test("the closest offset is clamped to the line", () => {
  const grid = gridOf("ab\ncdef");
  assert.equal(closestOffset(grid, { from: 0, to: 2 }, 500), 2);
  assert.equal(closestOffset(grid, { from: 0, to: 2 }, -50), 0);
});

test("a tab is as wide as its pixels when picking the offset", () => {
  const grid = gridOf("\tx");
  assert.equal(closestOffset(grid, { from: 0, to: 2 }, 15), 0);
  assert.equal(closestOffset(grid, { from: 0, to: 2 }, 25), 1);
  assert.equal(closestOffset(grid, { from: 0, to: 2 }, 39), 1);
});

test("an offset near a point finds the line by y and the column by x", () => {
  const grid = gridOf("ab\ncdef\nghi");
  assert.equal(offsetNear(grid, 21, LINE * 1.5), 3 + 2);
  assert.equal(offsetNear(grid, 500, LINE * 0.5), 2);
  assert.equal(offsetNear(grid, 0, -300), 0);
  assert.equal(offsetNear(grid, 500, 9000), 11);
});

test("a line is the run of offsets sharing a y", () => {
  const grid = gridOf("ab\ncdef\nghi");
  assert.deepEqual(lineAt(grid, 4), { from: 3, to: 7 });
  assert.deepEqual(lineAt(grid, 0), { from: 0, to: 2 });
  assert.deepEqual(lineAt(grid, 11), { from: 8, to: 11 });
});

test("firstWhere finds the first match in a monotone run, or one past the end", () => {
  assert.equal(firstWhere(0, 9, (at) => at >= 4), 4);
  assert.equal(firstWhere(0, 9, () => false), 10);
  assert.equal(firstWhere(3, 9, () => true), 3);
});

test("the visible span covers the lines in view with a margin", () => {
  const text = Array.from({ length: 100 }, (_, index) => `line ${index}`).join("\n");
  const grid = gridOf(text);
  const span = visibleSpan(grid, LINE * 40, LINE * 50);
  const lineOfOffset = (offset: number): number => text.slice(0, offset).split("\n").length - 1;
  assert.ok(lineOfOffset(span.from) <= 38 && lineOfOffset(span.from) >= 36);
  assert.ok(lineOfOffset(span.to) >= 52 && lineOfOffset(span.to) <= 54);
  assert.deepEqual(visibleSpan(grid, -9000, 9000), { from: 0, to: text.length });
});

test("column select gives one range per visual line, clipped to each line", () => {
  const grid = gridOf("abcdef\nab\nabcdef");
  const selection = columnSelect(grid, 4, 14, 40, 40);
  assert.deepEqual(spans(selection), [[4, 4], [9, 9], [14, 14]]);
  assert.equal(selection.primary, 2);
});

test("column select across tabs keeps the pixel rectangle", () => {
  const text = "a\tbcd\nxxxxxxxx\na\tbcd";
  const grid = gridOf(text);
  const selection = columnSelect(grid, 2, 17, 40, 60);
  assert.deepEqual(spans(selection), [[2, 4], [10, 12], [17, 19]]);
});

test("dragging upward or leftward reverses each range and picks the first as primary", () => {
  const grid = gridOf("abcdef\nabcdef");
  const selection = columnSelect(grid, 12, 1, 50, 10);
  assert.deepEqual(spans(selection), [[5, 1], [12, 8]]);
  assert.equal(selection.primary, 0);
});

test("column select on one line is a single range", () => {
  const grid = gridOf("abcdef");
  assert.deepEqual(spans(columnSelect(grid, 1, 4, 10, 40)), [[1, 4]]);
});

test("typing inserts at every caret and carets land after the text", () => {
  const text = "a\nb\nc";
  const selection = normalize([cursor(1), cursor(3), cursor(5)], 0);
  const edit = typeText(selection, "XY");
  assert.equal(apply(text, edit.changes), "aXY\nbXY\ncXY");
  assert.deepEqual(heads(edit.selection), [3, 7, 11]);
});

test("typing over selections replaces each one", () => {
  const text = "foo bar foo";
  const selection = normalize([{ anchor: 0, head: 3 }, { anchor: 8, head: 11 }], 1);
  const edit = typeText(selection, "x");
  assert.equal(apply(text, edit.changes), "x bar x");
  assert.deepEqual(heads(edit.selection), [1, 7]);
});

test("backspace removes one character at each caret and merges touching deletions", () => {
  const text = "abcd";
  const edit = backspace(text, normalize([cursor(2), cursor(3)], 0));
  assert.equal(apply(text, edit.changes), "ad");
  assert.deepEqual(heads(edit.selection), [1]);
});

test("backspace and delete take a whole emoji, never half of it", () => {
  const text = "a\u{1F600}b";
  assert.equal(apply(text, backspace(text, single(cursor(3))).changes), "ab");
  assert.equal(apply(text, deleteForward(text, single(cursor(1))).changes), "ab");
  assert.deepEqual(heads(moveHorizontal(text, single(cursor(1)), 1, false, false)), [3]);
  assert.deepEqual(heads(moveHorizontal(text, single(cursor(3)), -1, false, false)), [1]);
});

test("delete forward at the end of the text is a no-op there", () => {
  const text = "ab\ncd";
  const edit = deleteForward(text, normalize([cursor(0), cursor(5)], 0));
  assert.equal(apply(text, edit.changes), "b\ncd");
});

test("deleting to the line start and by word work at every caret", () => {
  const text = "one two\nthree four";
  const carets = normalize([cursor(7), cursor(18)], 0);
  assert.equal(apply(text, deleteToLineStart(text, carets).changes), "\n");
  assert.equal(apply(text, deleteWordBackward(text, carets).changes), "one \nthree ");
});

test("duplicating with a caret copies the line down and keeps the column", () => {
  const text = "ab\ncd\nef";
  const edit = duplicateLines(text, cursor(4));
  assert.equal(apply(text, edit.changes), "ab\ncd\ncd\nef");
  assert.deepEqual(spans(edit.selection), [[7, 7]]);
});

test("duplicating a selection copies whole lines and selects the copy", () => {
  const text = "123\n456\n789\nqwe\nasd";
  const edit = duplicateLines(text, { anchor: 6, head: 13 });
  assert.equal(apply(text, edit.changes), "123\n456\n789\nqwe\n456\n789\nqwe\nasd");
  assert.deepEqual(spans(edit.selection), [[16, 28]]);
});

test("duplicating the last line without a break adds one", () => {
  const text = "ab\ncd";
  const edit = duplicateLines(text, cursor(4));
  assert.equal(apply(text, edit.changes), "ab\ncd\ncd");
  assert.deepEqual(spans(edit.selection), [[7, 7]]);
});

test("select all occurrences finds each one", () => {
  assert.equal(selectAllMatches("a.b a.b a.b", single({ anchor: 0, head: 3 })).ranges.length, 3);
  assert.equal(selectAllMatches("foo bar foo", single(cursor(1))).ranges.length, 2);
});

test("moving left collapses a selection to its start", () => {
  assert.deepEqual(heads(moveHorizontal("abcdef", single({ anchor: 1, head: 4 }), -1, false, false)), [1]);
});

test("typeEach distributes one part per caret", () => {
  const text = "a\nb\nc";
  const edit = typeEach(normalize([cursor(1), cursor(3), cursor(5)], 0), ["1", "2", "3"]);
  assert.equal(apply(text, edit.changes), "a1\nb2\nc3");
});

test("copying joins the selections in order", () => {
  const selection = normalize([{ anchor: 0, head: 3 }, { anchor: 8, head: 11 }], 0);
  assert.deepEqual(selectedText("foo bar foo", selection), ["foo", "foo"]);
});

test("replacing several ranges puts a caret after each replacement and keeps the main one", () => {
  const text = "ab cd ef";
  const edit = replaceEach(normalize([{ anchor: 0, head: 2 }, { anchor: 6, head: 8 }], 1), [
    { from: 0, to: 2, insert: "AAA" },
    { from: 6, to: 8, insert: "E" },
  ]);
  assert.equal(apply(text, edit.changes), "AAA cd E");
  assert.deepEqual(heads(edit.selection), [3, 8]);
  assert.equal(edit.selection.primary, 1);
});

test("scrolling brings an off-screen caret in and leaves a visible one alone", () => {
  assert.equal(scrollTarget(500, 28, 0, 400), 500 - 400 + 84);
  assert.equal(scrollTarget(10, 28, 300, 400), 0);
  assert.equal(scrollTarget(150, 28, 100, 400), 100);
});
