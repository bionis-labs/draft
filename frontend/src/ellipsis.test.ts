import assert from "node:assert/strict";
import { test } from "node:test";
import { splitPath, TAIL_MAX, TAIL_MIN } from "./ellipsis.ts";

test("a short path is all tail", () => {
  assert.deepEqual(splitPath("/etc/hosts"), { head: "", tail: "/etc/hosts" });
});

test("the file name and a little of its folder always stay visible", () => {
  const { head, tail } = splitPath("/home/user/Development/bionis-labs/draft/.zshrc");
  assert.equal(head + tail, "/home/user/Development/bionis-labs/draft/.zshrc");
  assert.equal(tail.length, TAIL_MIN);
  assert.ok(tail.endsWith(".zshrc"));
  assert.ok(head.startsWith("/home/user"));
});

test("a long file name keeps its whole name when it fits the tail", () => {
  const { tail } = splitPath("/a/b/c/d/e/quarterly-planning-notes.md");
  assert.equal(tail, "quarterly-planning-notes.md");
});

test("a very long file name keeps only the last characters", () => {
  const name = "x".repeat(60) + ".go";
  const { head, tail } = splitPath(`/srv/${name}`);
  assert.equal(tail.length, TAIL_MAX);
  assert.ok(tail.endsWith(".go"));
  assert.equal(head + tail, `/srv/${name}`);
});

test("windows separators count too", () => {
  const { tail } = splitPath("C:\\Users\\user\\Documents\\work\\notes\\readme.txt");
  assert.ok(tail.endsWith("readme.txt"));
});

test("the start of the path is kept for any path", () => {
  const path = "/home/user/some/very/deep/folder/structure/that/goes/on/config.yaml";
  const { head, tail } = splitPath(path);
  assert.equal(head + tail, path);
  assert.ok(head.startsWith("/home/user"));
});
