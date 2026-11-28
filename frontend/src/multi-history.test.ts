import assert from "node:assert/strict";
import { test } from "node:test";
import { cursor, normalize, single } from "./multi-engine.ts";
import { History, type StepKind } from "./multi-history.ts";

const one = single(cursor(0));
const three = normalize([cursor(1), cursor(3), cursor(5)], 0);

function step(history: History, before: string, after: string, time: number, kind: StepKind = "type"): void {
  history.record({ kind, time, beforeValue: before, afterValue: after, before: three, after: one });
}

test("typing within half a second joins into one undo group", () => {
  const history = new History();
  step(history, "", "a", 0);
  step(history, "a", "ab", 100);
  step(history, "ab", "abc", 200);
  assert.deepEqual(history.replay(false, "abc"), { goal: "", selection: three });
});

test("a pause splits the groups", () => {
  const history = new History();
  step(history, "", "a", 0);
  step(history, "a", "ab", 900);
  assert.equal(history.replay(false, "ab")?.goal, "a");
  assert.equal(history.replay(false, "a")?.goal, "");
});

test("other edits never join, even right after typing", () => {
  const history = new History();
  step(history, "", "a", 0);
  step(history, "a", "", 10, "other");
  assert.equal(history.replay(false, "")?.goal, "a");
});

test("a foreign edit in between refuses the replay", () => {
  const history = new History();
  step(history, "", "a", 0);
  assert.equal(history.replay(false, "a!"), null);
  assert.equal(history.replay(true, "a"), null);
});

test("redo returns the value after the group, undo the value before it", () => {
  const history = new History();
  step(history, "", "a", 0);
  step(history, "a", "ab", 10);
  history.replay(false, "ab");
  assert.deepEqual(history.replay(true, ""), { goal: "ab", selection: one });
});

test("recording after an undo drops the redo tail", () => {
  const history = new History();
  step(history, "", "a", 0);
  step(history, "a", "ab", 1000);
  history.replay(false, "ab");
  step(history, "a", "ax", 5000);
  assert.equal(history.replay(true, "ax"), null);
  assert.equal(history.replay(false, "ax")?.goal, "a");
});

test("only the last hundred steps are kept", () => {
  const history = new History();
  for (let index = 0; index < 150; index += 1) step(history, String(index), String(index + 1), index * 1000, "other");
  let undone = 0;
  for (let value = 150; history.replay(false, String(value)) !== null; value -= 1) undone += 1;
  assert.equal(undone, 100);
});

test("an empty history says so", () => {
  const history = new History();
  assert.equal(history.isEmpty(), true);
  step(history, "", "a", 0);
  assert.equal(history.isEmpty(), false);
});

test("clearing forgets every step", () => {
  const history = new History();
  step(history, "", "a", 0);
  history.clear();
  assert.equal(history.isEmpty(), true);
  assert.equal(history.replay(false, "a"), null);
});
