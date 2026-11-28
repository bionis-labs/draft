import assert from "node:assert/strict";
import { test } from "node:test";
import { CONFLICT_MESSAGE, clampSelection, decide, isConflictMessage, statusOf } from "./link.ts";

test("a linked page and a plain note need nothing", () => {
  assert.equal(decide("linked", false), "ok");
  assert.equal(decide("linked", true), "ok");
  assert.equal(decide("", false), "ok");
  assert.equal(decide("", true), "ok");
});

test("a changed file with no unsaved text reloads silently", () => {
  assert.equal(decide("changed", false), "reload");
});

test("a changed file with unsaved text is a conflict", () => {
  assert.equal(decide("changed", true), "conflict");
});

test("a gone file is gone whatever the page holds", () => {
  assert.equal(decide("gone", false), "gone");
  assert.equal(decide("gone", true), "gone");
});

test("an unknown link is treated as fine", () => {
  assert.equal(decide("weird", true), "ok");
});

test("only Go's exact conflict message counts as the conflict", () => {
  assert.equal(isConflictMessage(CONFLICT_MESSAGE), true);
  assert.equal(isConflictMessage("That page changed somewhere else."), false);
  assert.equal(isConflictMessage("The body is not valid UTF-8."), false);
});

test("the strip status is the conflict first, then a gone file, then nothing", () => {
  assert.equal(statusOf("gone", true), "conflict");
  assert.equal(statusOf("changed", true), "conflict");
  assert.equal(statusOf("gone", false), "gone");
  assert.equal(statusOf("linked", false), "");
  assert.equal(statusOf("", false), "");
});

test("a selection is clamped into the new text", () => {
  assert.deepEqual(clampSelection(5, 9, 20), { start: 5, end: 9 });
  assert.deepEqual(clampSelection(15, 30, 20), { start: 15, end: 20 });
  assert.deepEqual(clampSelection(40, 50, 20), { start: 20, end: 20 });
  assert.deepEqual(clampSelection(3, 3, 0), { start: 0, end: 0 });
  assert.deepEqual(clampSelection(-2, 4, 10), { start: 0, end: 4 });
});
