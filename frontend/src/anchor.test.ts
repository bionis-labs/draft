import assert from "node:assert/strict";
import { test } from "node:test";
import { placePalette, type Viewport } from "./anchor.ts";

const slab: Viewport = { width: 380, height: 600 };
const float: Viewport = { width: 768, height: 648 };
const tiny: Viewport = { width: 300, height: 260 };

test("the palette is centered across and sits a bit above the middle", () => {
  const placed = placePalette(float);
  assert.equal(placed.width, 340);
  assert.equal(placed.left, (float.width - placed.width) / 2);
  assert.equal(placed.top, 104);
});

test("it opens at the same place whatever the page holds", () => {
  assert.deepEqual(placePalette(slab), placePalette({ ...slab }));
  assert.equal(placePalette(slab).top, 96);
  assert.equal(placePalette(slab).left, 20);
});

test("it never grows past the window and keeps its margins", () => {
  for (const viewport of [slab, float, tiny]) {
    const placed = placePalette(viewport);
    assert.ok(placed.left >= 12);
    assert.ok(placed.left + placed.width <= viewport.width - 12);
    assert.ok(placed.top >= 12);
    assert.ok(placed.top + placed.maxHeight <= viewport.height - 12 || placed.maxHeight === 160);
  }
});
