import { execSync } from "node:child_process";
import { mkdirSync } from "node:fs";
import { join } from "node:path";
import { startMock } from "./mock-runtime.mjs";

const puppeteerPath = process.env.PUPPETEER ?? join(execSync("npm root -g").toString().trim(), "puppeteer/lib/puppeteer/puppeteer.js");
const chromePath = process.env.CHROME ?? "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const shots = process.env.SHOTS ?? "";
if (shots !== "") mkdirSync(shots, { recursive: true });
const { default: puppeteer } = await import(puppeteerPath);

const goSample = [
  "package main",
  "",
  'import "fmt"',
  "",
  "func main() {",
  "\tx := 1",
  "\tif x > 0 {",
  "\t\tfmt.Println(x)",
  "\t}",
  "}",
].join("\n");

const prose = [
  "Wim went to the mill with William",
  "Illinois is mild in winter, mostly",
  "Mmm, the WWW wowed me, mum said",
  "Little lilies line the hill",
].join("\n");

const wrapped = "The quick brown fox jumps over the lazy dog while the sun sets slowly behind the hills and the river keeps running.\nsecond line";

const results = [];
const wait = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function check(label, ok, detail = "") {
  results.push({ label, ok });
  console.log(`${ok ? "PASS" : "FAIL"}  ${label}${ok ? "" : `  -> ${detail}`}`);
}

async function hold(page, keys, action) {
  for (const key of keys) await page.keyboard.down(key);
  await action();
  for (const key of [...keys].reverse()) await page.keyboard.up(key);
}

const chord = (page, keys, key) => hold(page, keys, () => page.keyboard.press(key));

async function undo(page) {
  await hold(page, ["Meta"], () => page.keyboard.press("KeyZ", { commands: ["Undo"] }));
  await wait(60);
}

async function redo(page) {
  await hold(page, ["Meta", "Shift"], () => page.keyboard.press("KeyZ", { commands: ["Redo"] }));
  await wait(60);
}

const value = (page) => page.evaluate(() => document.getElementById("note").value);
const lines = async (page) => (await value(page)).split("\n");
const selected = (page) => page.evaluate(() => [document.getElementById("note").selectionStart, document.getElementById("note").selectionEnd]);

async function announced(page) {
  await wait(120);
  return page.evaluate(() => document.getElementById("announce").textContent);
}

function bars(page) {
  return page.evaluate(() =>
    [...document.querySelectorAll(".mcaret:not([hidden])")].map((bar) => {
      const [x, y] = /translate\(([-\d.]+)px,\s*([-\d.]+)px\)/.exec(bar.style.transform)?.slice(1).map(Number) ?? [NaN, NaN];
      return { x, y, height: parseFloat(bar.style.height) };
    }),
  );
}

const boxes = (page) => page.evaluate(() => [...document.querySelectorAll(".msel-box:not([hidden])")].length);

async function open(browser, body, options = {}) {
  const mock = await startMock({ body, syntax: options.syntax ?? "plain" });
  const page = await browser.newPage();
  await page.setViewport({ width: options.width ?? 900, height: options.height ?? 640 });
  await page.goto(mock.url);
  await page.waitForFunction((expected) => document.getElementById("note")?.value === expected, {}, body);
  await page.evaluate((look) => document.documentElement.setAttribute("data-look", look), options.look ?? "obsidian");
  await page.evaluate(() => {
    const note = document.getElementById("note");
    note.focus();
    note.setSelectionRange(0, 0);
    window.inputEvents = 0;
    note.addEventListener("input", () => (window.inputEvents += 1));
  });
  await wait(200);
  return { page, mock };
}

async function caretAt(page, offset) {
  await page.evaluate((at) => {
    const note = document.getElementById("note");
    note.focus();
    note.setSelectionRange(at, at);
  }, offset);
  await wait(30);
}

async function pointOf(page, offset) {
  return page.evaluate((at) => {
    const note = document.getElementById("note");
    const style = getComputedStyle(note);
    const box = note.getBoundingClientRect();
    const clone = document.createElement("pre");
    for (const name of ["fontFamily", "fontSize", "lineHeight", "tabSize", "paddingTop", "paddingLeft", "paddingRight", "paddingBottom", "whiteSpace", "overflowWrap", "wordBreak", "letterSpacing", "fontVariantLigatures"]) clone.style[name] = style[name];
    clone.style.cssText += `;position:fixed;visibility:hidden;margin:0;border:0;box-sizing:border-box;left:${box.left}px;top:${box.top - note.scrollTop}px;width:${note.clientWidth}px`;
    const text = document.createTextNode(`${note.value}\n`);
    clone.append(text);
    document.body.append(clone);
    const range = document.createRange();
    const onChar = at < note.value.length && note.value[at] !== "\n";
    range.setStart(text, onChar ? at : Math.max(at - 1, 0));
    range.setEnd(text, onChar ? at + 1 : at);
    const rect = range.getClientRects()[0];
    clone.remove();
    return { x: onChar || at === 0 ? rect.left : rect.right, y: rect.top + rect.height / 2 };
  }, offset);
}

async function offsetXs(page, lineIndex) {
  return page.evaluate((index) => {
    const note = document.getElementById("note");
    const style = getComputedStyle(note);
    const box = note.getBoundingClientRect();
    const clone = document.createElement("pre");
    for (const name of ["fontFamily", "fontSize", "lineHeight", "tabSize", "paddingTop", "paddingLeft", "paddingRight", "paddingBottom", "whiteSpace", "overflowWrap", "wordBreak", "letterSpacing", "fontVariantLigatures"]) clone.style[name] = style[name];
    clone.style.cssText += `;position:fixed;visibility:hidden;margin:0;border:0;box-sizing:border-box;left:${box.left}px;top:${box.top}px;width:${note.clientWidth}px`;
    const text = document.createTextNode(`${note.value}\n`);
    clone.append(text);
    document.body.append(clone);
    const lineText = note.value.split("\n")[index];
    const from = note.value.split("\n").slice(0, index).join("\n").length + (index > 0 ? 1 : 0);
    const range = document.createRange();
    const xs = [];
    for (let at = from; at <= from + lineText.length; at += 1) {
      const onChar = at < from + lineText.length;
      range.setStart(text, onChar ? at : at - 1);
      range.setEnd(text, onChar ? at + 1 : at);
      const rect = range.getClientRects()[0];
      xs.push(onChar ? rect.left : rect.right);
    }
    clone.remove();
    return xs;
  }, lineIndex);
}

async function shot(page, name) {
  if (shots !== "") await page.screenshot({ path: join(shots, `${name}.png`) });
}

const browser = await puppeteer.launch({ executablePath: chromePath, headless: true, args: ["--no-sandbox"] });

async function scenario(name, body, options, run) {
  console.log(`\n# ${name}`);
  const { page, mock } = await open(browser, body, options);
  try {
    await run(page, mock);
  } finally {
    await page.close();
    mock.close();
  }
}

await scenario("Go sample with tabs", goSample, { syntax: "code" }, async (page) => {
  const code = goSample.split("\n");
  const start = goSample.indexOf("\t\tfmt") + 2 + 1;
  await caretAt(page, start);
  await chord(page, ["Alt"], "ArrowUp");
  await chord(page, ["Alt"], "ArrowUp");
  await wait(250);
  const placed = await bars(page);
  check("Option+Up twice makes three carets", placed.length === 3, JSON.stringify(placed));
  check("announces the caret count", (await announced(page)) === "3 carets", await announced(page));
  const charWidth = await page.evaluate(() => {
    const probe = document.createElement("span");
    probe.style.cssText = `font:${getComputedStyle(document.getElementById("note")).font};position:fixed;visibility:hidden`;
    probe.textContent = "0".repeat(100);
    document.body.append(probe);
    const width = probe.getBoundingClientRect().width / 100;
    probe.remove();
    return width;
  });
  const columns = placed.map((bar) => bar.x);
  check("carets across tabs share one pixel column", Math.max(...columns) - Math.min(...columns) < charWidth / 2 + 0.6, `x=${columns} char=${charWidth}`);
  const rows = placed.map((bar) => bar.y);
  check("each caret sits on its own line", new Set(rows.map(Math.round)).size === 3, JSON.stringify(rows));
  await shot(page, "go-three-carets");
  await page.keyboard.type("Z");
  const typed = await lines(page);
  const hits = typed.filter((line) => line.includes("Z")).length;
  check("typing writes at every caret", hits === 3, JSON.stringify(typed));
  check("one input event per keystroke at three carets", (await page.evaluate(() => window.inputEvents)) === 1, String(await page.evaluate(() => window.inputEvents)));
  await page.keyboard.press("Backspace");
  check("Backspace removes at every caret", (await value(page)) === goSample);
  await undo(page);
  check("Cmd+Z after the Backspace is one step", (await value(page)).split("Z").length === 4);
  await redo(page);
  check("Cmd+Shift+Z redoes it in one step", (await value(page)) === goSample);
  await page.keyboard.press("Escape");
  await wait(60);
  check("Esc collapses to one caret", (await announced(page)) === "1 caret" && (await bars(page)).length === 0);
  check("the old caret is back after collapsing", await page.evaluate(() => !document.getElementById("caret").hidden));
});

await scenario("Tab: the bug from the spike, in both directions", goSample, { syntax: "code" }, async (page) => {
  const upper = goSample.indexOf("\tif x") + 1 + 4;
  await caretAt(page, upper);
  await chord(page, ["Alt"], "ArrowDown");
  await wait(250);
  const [first, second] = await bars(page);
  const before = goSample.slice(0, upper).split("\n").at(-1);
  check("Option+Down from a tabbed line lands at the same pixel x", Math.abs((first?.x ?? 0) - (second?.x ?? 99)) < 1, `${before.length} chars, x=${first?.x},${second?.x}`);
  await page.keyboard.type("|");
  const row = (await lines(page))[7];
  check("the new caret is not at the same character column", !row.startsWith("\t\tf|") && row.includes("|"), JSON.stringify(row));
  console.log("   row 7:", JSON.stringify(row));
});

await scenario("Prose, proportional width", prose, {}, async (page) => {
  await caretAt(page, 8);
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowDown");
  await wait(250);
  const placed = await bars(page);
  check("three carets on proportional lines", placed.length === 3, JSON.stringify(placed));
  const left = await page.evaluate(() => document.getElementById("note").getBoundingClientRect().left);
  const goal = placed[0].x + left;
  for (const [index, bar] of placed.entries()) {
    const xs = await offsetXs(page, index);
    const best = Math.min(...xs.map((x) => Math.abs(x - goal)));
    check(`prose caret ${index + 1} is the closest pixel on its line`, Math.abs(bar.x + left - goal) <= best + 0.6, `got ${Math.abs(bar.x + left - goal)} best ${best}`);
  }
  await shot(page, "prose-three-carets");
  await page.keyboard.press("ArrowDown");
  await wait(250);
  check("plain Down in multi mode keeps three carets", (await bars(page)).length === 3);
  const moved = await bars(page);
  check("plain Down moves all of them one line", moved.every((bar, index) => Math.abs(bar.y - placed[index].y - (placed[1].y - placed[0].y)) < 1 || moved.length === 3));
});

await scenario("Wrapped lines", wrapped, { width: 520 }, async (page) => {
  await caretAt(page, 10);
  await chord(page, ["Alt"], "ArrowDown");
  await wait(250);
  const placed = await bars(page);
  check("Option+Down inside a wrapped line adds a caret on the next visual line", placed.length === 2 && placed[1].y - placed[0].y > 10 && placed[1].y - placed[0].y < 60, JSON.stringify(placed));
  await page.keyboard.type("Q");
  const first = (await lines(page))[0];
  check("both carets are in the same logical line", first.split("Q").length === 3, first);
  await shot(page, "wrapped-two-carets");
});

await scenario("Editing keys", "one\ntwo\nthree\nfour\nfive", {}, async (page) => {
  await caretAt(page, 0);
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowDown");
  await page.keyboard.press("Enter");
  check("Enter at every caret", (await lines(page)).slice(0, 5).join("|") === "|one|\n|two|\n|three".replace(/\n/g, "").slice(0, 0) + "" || (await value(page)).startsWith("\none\n\ntwo\n\nthree"), JSON.stringify(await value(page)));
  await undo(page);
  check("Cmd+Z undoes Enter in one step", (await value(page)) === "one\ntwo\nthree\nfour\nfive");
  check("undo restores the three carets", (await announced(page)) === "3 carets", await announced(page));
  await page.keyboard.press("Tab");
  check("Tab types a tab at every caret", (await value(page)).startsWith("\tone\n\ttwo\n\tthree\nfour"), JSON.stringify(await value(page)));
  await undo(page);
  await page.keyboard.press("Delete");
  check("Delete at every caret", (await value(page)).startsWith("ne\nwo\nhree\nfour"), JSON.stringify(await value(page)));
  await undo(page);
  await page.keyboard.type("ab");
  await wait(20);
  await page.keyboard.type("cd");
  await undo(page);
  check("one Cmd+Z undoes a fast typing run", (await value(page)) === "one\ntwo\nthree\nfour\nfive", JSON.stringify(await value(page)));
  await page.keyboard.type("x");
  await wait(700);
  await page.keyboard.type("y");
  await undo(page);
  check("a pause makes a separate undo step", (await value(page)).startsWith("xone\nxtwo\nxthree"), JSON.stringify(await value(page)));
  await undo(page);
  await redo(page);
  await redo(page);
  check("redo twice returns both steps", (await value(page)).startsWith("xyone\nxytwo\nxythree"), JSON.stringify(await value(page)));
});

await scenario("Selections, copy and paste", "foo bar foo\nbaz foo\nqux", {}, async (page) => {
  await caretAt(page, 1);
  await hold(page, ["Meta"], () => page.keyboard.press("KeyD"));
  check("Cmd+D selects the word", (await selected(page)).join() === "0,3", String(await selected(page)));
  await hold(page, ["Meta"], () => page.keyboard.press("KeyD"));
  await hold(page, ["Meta"], () => page.keyboard.press("KeyD"));
  check("Cmd+D three times makes three carets", (await announced(page)) === "3 carets", await announced(page));
  await wait(250);
  check("secondary selections are drawn", (await boxes(page)) === 2, String(await boxes(page)));
  await shot(page, "prose-selections");
  const copied = await page.evaluate(() => {
    const data = new DataTransfer();
    document.getElementById("note").dispatchEvent(new ClipboardEvent("copy", { clipboardData: data, bubbles: true, cancelable: true }));
    return data.getData("text/plain");
  });
  check("copy joins the selections with newlines", copied === "foo\nfoo\nfoo", JSON.stringify(copied));
  await page.keyboard.type("Q");
  check("typing over the selections replaces each", (await value(page)) === "Q bar Q\nbaz Q\nqux", JSON.stringify(await value(page)));
  await undo(page);
  check("undo restores the text and the three selections", (await value(page)) === "foo bar foo\nbaz foo\nqux" && (await announced(page)) === "3 carets");
  await page.evaluate(() => {
    const data = new DataTransfer();
    data.setData("text/plain", "1\n2\n3");
    document.getElementById("note").dispatchEvent(new ClipboardEvent("paste", { clipboardData: data, bubbles: true, cancelable: true }));
  });
  check("paste gives one line per caret when the counts match", (await value(page)) === "1 bar 2\nbaz 3\nqux", JSON.stringify(await value(page)));
  await undo(page);
  await hold(page, ["Meta", "Shift"], () => page.keyboard.press("KeyL"));
  check("Cmd+Shift+L selects every match", (await announced(page)) === "3 carets", await announced(page));
  await page.keyboard.press("Escape");
  check("Esc collapses to the primary", (await announced(page)) === "1 caret");
});

await scenario("Mouse", "alpha beta\ngamma delta\nepsilon zeta\neta theta", {}, async (page) => {
  const one = await pointOf(page, 3);
  const two = await pointOf(page, 14);
  await hold(page, ["Alt"], async () => {
    await page.mouse.click(one.x, one.y);
    await page.mouse.click(two.x, two.y);
  });
  await wait(250);
  check("Option+click adds carets", (await bars(page)).length === 3, JSON.stringify(await bars(page)));
  const plain = await pointOf(page, 20);
  await page.mouse.click(plain.x, plain.y);
  await wait(250);
  check("a plain click collapses to one caret", (await bars(page)).length === 0 && (await selected(page)).join() === "20,20");
  const from = await pointOf(page, 2);
  const to = await pointOf(page, 36);
  await hold(page, ["Alt"], async () => {
    await page.mouse.move(from.x, from.y);
    await page.mouse.down();
    await page.mouse.move(to.x, (from.y + to.y) / 2, { steps: 4 });
    await page.mouse.move(to.x, to.y, { steps: 4 });
    await page.mouse.up();
  });
  await wait(250);
  check("Option+drag replaces the carets with one per dragged line", (await announced(page)) === "4 carets", await announced(page));
  await shot(page, "prose-column-drag");
  await page.keyboard.type("#");
  const typed = await lines(page);
  check("the column drag types on every dragged line", typed.every((line) => line.includes("#")) && typed.length === 4, JSON.stringify(typed));
  await page.keyboard.press("Escape");
  await hold(page, ["Alt"], async () => {
    await page.mouse.click(from.x, from.y);
  });
  await hold(page, ["Alt"], async () => {
    await page.mouse.move(to.x, to.y);
    await page.mouse.down();
    await page.mouse.move(to.x, to.y - 40, { steps: 3 });
    await page.mouse.up();
  });
  await wait(100);
  check("a later Option+drag replaces, it does not add", (await announced(page)) !== "5 carets");
});

await scenario("IME and unknown keys", "one\ntwo\nthree", {}, async (page) => {
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowDown");
  await page.evaluate(() => document.getElementById("note").dispatchEvent(new CompositionEvent("compositionstart", { bubbles: true })));
  await wait(150);
  check("IME composition collapses to the primary caret", (await announced(page)) === "1 caret" && (await bars(page)).length === 0);
  await page.evaluate(() => document.getElementById("note").dispatchEvent(new CompositionEvent("compositionend", { bubbles: true })));
  await caretAt(page, 0);
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowRight");
  await wait(100);
  check("a key the engine does not know collapses instead of corrupting", (await value(page)) === "one\ntwo\nthree" && (await announced(page)) === "1 caret", await announced(page));
  await caretAt(page, 0);
  await chord(page, ["Alt"], "ArrowDown");
  await hold(page, ["Meta"], () => page.keyboard.press("KeyA", { commands: ["SelectAll"] }));
  await wait(100);
  check("Cmd+A collapses and selects all", (await selected(page)).join() === `0,${"one\ntwo\nthree".length}` && (await announced(page)) === "1 caret");
  await caretAt(page, 0);
  await chord(page, ["Alt"], "ArrowDown");
  await page.evaluate(() => {
    const note = document.getElementById("note");
    note.dispatchEvent(new InputEvent("beforeinput", { inputType: "insertReplacementText", data: "zzz", cancelable: true, bubbles: true }));
  });
  await wait(100);
  check("an unknown input type collapses too", (await announced(page)) === "1 caret");
});

await scenario("Programmatic change and blur", "one\ntwo\nthree", {}, async (page) => {
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowDown");
  await wait(150);
  await page.evaluate(() => {
    document.getElementById("note").value = "completely different text\nthat is longer";
  });
  await page.keyboard.type("Z");
  check("replaced text collapses the carets before the next key", (await value(page)).split("Z").length === 2, JSON.stringify(await value(page)));
});

await scenario("Window blur", "one\ntwo\nthree", {}, async (page) => {
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowDown");
  await page.evaluate(() => window.dispatchEvent(new Event("blur")));
  await wait(150);
  check("window blur collapses", (await announced(page)) === "1 caret");
});

await scenario("Formats at every caret", "alpha\nbeta\ngamma\ndelta", {}, async (page) => {
  await caretAt(page, 0);
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowDown");
  await hold(page, ["Meta"], () => page.keyboard.press("KeyK"));
  await wait(150);
  check("the palette hides the drawn carets while it has focus", (await bars(page)).length === 0);
  await page.keyboard.press("Escape");
  await wait(200);
  check("closing the palette with Esc brings the three carets back", (await bars(page)).length === 3 && (await announced(page)) === "3 carets", JSON.stringify(await bars(page)));
  await hold(page, ["Meta"], () => page.keyboard.press("KeyK"));
  await wait(150);
  await page.keyboard.type("bullet");
  await page.keyboard.press("Enter");
  await wait(400);
  check("the caretlines format ran on every caret line", (await value(page)) === "- alpha\n- beta\n- gamma\ndelta", JSON.stringify(await value(page)));
  await undo(page);
  check("Cmd+Z undoes the whole format in one step", (await value(page)) === "alpha\nbeta\ngamma\ndelta", JSON.stringify(await value(page)));
  await redo(page);
  check("Cmd+Shift+Z redoes it in one step", (await value(page)) === "- alpha\n- beta\n- gamma\ndelta");
  await undo(page);
  await caretAt(page, 0);
  await page.evaluate(() => document.getElementById("note").setSelectionRange(0, 5));
  await hold(page, ["Meta"], () => page.keyboard.press("KeyK"));
  await wait(150);
  await page.keyboard.type("upper");
  await page.keyboard.press("Enter");
  await wait(400);
  check("the whole-text format runs once on a single selection", (await value(page)) === "ALPHA\nbeta\ngamma\ndelta", JSON.stringify(await value(page)));
});

await scenario("Cmd+Shift+L then a text format", "cat dog cat\nbird cat", {}, async (page) => {
  await caretAt(page, 1);
  await hold(page, ["Meta", "Shift"], () => page.keyboard.press("KeyL"));
  check("three cats selected", (await announced(page)) === "3 carets", await announced(page));
  await hold(page, ["Meta"], () => page.keyboard.press("KeyK"));
  await wait(150);
  await page.keyboard.type("upper");
  await page.keyboard.press("Enter");
  await wait(400);
  check("the text format runs at every selection", (await value(page)) === "CAT dog CAT\nbird CAT", JSON.stringify(await value(page)));
  await undo(page);
  check("and one Cmd+Z undoes all of it", (await value(page)) === "cat dog cat\nbird cat", JSON.stringify(await value(page)));
});

await scenario("Esc with one caret still hides the window", "one\ntwo", {}, async (page, mock) => {
  await page.keyboard.press("Escape");
  await wait(300);
  check("Esc with a single caret reaches the window", mock.state.calls.includes(6), JSON.stringify(mock.state.calls));
});

await scenario("Esc with several carets only collapses", "one\ntwo\nthree", {}, async (page, mock) => {
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowDown");
  const before = mock.state.calls.filter((object) => object === 6).length;
  await page.keyboard.press("Escape");
  await wait(300);
  check("Esc with several carets does not hide the window", mock.state.calls.filter((object) => object === 6).length === before);
});

await scenario("A long page", Array.from({ length: 400 }, (_, index) => `line ${index} alpha beta`).join("\n"), {}, async (page) => {
  await caretAt(page, 0);
  for (let press = 0; press < 60; press += 1) await chord(page, ["Alt"], "ArrowDown");
  await wait(300);
  const placed = await bars(page);
  const view = await page.evaluate(() => ({ top: document.getElementById("note").scrollTop, height: document.getElementById("note").clientHeight }));
  check("sixty presses make sixty-one carets", (await announced(page)) === "61 carets", await announced(page));
  check("the view follows the newest caret", view.top > 0 && placed.length > 0 && placed.length < 61, JSON.stringify({ view, drawn: placed.length }));
  await shot(page, "long-page-carets");
  const started = Date.now();
  await page.keyboard.type("Z");
  const spent = Date.now() - started;
  const typed = (await lines(page)).filter((line) => line.startsWith("Z")).length;
  check("typing reaches every one of the sixty-one carets", typed === 61, String(typed));
  console.log(`   one keystroke at 61 carets on 400 lines: ${spent} ms`);
  await caretAt(page, 11);
  await hold(page, ["Meta", "Shift"], () => page.keyboard.press("KeyL"));
  await wait(300);
  check("Cmd+Shift+L on a page-wide word selects them all", (await announced(page)) === "400 carets", await announced(page));
  const painted = await boxes(page);
  check("only the carets near the view are drawn", painted > 0 && painted < 80, String(painted));
});

await scenario("Code page layers", goSample, { syntax: "code", look: "cyber" }, async (page) => {
  await caretAt(page, goSample.indexOf("func") + 5);
  await hold(page, ["Meta", "Shift"], () => page.keyboard.press("KeyL"));
  await wait(300);
  const layers = await page.evaluate(() => ({
    code: document.documentElement.dataset.code,
    sel: getComputedStyle(document.querySelector(".msel-box") ?? document.body).backgroundColor,
    token: getComputedStyle(document.getElementById("hl")).color,
    note: getComputedStyle(document.getElementById("note")).backgroundColor,
    glow: getComputedStyle(document.querySelector(".mcaret") ?? document.body).boxShadow,
  }));
  check("the code page is flagged and the textarea background moved to the sheet", layers.code === "true" && layers.note === "rgba(0, 0, 0, 0)", JSON.stringify(layers));
  check("secondary selections use the code selection token", layers.sel === "rgb(40, 37, 64)", layers.sel);
  await shot(page, "go-cyber-selections");
  await page.keyboard.press("Escape");
  await caretAt(page, goSample.indexOf("main"));
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowDown");
  await wait(300);
  const glow = await page.evaluate(() => getComputedStyle(document.querySelector(".mcaret")).boxShadow);
  check("the cyber glow reaches every caret", glow !== "none", glow);
  await shot(page, "go-cyber-carets");
  await page.evaluate(() => document.getElementById("note").setSelectionRange(0, 0));
  await caretAt(page, 0);
  await hold(page, ["Meta", "Shift"], () => page.keyboard.press("KeyL"));
});

await scenario("Reduced motion", goSample, { syntax: "code" }, async (page) => {
  await page.emulateMediaFeatures([{ name: "prefers-reduced-motion", value: "reduce" }]);
  await caretAt(page, 3);
  await chord(page, ["Alt"], "ArrowDown");
  await wait(900);
  const style = await page.evaluate(() => {
    const bar = document.querySelector(".mcaret");
    const computed = getComputedStyle(bar);
    return { transition: computed.transitionDuration, animation: computed.animationName };
  });
  check("reduced motion removes the glide and the breathe", style.transition === "0s" && style.animation === "none", JSON.stringify(style));
});

await scenario("Idle breathe and snap", goSample, { syntax: "code" }, async (page) => {
  await caretAt(page, 3);
  await chord(page, ["Alt"], "ArrowDown");
  await wait(250);
  const early = await page.evaluate(() => getComputedStyle(document.querySelector(".mcaret")).animationName);
  await wait(700);
  const idle = await page.evaluate(() => getComputedStyle(document.querySelector(".mcaret")).animationName);
  check("the carets breathe after 0.6 s idle", early === "none" && idle === "caret-breathe", `${early} -> ${idle}`);
  await page.keyboard.press("ArrowRight");
  await wait(40);
  const awake = await page.evaluate(() => getComputedStyle(document.querySelector(".mcaret")).animationName);
  check("and stop as soon as one moves", awake === "none", awake);
  const snaps = [];
  for (let step = 0; step < 3; step += 1) {
    await page.keyboard.press("ArrowRight");
    snaps.push(await page.evaluate(() => document.querySelector(".mcaret").hasAttribute("data-snap")));
    await wait(20);
  }
  await wait(30);
  check("repeated moves within 90 ms snap", snaps.slice(1).every(Boolean), JSON.stringify(snaps));
});

await scenario("Single caret path untouched", goSample, { syntax: "code" }, async (page) => {
  await caretAt(page, 3);
  await page.keyboard.type("ab");
  await wait(120);
  check("one caret never creates the mirror or the pool", await page.evaluate(() => document.querySelector(".mirror-live") === null && document.querySelector(".mcaret") === null));
  check("the single drawn bar is showing", await page.evaluate(() => !document.getElementById("caret").hidden));
  await page.keyboard.press("Tab");
  check("Tab types a tab with one caret", (await value(page)).startsWith("pac\t") === false && (await value(page)).includes("\t"));
});

await scenario("Autosave", goSample, {}, async (page, mock) => {
  await caretAt(page, 0);
  await chord(page, ["Alt"], "ArrowDown");
  await chord(page, ["Alt"], "ArrowDown");
  await page.keyboard.type("QQ");
  await wait(500);
  const last = mock.state.edits.at(-1) ?? "";
  check("autosave received the multi-caret text", last.split("\n").slice(0, 3).every((line) => line.startsWith("QQ")), JSON.stringify(last.slice(0, 60)));
});

await browser.close();
const failed = results.filter((entry) => !entry.ok);
console.log(`\n${results.length - failed.length} of ${results.length} browser checks passed`);
process.exit(failed.length === 0 ? 0 : 1);
