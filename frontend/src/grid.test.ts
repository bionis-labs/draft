import assert from "node:assert/strict";
import { test } from "node:test";
import { columnCount, gridStep, resultText } from "./grid.ts";

test("the column count is how many cards share the first row", () => {
  assert.equal(columnCount([10, 10, 10, 150, 150]), 3);
  assert.equal(columnCount([10, 150, 290]), 1);
  assert.equal(columnCount([]), 1);
});

test("left and right move by one and stop at the ends", () => {
  assert.equal(gridStep("ArrowRight", 2, 8, 3), 3);
  assert.equal(gridStep("ArrowLeft", 3, 8, 3), 2);
  assert.equal(gridStep("ArrowLeft", 0, 8, 3), 0);
  assert.equal(gridStep("ArrowRight", 7, 8, 3), 7);
});

test("up and down move by a row and stay put at the first row", () => {
  assert.equal(gridStep("ArrowDown", 1, 8, 3), 4);
  assert.equal(gridStep("ArrowUp", 4, 8, 3), 1);
  assert.equal(gridStep("ArrowUp", 1, 8, 3), 1);
});

test("down from a column with no card below goes to the last card, and stays on the last row", () => {
  assert.equal(gridStep("ArrowDown", 4, 8, 3), 7);
  assert.equal(gridStep("ArrowDown", 6, 8, 3), 6);
  assert.equal(gridStep("ArrowDown", 7, 8, 3), 7);
});

test("home and end jump, other keys and an empty grid do nothing", () => {
  assert.equal(gridStep("Home", 5, 8, 3), 0);
  assert.equal(gridStep("End", 1, 8, 3), 7);
  assert.equal(gridStep("a", 1, 8, 3), null);
  assert.equal(gridStep("ArrowDown", 0, 0, 3), null);
});

test("one column behaves like a list", () => {
  assert.equal(gridStep("ArrowDown", 0, 3, 1), 1);
  assert.equal(gridStep("ArrowUp", 2, 3, 1), 1);
  assert.equal(gridStep("ArrowDown", 2, 3, 1), 2);
});

test("the result text reads naturally", () => {
  assert.deepEqual([0, 1, 12].map(resultText), ["No pages found", "1 page", "12 pages"]);
});
