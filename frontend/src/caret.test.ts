import assert from "node:assert/strict";
import { test } from "node:test";
import { barFor } from "./caret.ts";

const view = { top: 0, bottom: 400 };

test("the bar spans from above the capitals to below the baseline", () => {
  const bar = barFor({ x: 30, y: 100, height: 28, baseline: 120 }, view, 16, false);
  assert.ok(Math.abs(bar.height - 16 * 1.23) < 1e-9);
  assert.ok(Math.abs(bar.y - (120 - 16 * 0.95)) < 1e-9);
  assert.equal(bar.x, 30);
  assert.equal(bar.visible, true);
});

test("code sits higher and ends nearer the baseline than prose", () => {
  const prose = barFor({ x: 0, y: 0, height: 28, baseline: 50 }, view, 14, false);
  const code = barFor({ x: 0, y: 0, height: 28, baseline: 50 }, view, 14, true);
  assert.ok(code.y + code.height < prose.y + prose.height);
});

test("the bar grows with the font", () => {
  assert.ok(barFor({ x: 0, y: 0, height: 28, baseline: 50 }, view, 20, false).height > barFor({ x: 0, y: 0, height: 28, baseline: 50 }, view, 14, false).height);
});

test("a caret scrolled out of view is not visible", () => {
  assert.equal(barFor({ x: 0, y: -40, height: 28, baseline: -20 }, view, 16, false).visible, false);
  assert.equal(barFor({ x: 0, y: 390, height: 28, baseline: 410 }, view, 16, false).visible, false);
});
