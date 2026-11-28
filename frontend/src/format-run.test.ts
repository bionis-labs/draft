import assert from "node:assert/strict";
import { test } from "node:test";
import { runFormat, type FormatIo, type Replacement } from "./format-run.ts";

interface Fixture {
  io: FormatIo;
  told: string[];
  replaced: Replacement[][];
  copied: string[];
  runs: string[];
}

function fixture(upper: (text: string) => string, note = ""): Fixture {
  const told: string[] = [];
  const replaced: Replacement[][] = [];
  const copied: string[] = [];
  const runs: string[] = [];
  const io: FormatIo = {
    run: async (_id, text) => {
      runs.push(text);
      return { text: upper(text), note };
    },
    copy: async (text) => {
      copied.push(text);
    },
    tell: (text) => told.push(text),
    replace: (replacements) => replaced.push(replacements),
  };
  return { io, told, replaced, copied, runs };
}

const format = (scope: string, effect: string) => ({ id: "x", label: "X", keywords: "", description: "", scope, effect }) as never;
const text = "alpha\nbeta\ngamma";

test("a format runs once per selection and replaces them together", async () => {
  const run = fixture((value) => value.toUpperCase());
  await runFormat(format("text", "replace"), { text: () => text, selections: () => [{ start: 0, end: 5 }, { start: 11, end: 16 }] }, run.io);
  assert.deepEqual(run.runs, ["alpha", "gamma"]);
  assert.deepEqual(run.replaced, [[{ start: 0, end: 5, text: "ALPHA" }, { start: 11, end: 16, text: "GAMMA" }]]);
});

test("only the ranges that changed are replaced", async () => {
  const run = fixture((value) => (value === "alpha" ? value : value.toUpperCase()));
  await runFormat(format("text", "replace"), { text: () => text, selections: () => [{ start: 0, end: 5 }, { start: 6, end: 10 }] }, run.io);
  assert.deepEqual(run.replaced, [[{ start: 6, end: 10, text: "BETA" }]]);
});

test("when nothing changes it says so and replaces nothing", async () => {
  const run = fixture((value) => value);
  await runFormat(format("text", "replace"), { text: () => text, selections: () => [{ start: 0, end: 5 }, { start: 6, end: 10 }] }, run.io);
  assert.deepEqual(run.replaced, []);
  assert.deepEqual(run.told, ["Nothing to change."]);
});

test("several carets with the text scope still format the whole page once", async () => {
  const run = fixture((value) => value.toUpperCase());
  await runFormat(format("text", "replace"), { text: () => text, selections: () => [{ start: 1, end: 1 }, { start: 8, end: 8 }] }, run.io);
  assert.deepEqual(run.runs, [text]);
  assert.deepEqual(run.replaced, [[{ start: 0, end: text.length, text: text.toUpperCase() }]]);
});

test("the caretlines scope formats the line of each caret", async () => {
  const run = fixture((value) => value.toUpperCase());
  await runFormat(format("caretlines", "replace"), { text: () => text, selections: () => [{ start: 1, end: 1 }, { start: 12, end: 12 }] }, run.io);
  assert.deepEqual(run.runs, ["alpha", "gamma"]);
});

test("an empty page is refused for replace formats", async () => {
  const run = fixture((value) => value.toUpperCase());
  await runFormat(format("text", "replace"), { text: () => "  ", selections: () => [{ start: 0, end: 0 }] }, run.io);
  assert.deepEqual(run.told, ["The page is empty. Nothing to change."]);
  assert.deepEqual(run.runs, []);
});

test("insert formats insert at every caret", async () => {
  const run = fixture(() => "2026");
  await runFormat(format("none", "insert"), { text: () => text, selections: () => [{ start: 0, end: 0 }, { start: 6, end: 6 }] }, run.io);
  assert.deepEqual(run.replaced, [[{ start: 0, end: 0, text: "2026" }, { start: 6, end: 6, text: "2026" }]]);
});

test("copy joins the results with line breaks", async () => {
  const run = fixture((value) => value.toUpperCase());
  await runFormat(format("text", "copy"), { text: () => text, selections: () => [{ start: 0, end: 5 }, { start: 11, end: 16 }] }, run.io);
  assert.deepEqual(run.copied, ["ALPHA\nGAMMA"]);
  assert.deepEqual(run.told, ["Copied."]);
});

test("report joins the notes", async () => {
  const run = fixture((value) => value, "5 letters");
  await runFormat(format("text", "report"), { text: () => text, selections: () => [{ start: 0, end: 5 }, { start: 11, end: 16 }] }, run.io);
  assert.deepEqual(run.told, ["5 letters; 5 letters"]);
});

test("a page that changed during the run is left alone", async () => {
  const run = fixture((value) => value.toUpperCase());
  let current = text;
  const io: FormatIo = {
    ...run.io,
    run: async (id, value) => {
      current = `${text}!`;
      return run.io.run(id, value);
    },
  };
  await runFormat(format("text", "replace"), { text: () => current, selections: () => [{ start: 0, end: 5 }] }, io);
  assert.deepEqual(run.replaced, []);
  assert.deepEqual(run.told, ["The page changed meanwhile. Run it again."]);
});
