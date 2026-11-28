import assert from "node:assert/strict";
import { test } from "node:test";
import { accessibleName, markOf, pageName } from "./marks.ts";

test("the mark follows pinned and file", () => {
  assert.equal(markOf({ pinned: false, file: "" }), "note");
  assert.equal(markOf({ pinned: true, file: "" }), "pin");
  assert.equal(markOf({ pinned: false, file: "/etc/hosts" }), "file");
  assert.equal(markOf({ pinned: true, file: "/etc/hosts" }), "pinned-file");
});

test("an empty title reads as Empty page", () => {
  assert.equal(pageName(""), "Empty page");
  assert.equal(pageName("   "), "Empty page");
  assert.equal(pageName("Tomar notas"), "Tomar notas");
});

test("the accessible name carries the title, then pinned and file when true", () => {
  assert.equal(accessibleName({ title: "Tomar notas", pinned: false, file: "" }), "Tomar notas");
  assert.equal(accessibleName({ title: "Tomar notas", pinned: true, file: "" }), "Tomar notas, pinned");
  assert.equal(accessibleName({ title: ".zshrc", pinned: false, file: "/home/user/.zshrc" }), ".zshrc, file");
  assert.equal(accessibleName({ title: ".zshrc", pinned: true, file: "/home/user/.zshrc" }), ".zshrc, pinned, file");
  assert.equal(accessibleName({ title: "", pinned: true, file: "" }), "Empty page, pinned");
});
