import assert from "node:assert/strict";
import { test } from "node:test";
import { lineSpan, skipsBlank, parseEffect, parseScope, planFormat, planFormats, rangeFor, replaceRange } from "./scopes.ts";

const text = "alpha\nbeta\ngamma\n";

test("unknown scopes read as text and unknown effects as replace", () => {
  assert.equal(parseScope("lines"), "lines");
  assert.equal(parseScope("caretlines"), "caretlines");
  assert.equal(parseScope("none"), "none");
  assert.equal(parseScope("weird"), "text");
  assert.equal(parseEffect("insert"), "insert");
  assert.equal(parseEffect("copy"), "copy");
  assert.equal(parseEffect("report"), "report");
  assert.equal(parseEffect("weird"), "replace");
});

test("the text scope is the selection, or the whole page when nothing is selected", () => {
  assert.deepEqual(rangeFor("text", text, { start: 2, end: 8 }), { start: 2, end: 8 });
  assert.deepEqual(rangeFor("text", text, { start: 3, end: 3 }), { start: 0, end: text.length });
});

test("the lines scope expands a selection to whole lines, or takes the whole page", () => {
  assert.deepEqual(rangeFor("lines", text, { start: 7, end: 13 }), { start: 6, end: 16 });
  assert.deepEqual(rangeFor("lines", text, { start: 3, end: 3 }), { start: 0, end: text.length });
});

test("a selection ending right after a line break does not drag in the next line", () => {
  assert.deepEqual(lineSpan(text, { start: 0, end: 6 }), { start: 0, end: 5 });
  assert.deepEqual(lineSpan(text, { start: 0, end: 7 }), { start: 0, end: 10 });
});

test("the caretlines scope is the lines the caret or selection touches", () => {
  assert.deepEqual(rangeFor("caretlines", text, { start: 8, end: 8 }), { start: 6, end: 10 });
  assert.deepEqual(rangeFor("caretlines", text, { start: 2, end: 12 }), { start: 0, end: 16 });
  assert.deepEqual(rangeFor("caretlines", "one", { start: 3, end: 3 }), { start: 0, end: 3 });
  assert.deepEqual(rangeFor("caretlines", text, { start: 17, end: 17 }), { start: 17, end: 17 });
});

test("the none scope replaces exactly the selection", () => {
  assert.deepEqual(rangeFor("none", text, { start: 4, end: 9 }), { start: 4, end: 9 });
  assert.deepEqual(rangeFor("none", text, { start: 4, end: 4 }), { start: 4, end: 4 });
});

test("a plan carries the target text and says when it is blank", () => {
  assert.deepEqual(planFormat("text", text, { start: 0, end: 5 }), { range: { start: 0, end: 5 }, target: "alpha", blank: false });
  assert.equal(planFormat("text", "  \n ", { start: 0, end: 0 }).blank, true);
  assert.equal(planFormat("text", "", { start: 0, end: 0 }).blank, true);
});

test("replacing a range returns the new text and the caret at the end of the change", () => {
  assert.deepEqual(replaceRange(text, { start: 6, end: 10 }, "BETA!"), { text: "alpha\nBETA!\ngamma\n", caret: 11 });
  assert.deepEqual(replaceRange("ab", { start: 1, end: 1 }, "XYZ"), { text: "aXYZb", caret: 4 });
  assert.deepEqual(replaceRange("abc", { start: 0, end: 3 }, ""), { text: "", caret: 0 });
});

test("only replacing whole text or lines skips a blank page", () => {
  assert.equal(skipsBlank("text", "replace"), true);
  assert.equal(skipsBlank("lines", "replace"), true);
  assert.equal(skipsBlank("lines", "copy"), false);
  assert.equal(skipsBlank("text", "report"), false);
  assert.equal(skipsBlank("caretlines", "replace"), false);
  assert.equal(skipsBlank("none", "insert"), false);
});

test("one plan per selection when several are selected", () => {
  const plans = planFormats("text", text, [{ start: 0, end: 5 }, { start: 11, end: 16 }]);
  assert.deepEqual(plans.map((plan) => plan.target), ["alpha", "gamma"]);
});

test("carets without a selection are ignored once any selection exists, for text and lines", () => {
  const selections = [{ start: 3, end: 3 }, { start: 11, end: 16 }];
  assert.deepEqual(planFormats("text", text, selections).map((plan) => plan.target), ["gamma"]);
  assert.deepEqual(planFormats("lines", text, selections).map((plan) => plan.target), ["gamma"]);
});

test("several bare carets still mean the whole page, once", () => {
  const plans = planFormats("text", text, [{ start: 1, end: 1 }, { start: 8, end: 8 }]);
  assert.equal(plans.length, 1);
  assert.deepEqual(plans[0]?.range, { start: 0, end: text.length });
  assert.equal(planFormats("lines", text, [{ start: 1, end: 1 }, { start: 8, end: 8 }]).length, 1);
});

test("the caretlines scope takes the line of every caret and merges carets on one line", () => {
  const plans = planFormats("caretlines", text, [{ start: 1, end: 1 }, { start: 3, end: 3 }, { start: 8, end: 8 }]);
  assert.deepEqual(plans.map((plan) => plan.target), ["alpha", "beta"]);
});

test("overlapping line spans merge into one", () => {
  const plans = planFormats("lines", text, [{ start: 2, end: 8 }, { start: 7, end: 12 }]);
  assert.deepEqual(plans.map((plan) => plan.target), ["alpha\nbeta\ngamma"]);
});

test("the none scope keeps every caret and selection as it is, in order", () => {
  const plans = planFormats("none", text, [{ start: 8, end: 8 }, { start: 1, end: 3 }]);
  assert.deepEqual(plans.map((plan) => plan.range), [{ start: 1, end: 3 }, { start: 8, end: 8 }]);
});

test("a single caret plans exactly what planFormat does", () => {
  for (const scope of ["text", "lines", "caretlines", "none"] as const) {
    const selection = { start: 7, end: 13 };
    assert.deepEqual(planFormats(scope, text, [selection]), [planFormat(scope, text, selection)]);
  }
});
