import assert from "node:assert/strict";
import { test } from "node:test";
import { moveOptions, neighbour, successor } from "./pagelist.ts";

const ids = ["a", "b", "c"];

test("next and previous move one page and stop at the ends", () => {
  assert.equal(neighbour(ids, "b", 1), "c");
  assert.equal(neighbour(ids, "b", -1), "a");
  assert.equal(neighbour(ids, "c", 1), "c");
  assert.equal(neighbour(ids, "a", -1), "a");
});

test("with no current page next is the first and previous is the last", () => {
  assert.equal(neighbour(ids, null, 1), "a");
  assert.equal(neighbour(ids, null, -1), "c");
  assert.equal(neighbour(ids, "gone", 1), "a");
});

test("an empty list has no neighbour", () => {
  assert.equal(neighbour([], null, 1), null);
});

test("after removing a page the one that took its place is chosen", () => {
  assert.equal(successor(ids, "a"), "b");
  assert.equal(successor(ids, "b"), "c");
  assert.equal(successor(ids, "c"), "b");
  assert.equal(successor(["a"], "a"), null);
});

const mixed = [
  { id: "p1", pinned: true },
  { id: "p2", pinned: true },
  { id: "n1", pinned: false },
  { id: "n2", pinned: false },
  { id: "n3", pinned: false },
];

test("a page in the middle of its group can move both ways", () => {
  assert.deepEqual(moveOptions(mixed, "n2"), { earlier: true, later: true });
});

test("the first page of a group cannot move earlier and the last cannot move later", () => {
  assert.deepEqual(moveOptions(mixed, "p1"), { earlier: false, later: true });
  assert.deepEqual(moveOptions(mixed, "p2"), { earlier: true, later: false });
  assert.deepEqual(moveOptions(mixed, "n1"), { earlier: false, later: true });
  assert.deepEqual(moveOptions(mixed, "n3"), { earlier: true, later: false });
});

test("the first unpinned page does not move earlier into the pinned group", () => {
  assert.equal(moveOptions(mixed, "n1").earlier, false);
});

test("a lone page, an unknown page or no page cannot move", () => {
  assert.deepEqual(moveOptions([{ id: "a", pinned: false }], "a"), { earlier: false, later: false });
  assert.deepEqual(moveOptions(mixed, "gone"), { earlier: false, later: false });
  assert.deepEqual(moveOptions(mixed, null), { earlier: false, later: false });
  assert.deepEqual(moveOptions([], "a"), { earlier: false, later: false });
});

test("a pinned group of one cannot move even with unpinned pages after it", () => {
  assert.deepEqual(moveOptions([{ id: "p", pinned: true }, { id: "n", pinned: false }], "p"), { earlier: false, later: false });
});
