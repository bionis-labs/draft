import assert from "node:assert/strict";
import { test } from "node:test";
import { dragOffset, dragTarget, focusTarget, groupBounds, scrollTopFor, spineLayout, TICK_FULL, TICK_MIN, wheelStep } from "./spine.ts";

test("few pages sit at the full pitch and do not scroll", () => {
  assert.deepEqual(spineLayout(5, 400), { pitch: TICK_FULL, scrolls: false });
  assert.deepEqual(spineLayout(0, 400), { pitch: TICK_FULL, scrolls: false });
});

test("more pages than fit at full pitch squeeze without scrolling", () => {
  assert.deepEqual(spineLayout(20, 300), { pitch: 15, scrolls: false });
  assert.deepEqual(spineLayout(25, 300), { pitch: TICK_MIN, scrolls: false });
});

test("past the minimum pitch the column scrolls", () => {
  assert.deepEqual(spineLayout(30, 300), { pitch: TICK_MIN, scrolls: true });
  assert.deepEqual(spineLayout(40, 300), { pitch: TICK_MIN, scrolls: true });
});

test("scrolling keeps the current tick in view and does not move when it already is", () => {
  const base = { pitch: 12, height: 120, count: 40 };
  assert.equal(scrollTopFor({ ...base, index: 3, scrollTop: 0 }), 0);
  assert.equal(scrollTopFor({ ...base, index: 20, scrollTop: 0 }), 20 * 12 + 12 - 120);
  assert.equal(scrollTopFor({ ...base, index: 2, scrollTop: 200 }), 24);
  assert.equal(scrollTopFor({ ...base, index: 39, scrollTop: 0 }), 40 * 12 - 120);
});

test("a column that fits never scrolls", () => {
  assert.equal(scrollTopFor({ index: 4, pitch: 26, height: 400, scrollTop: 50, count: 5 }), 0);
});

test("the wheel flips one page per gesture and ignores tiny or rapid deltas", () => {
  assert.equal(wheelStep(40, 500), 1);
  assert.equal(wheelStep(-40, 500), -1);
  assert.equal(wheelStep(2, 500), 0);
  assert.equal(wheelStep(40, 50), 0);
});

test("arrows, home and end choose the tick to focus", () => {
  const ids = ["a", "b", "c"];
  assert.equal(focusTarget("ArrowDown", ids, "a"), "b");
  assert.equal(focusTarget("ArrowUp", ids, "a"), "a");
  assert.equal(focusTarget("ArrowDown", ids, "c"), "c");
  assert.equal(focusTarget("Home", ids, "c"), "a");
  assert.equal(focusTarget("End", ids, "a"), "c");
  assert.equal(focusTarget("x", ids, "a"), null);
  assert.equal(focusTarget("ArrowDown", [], null), null);
});

test("a drag lands on the row under the pointer, kept inside its own group", () => {
  const drag = { start: 2, first: 1, last: 4, pitch: 26 };
  assert.equal(dragTarget(0, drag), 2);
  assert.equal(dragTarget(12, drag), 2);
  assert.equal(dragTarget(14, drag), 3);
  assert.equal(dragTarget(60, drag), 4);
  assert.equal(dragTarget(500, drag), 4);
  assert.equal(dragTarget(-30, drag), 1);
  assert.equal(dragTarget(-500, drag), 1);
});

test("the rows a drag passes over step aside by one row", () => {
  const drag = { start: 2, first: 0, last: 5, pitch: 20 };
  assert.deepEqual([0, 1, 2, 3, 4, 5].map((index) => dragOffset(index, drag, 4)), [0, 0, 0, -20, -20, 0]);
  assert.deepEqual([0, 1, 2, 3, 4, 5].map((index) => dragOffset(index, drag, 0)), [20, 20, 0, 0, 0, 0]);
  assert.deepEqual([0, 1, 2, 3, 4, 5].map((index) => dragOffset(index, drag, 2)), [0, 0, 0, 0, 0, 0]);
});

test("a row's group is the run of equal pinned flags around it", () => {
  const pinned = [true, true, false, false, false];
  assert.deepEqual(groupBounds(pinned, 1), { first: 0, last: 1 });
  assert.deepEqual(groupBounds(pinned, 3), { first: 2, last: 4 });
  assert.deepEqual(groupBounds([false], 0), { first: 0, last: 0 });
});
