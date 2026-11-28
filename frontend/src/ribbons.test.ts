import assert from "node:assert/strict";
import { test } from "node:test";
import { labelSide, RIBBON_FULL, RIBBON_GAP, RIBBON_MIN, ribbonExtent, ribbonLayout, ribbonOverlap } from "./ribbons.ts";

const slabArea = 380 - 100;

test("up to eleven ribbons keep full width on the 380 px slab", () => {
  for (let count = 0; count <= 11; count++) {
    assert.deepEqual(ribbonLayout(count, slabArea), { width: RIBBON_FULL, pitch: RIBBON_FULL + RIBBON_GAP });
  }
});

test("the twelfth ribbon squeezes every width instead of overflowing", () => {
  const layout = ribbonLayout(12, slabArea);
  assert.ok(layout.width < RIBBON_FULL && layout.width >= RIBBON_MIN);
  assert.ok(ribbonExtent(12, layout) <= slabArea + 1e-9);
});

test("seventeen ribbons still fit without touching, at the minimum width", () => {
  const layout = ribbonLayout(17, slabArea);
  assert.ok(layout.width >= RIBBON_MIN);
  assert.equal(ribbonOverlap(layout), 0);
  assert.ok(ribbonExtent(17, layout) <= slabArea + 1e-9);
});

test("past that the ribbons overlap but stay inside the left area", () => {
  for (const count of [30, 40, 120]) {
    const layout = ribbonLayout(count, slabArea);
    assert.equal(layout.width, RIBBON_MIN);
    assert.ok(ribbonOverlap(layout) > 0);
    assert.ok(ribbonExtent(count, layout) <= slabArea + 1e-9, `${count} ribbons overflow`);
  }
});

test("a wider window keeps more ribbons at full width", () => {
  assert.deepEqual(ribbonLayout(17, 880 - 100), { width: RIBBON_FULL, pitch: RIBBON_FULL + RIBBON_GAP });
});

test("labels open toward the middle of the left area", () => {
  const layout = ribbonLayout(8, slabArea);
  assert.equal(labelSide(0, layout, slabArea), "start");
  assert.equal(labelSide(7, layout, slabArea), "end");
});

test("an empty or tiny area never produces a negative size", () => {
  assert.equal(ribbonExtent(0, ribbonLayout(0, 0)), 0);
  const layout = ribbonLayout(5, -10);
  assert.ok(layout.pitch >= 0 && layout.width > 0);
});
