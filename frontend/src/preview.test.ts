import assert from "node:assert/strict";
import { test } from "node:test";
import { bodyLines, fileName } from "./preview.ts";

test("the title line is dropped from a note's preview", () => {
  assert.deepEqual(bodyLines("Groceries\nmilk\neggs", "Groceries"), ["milk", "eggs"]);
});

test("a title that is a cut of a long first line still drops that line", () => {
  assert.deepEqual(bodyLines("A very long first line indeed\nnext", "A very long first"), ["next"]);
});

test("a preview that does not start with the title keeps every line", () => {
  assert.deepEqual(bodyLines("export PATH=1\nalias a=b", ".zshrc"), ["export PATH=1", "alias a=b"]);
});

test("blank lines and an empty title are tolerated", () => {
  assert.deepEqual(bodyLines("\n\nx\n", ""), ["x"]);
});

test("the file name is the last path segment", () => {
  assert.equal(fileName("/home/user/.zshrc"), ".zshrc");
  assert.equal(fileName("C:\\a\\b\\notes.txt"), "notes.txt");
  assert.equal(fileName("plain"), "plain");
});
