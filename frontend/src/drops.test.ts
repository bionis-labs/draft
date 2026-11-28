import assert from "node:assert/strict";
import { test } from "node:test";
import { droppedPaths, failureMessage } from "./drops.ts";

test("a plain array of paths is taken as it is", () => {
  assert.deepEqual(droppedPaths(["/a/b.txt", "/c/d.go"]), ["/a/b.txt", "/c/d.go"]);
});

test("an array wrapped in one more array is unwrapped", () => {
  assert.deepEqual(droppedPaths([["/a/b.txt", "/c/d.go"]]), ["/a/b.txt", "/c/d.go"]);
});

test("anything that is not a list of strings gives nothing", () => {
  assert.deepEqual(droppedPaths(null), []);
  assert.deepEqual(droppedPaths(undefined), []);
  assert.deepEqual(droppedPaths("/a/b.txt"), []);
  assert.deepEqual(droppedPaths({ files: ["/a"] }), []);
  assert.deepEqual(droppedPaths([]), []);
  assert.deepEqual(droppedPaths([[]]), []);
});

test("non-string and empty entries are skipped", () => {
  assert.deepEqual(droppedPaths(["/a", 3, "", null, "/b"]), ["/a", "/b"]);
});

test("one failure keeps its own message and several are counted", () => {
  assert.equal(failureMessage([]), "");
  assert.equal(failureMessage(["The file is a folder."]), "The file is a folder.");
  assert.equal(failureMessage(["The file is a folder.", "The body is not valid UTF-8."]), "2 files could not be opened.");
  assert.equal(failureMessage(["a", "b", "c"]), "3 files could not be opened.");
});
