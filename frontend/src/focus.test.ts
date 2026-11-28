import assert from "node:assert/strict";
import { test } from "node:test";
import { keepsStrip } from "./focus.ts";

test("full focus keeps the strip for an unsaved file, a gone file and a conflict", () => {
  assert.equal(keepsStrip({ status: "", unsaved: true, error: "" }), true);
  assert.equal(keepsStrip({ status: "gone", unsaved: false, error: "" }), true);
  assert.equal(keepsStrip({ status: "conflict", unsaved: false, error: "" }), true);
});

test("full focus keeps the strip for an error so a failure is never hidden", () => {
  assert.equal(keepsStrip({ status: "", unsaved: false, error: "Could not save." }), true);
});

test("a clean page hides the strip", () => {
  assert.equal(keepsStrip({ status: "", unsaved: false, error: "" }), false);
});
