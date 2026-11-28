import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { DURATION, GLIDE, reversed, riseIn, sinkOut, turnDirection, turnIn, turnOut } from "./motion.ts";

const ids = ["a", "b", "c", "d"];

test("turning to a later page slides forward and to an earlier one slides back", () => {
  assert.equal(turnDirection(ids, "b", "c"), 1);
  assert.equal(turnDirection(ids, "c", "a"), -1);
  assert.equal(turnDirection(ids, "a", "d"), 1);
});

test("with no page before, or a removed one, the turn goes forward", () => {
  assert.equal(turnDirection(ids, null, "c"), 1);
  assert.equal(turnDirection(ids, "gone", "a"), 1);
});

test("the incoming text starts on the side it came from and the outgoing leaves the other way", () => {
  assert.equal(turnIn(1)[0].transform, "translateX(18px)");
  assert.equal(turnIn(-1)[0].transform, "translateX(-18px)");
  assert.equal(turnOut(1)[1].transform, "translateX(-18px)");
  assert.equal(turnOut(-1)[1].transform, "translateX(18px)");
});

test("destroy is the inverse of rise", () => {
  assert.deepEqual(sinkOut, reversed(riseIn));
  assert.equal(riseIn[0].transform, "translateY(14px)");
  assert.equal(sinkOut[1].transform, "translateY(14px)");
});

test("the picked timings and curve", () => {
  assert.deepEqual(DURATION, { turn: 120, rise: 160, sink: 160, settle: 160, summon: 160 });
  assert.equal(GLIDE, "cubic-bezier(0.65, 0, 0.35, 1)");
});

test("every animated selector is switched off under reduced motion", () => {
  const files = ["./style.css", "./fade.css"].map((name) => readFileSync(new URL(name, import.meta.url), "utf8"));
  const pattern = /@media \(prefers-reduced-motion: reduce\) \{([\s\S]*?)\n\}\n/;
  const reducedBlocks = files.map((css) => pattern.exec(css)?.[1] ?? "");
  assert.ok(reducedBlocks.every((block) => block !== ""), "a file has no reduced motion block");
  const reduced = reducedBlocks.join("\n");
  const animated: string[] = [];
  for (const css of files) {
    const rest = css.replace(pattern, "").replace(/@keyframes[^{]+\{(?:[^{}]*\{[^{}]*\})*\s*\}/g, "");
    for (const rule of rest.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
      if (!/(^|[\s;])(transition|animation):(?!\s*none)/.test(rule[2])) continue;
      for (const selector of rule[1].split(",")) animated.push(selector.trim());
    }
  }
  assert.ok(animated.length > 5);
  for (const selector of animated) assert.ok(reduced.includes(selector), `${selector} still animates`);
});

test("look fades only exist once the page has been shown", () => {
  const fade = readFileSync(new URL("./fade.css", import.meta.url), "utf8");
  const rest = fade.replace(/@media[\s\S]*$/, "");
  for (const rule of rest.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    if (/transition:/.test(rule[2])) assert.match(rule[1].trim(), /^:root\[data-fade\]/);
  }
});
