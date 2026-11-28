import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";

const css = readFileSync(new URL("./style.css", import.meta.url), "utf8");

function rulesMentioning(selector: string): string[] {
  return css.split("}").filter((block) => block.slice(0, block.indexOf("{")).includes(selector));
}

test("every rule that styles the single caret also styles the drawn carets", () => {
  for (const block of rulesMentioning(".caret")) {
    const head = block.slice(0, block.indexOf("{"));
    if (head.includes("#caret")) continue;
    assert.ok(head.includes(".mcaret"), head.trim());
  }
});

test("the multi layers sit inside the sheet and never take the pointer", () => {
  const layers = rulesMentioning(".mcarets,").concat(rulesMentioning(".msel,"));
  assert.ok(layers.some((block) => /pointer-events:\s*none/.test(block)));
});

test("secondary selections use the same tokens as the native selection", () => {
  assert.match(css, /\.msel-box\s*\{[^}]*background:\s*var\(--sel\)/);
  assert.match(css, /:root\[data-code="true"\] \.msel-box\s*\{[^}]*background:\s*var\(--sel-code\)/);
});

test("the textarea paints no background of its own so layers under it show", () => {
  assert.match(css, /#note\s*\{[^}]*background:\s*none/);
  assert.match(css, /\.sheet\s*\{[^}]*background:\s*var\(--bg\)/);
});
