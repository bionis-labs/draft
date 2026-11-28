import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { contrastRatio } from "./contrast.ts";
import { allLooks, applyLook, applyPageLook, cycleLook, effectiveLook, LOOKS, lookLabel, lookNotice, setCustomLooks } from "./looks.ts";

const cssOf = (name: string) => readFileSync(new URL(name, import.meta.url), "utf8");

function tokensOf(look: string): Record<string, string> {
  const block = cssOf("./looks.css")
    .split("}")
    .find((rule) => rule.includes(`[data-look="${look}"]`));
  assert.ok(block, `no tokens for ${look}`);
  const tokens: Record<string, string> = {};
  for (const match of block.matchAll(/--([a-z-]+):\s*(#[0-9a-f]{6});/g)) tokens[match[1]] = match[2];
  return tokens;
}

const textPairs: Array<[string, string]> = [
  ["head", "bg"],
  ["ink", "bg"],
  ["dim", "bg"],
  ["head", "panel"],
  ["ink", "panel"],
  ["dim", "panel"],
  ["ink", "hover"],
  ["dim", "hover"],
  ["row-ink", "row"],
  ["sel-ink", "sel"],
];

const markPairs: Array<[string, string]> = [
  ["accent", "bg"],
  ["accent", "panel"],
  ["row-ink", "panel"],
];

test("every look keeps text at 4.5:1 or better and marks at 3:1 or better", () => {
  for (const look of LOOKS) {
    const tokens = tokensOf(look);
    for (const [foreground, background] of textPairs) {
      const ratio = contrastRatio(tokens[foreground], tokens[background]);
      console.log(`${look} ${foreground} on ${background}: ${ratio.toFixed(2)}`);
      assert.ok(ratio >= 4.5, `${look} ${foreground} on ${background} is ${ratio.toFixed(2)}`);
    }
    for (const [foreground, background] of markPairs) {
      const ratio = contrastRatio(tokens[foreground], tokens[background]);
      console.log(`${look} ${foreground} on ${background}: ${ratio.toFixed(2)}`);
      assert.ok(ratio >= 3, `${look} ${foreground} on ${background} is ${ratio.toFixed(2)}`);
    }
  }
});

test("every look defines the same tokens", () => {
  const names = Object.keys(tokensOf("obsidian")).sort();
  for (const look of LOOKS) assert.deepEqual(Object.keys(tokensOf(look)).sort(), names);
});

test("no style asks for glass, blur or alpha", () => {
  for (const file of ["./looks.css", "./style.css", "./marks.css", "./fade.css"]) {
    assert.doesNotMatch(cssOf(file), /backdrop-filter|blur\(|rgba\(|hsla\(|#[0-9a-f]{8}\b|transparent/i, file);
  }
});

test("a page override wins, then the default look, then obsidian", () => {
  assert.equal(effectiveLook("cyber", "paper"), "cyber");
  assert.equal(effectiveLook("", "paper"), "paper");
  assert.equal(effectiveLook("", ""), "obsidian");
  assert.equal(effectiveLook("neon", "glass"), "obsidian");
});

test("the look cycle visits each look once and lands on the default as no override", () => {
  assert.equal(cycleLook("", "obsidian"), "cyber");
  assert.equal(cycleLook("cyber", "obsidian"), "paper");
  assert.equal(cycleLook("paper", "obsidian"), "");
  assert.equal(cycleLook("", "paper"), "obsidian");
  assert.equal(cycleLook("obsidian", "paper"), "cyber");
  assert.equal(cycleLook("cyber", "paper"), "");
  assert.equal(cycleLook("", "nonsense"), "cyber");
});

test("the look notice names the look and says whether it is the default or this page only", () => {
  assert.equal(lookNotice("", "obsidian"), "Look: Obsidian, default");
  assert.equal(lookNotice("cyber", "obsidian"), "Look: Cyber, this page only");
  assert.equal(lookNotice("obsidian", "obsidian"), "Look: Obsidian, this page only");
});

test("labels are the capitalised names", () => {
  assert.deepEqual(LOOKS.map(lookLabel), ["Paper", "Obsidian", "Cyber"]);
});

function pageMarks(look: string): Record<string, string> {
  const block = cssOf("./marks.css")
    .split("}")
    .find((rule) => rule.includes(`[data-page-look="${look}"]`) && !rule.includes(":root"));
  assert.ok(block, `no marks for ${look}`);
  const marks: Record<string, string> = {};
  for (const match of block.matchAll(/--([a-z-]+):\s*(#[0-9a-f]{6});/g)) marks[match[1]] = match[2];
  return marks;
}

test("only the paper surface picks the light marks", () => {
  const marks = cssOf("./marks.css");
  const surfaces = [...marks.matchAll(/:root\[data-look="([a-z]+)"\]/g)].map((match) => match[1]);
  assert.deepEqual(surfaces, ["paper"]);
  assert.match(marks, /:root\[data-look="paper"\] \[data-page-look\] \{\s*--mark: var\(--mark-light\);\s*--mark-now: var\(--mark-now-light\);/);
  assert.match(marks, /\[data-page-look\] \{\s*--mark: var\(--mark-dark\);\s*--mark-now: var\(--mark-now-dark\);/);
});

test("every page look's marks reach 3:1 on every surface look, bg, panel, hover and row", () => {
  for (const pageLook of LOOKS) {
    const marks = pageMarks(pageLook);
    for (const surfaceLook of LOOKS) {
      const surface = tokensOf(surfaceLook);
      const tone = surfaceLook === "paper" ? "light" : "dark";
      for (const name of ["mark", "mark-now"]) {
        const color = marks[`${name}-${tone}`];
        assert.ok(color, `${pageLook} has no ${name}-${tone}`);
        for (const background of ["bg", "panel", "hover", "row"]) {
          const ratio = contrastRatio(color, surface[background]);
          console.log(`page ${pageLook} ${name} on ${surfaceLook} ${background}: ${ratio.toFixed(2)}`);
          assert.ok(ratio >= 3, `page ${pageLook} ${name} on ${surfaceLook} ${background} is ${ratio.toFixed(2)}`);
        }
      }
    }
  }
});

test("each page look keeps its own hue family in both tones", () => {
  const hue = (hex: string): number => {
    const [r, g, b] = [1, 3, 5].map((start) => parseInt(hex.slice(start, start + 2), 16) / 255);
    const max = Math.max(r, g, b);
    const delta = max - Math.min(r, g, b);
    if (delta === 0) return 0;
    const degrees = max === r ? ((g - b) / delta) % 6 : max === g ? (b - r) / delta + 2 : (r - g) / delta + 4;
    return (degrees * 60 + 360) % 360;
  };
  const near = (a: number, b: number): boolean => Math.min(Math.abs(a - b), 360 - Math.abs(a - b)) <= 25;
  for (const look of LOOKS) {
    const accent = hue(tokensOf(look).accent);
    for (const color of Object.values(pageMarks(look))) assert.ok(near(hue(color), accent), `${look} ${color}`);
  }
});

const syntaxTokens = ["s-kw", "s-str", "s-num", "s-com", "s-fn", "s-type", "s-prop", "s-op", "s-var"];

test("every syntax token reads at 4.5:1 on its look's background", () => {
  for (const look of LOOKS) {
    const tokens = tokensOf(look);
    for (const name of syntaxTokens) {
      assert.ok(tokens[name], `${look} has no ${name}`);
      const ratio = contrastRatio(tokens[name], tokens.bg);
      console.log(`${look} ${name} on bg: ${ratio.toFixed(2)}`);
      assert.ok(ratio >= 4.5, `${look} ${name} on bg is ${ratio.toFixed(2)}`);
    }
  }
});

test("selected code stays readable: every token reaches 3.5:1 on the code selection, which still shows against the page", () => {
  for (const look of LOOKS) {
    const tokens = tokensOf(look);
    assert.ok(contrastRatio(tokens["sel-code"], tokens.bg) >= 1.25, `${look} code selection is invisible`);
    for (const name of syntaxTokens) {
      const ratio = contrastRatio(tokens[name], tokens["sel-code"]);
      assert.ok(ratio >= 3.5, `${look} ${name} on the code selection is ${ratio.toFixed(2)}`);
    }
  }
});

const dusk = { id: "dusk", name: "Solar Dusk", base: "obsidian", scheme: "dark", font: "Georgia, serif", colors: { bg: "#1c1814", accent: "#e0a458", mark: "#ffffff", head: "#f2e6d4" } };
const hush = { id: "hush", name: "Hush", base: "paper", scheme: "", font: "", colors: {} };

function fake(): { dataset: Record<string, string>; style: { props: Map<string, string>; setProperty(name: string, value: string): void; removeProperty(name: string): void } } {
  const props = new Map<string, string>();
  return { dataset: {}, style: { props, setProperty: (name, value) => void props.set(name, value), removeProperty: (name) => void props.delete(name) } };
}

test("custom looks join the list after the built-ins, are valid, and carry their own name", () => {
  setCustomLooks([dusk, hush]);
  try {
    assert.deepEqual(allLooks(), ["paper", "obsidian", "cyber", "dusk", "hush"]);
    assert.equal(lookLabel("dusk"), "Solar Dusk");
    assert.equal(effectiveLook("dusk", "obsidian"), "dusk");
    assert.equal(effectiveLook("", "hush"), "hush");
  } finally {
    setCustomLooks([]);
  }
  assert.equal(effectiveLook("dusk", "obsidian"), "obsidian");
  assert.equal(lookLabel("dusk"), "Obsidian");
});

test("the look cycle walks the custom looks too and still ends on the default", () => {
  setCustomLooks([dusk]);
  try {
    assert.equal(cycleLook("", "obsidian"), "cyber");
    assert.equal(cycleLook("cyber", "obsidian"), "dusk");
    assert.equal(cycleLook("dusk", "obsidian"), "paper");
    assert.equal(cycleLook("paper", "obsidian"), "");
    assert.equal(cycleLook("cyber", "dusk"), "");
    assert.equal(lookNotice("dusk", "obsidian"), "Look: Solar Dusk, this page only");
    assert.equal(lookNotice("", "dusk"), "Look: Solar Dusk, default");
  } finally {
    setCustomLooks([]);
  }
});

test("setting the same custom looks again reports no change", () => {
  assert.equal(setCustomLooks([dusk]), true);
  assert.equal(setCustomLooks([{ ...dusk }]), false);
  assert.equal(setCustomLooks([]), true);
});

test("a custom look is its base look plus inline tokens, and a built-in look clears them", () => {
  setCustomLooks([dusk]);
  try {
    const root = fake();
    applyLook(root as unknown as HTMLElement, "dusk");
    assert.equal(root.dataset.look, "obsidian");
    assert.equal(root.style.props.get("--bg"), "#1c1814");
    assert.equal(root.style.props.get("--accent"), "#e0a458");
    assert.equal(root.style.props.get("--note"), "Georgia, serif");
    assert.equal(root.style.props.get("color-scheme"), "dark");
    assert.equal(root.style.props.has("--mark"), false);
    applyLook(root as unknown as HTMLElement, "cyber");
    assert.equal(root.dataset.look, "cyber");
    assert.equal(root.style.props.size, 0);
  } finally {
    setCustomLooks([]);
  }
});

test("a custom page look takes its base for the marks and overrides the mark colors", () => {
  setCustomLooks([dusk, hush]);
  try {
    const mark = fake();
    applyPageLook(mark as unknown as HTMLElement, "dusk");
    assert.equal(mark.dataset.pageLook, "obsidian");
    assert.equal(mark.style.props.get("--mark-dark"), "#ffffff");
    assert.equal(mark.style.props.get("--mark-light"), "#ffffff");
    assert.equal(mark.style.props.get("--mark-now-dark"), "#f2e6d4");
    applyPageLook(mark as unknown as HTMLElement, "hush");
    assert.equal(mark.dataset.pageLook, "paper");
    assert.equal(mark.style.props.size, 0);
    applyPageLook(mark as unknown as HTMLElement, "cyber");
    assert.equal(mark.dataset.pageLook, "cyber");
  } finally {
    setCustomLooks([]);
  }
});
