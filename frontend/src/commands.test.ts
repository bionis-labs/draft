import assert from "node:assert/strict";
import { test } from "node:test";
import {
  chordText,
  countText,
  daysLeftText,
  emptyText,
  filterItems,
  itemsFor,
  closesFirst,
  typedPath,
  withTypedPath,
  type Item,
  type PageState,
  type Sources,
} from "./commands.ts";

const page: PageState = {
  hasPage: true,
  pinned: false,
  file: "",
  link: "",
  unsaved: false,
  canMoveEarlier: false,
  canMoveLater: false,
  fullFocus: false,
  alwaysOnTop: false,
  look: "",
  syntax: "plain",
  defaultLook: "obsidian",
  launchAtLogin: false,
  summonCenter: "Option+D",
  summonSlab: "Option+Shift+D",
  summonIsDefault: true,
};

const none: Sources = { destroyed: [], formats: [] };

const formats: Sources["formats"] = [
  { id: "format-json", label: "Format JSON", keywords: "pretty print indent", description: "Indents JSON.", scope: "text", effect: "replace" },
  { id: "count", label: "Count words", keywords: "characters lines length", description: "Words.", scope: "text", effect: "report" },
];

const labels = (items: readonly Item[]) => items.map((item) => item.label);

test("the root lists the commands in order: ways in, this page, the app", () => {
  assert.deepEqual(labels(itemsFor("commands", page, none)), [
    "New page",
    "Browse pages…",
    "Open file…",
    "Save as file…",
    "Pin page",
    "Duplicate page",
    "Switch to code",
    "Next look",
    "Look for this page…",
    "Destroy page",
    "Full focus",
    "Always on top",
    "Launch at login",
    "Summon shortcut, centered…",
    "Summon shortcut, side slab…",
    "Default look for new pages…",
    "Restore destroyed page…",
  ]);
});

test("the format commands from Go follow the page commands", () => {
  const items = itemsFor("commands", page, { ...none, formats });
  assert.deepEqual(labels(items).slice(-2), ["Format JSON", "Count words"]);
  assert.deepEqual(items.at(-2)?.choice, { run: { kind: "format", format: formats[0] } });
  assert.equal(items.at(-2)?.keywords, "pretty print indent");
  assert.equal(items.at(-2)?.description, "Indents JSON.");
  assert.deepEqual(labels(filterItems(items, "pretty")), ["Format JSON"]);
  assert.deepEqual(labels(filterItems(items, "characters")), ["Count words"]);
});

test("pin and destroy labels follow the page", () => {
  const pinnedFile = { ...page, pinned: true, file: "/etc/hosts" };
  const items = labels(itemsFor("commands", pinnedFile, none));
  assert.ok(items.includes("Unpin page"));
  assert.ok(items.includes("Close page"));
  assert.ok(!items.includes("Pin page"));
  assert.ok(!items.includes("Destroy page"));
});

test("without a page only the commands that need none are offered", () => {
  const noPage = { ...page, hasPage: false };
  assert.deepEqual(labels(itemsFor("commands", noPage, none)), [
    "New page",
    "Open file…",
    "Full focus",
    "Always on top",
    "Launch at login",
    "Summon shortcut, centered…",
    "Summon shortcut, side slab…",
    "Default look for new pages…",
    "Restore destroyed page…",
  ]);
});

test("commands carry their chord", () => {
  const chords = itemsFor("commands", page, none).map((item) => item.chord);
  assert.deepEqual(chords, ["Cmd+N", "Cmd+P", "Cmd+O", "Cmd+S", undefined, undefined, "Cmd+Shift+C", "Cmd+Shift+T", undefined, "Cmd+W", undefined, undefined, undefined, undefined, undefined, undefined, undefined]);
});

test("chords read Ctrl off the Mac", () => {
  assert.equal(chordText("Cmd+Shift+P", true), "Cmd+Shift+P");
  assert.equal(chordText("Cmd+Shift+P", false), "Ctrl+Shift+P");
});

test("the look step lists three looks and the default, and marks the current one", () => {
  const overridden = itemsFor("look", { ...page, look: "cyber" }, none);
  assert.deepEqual(labels(overridden), ["Paper", "Obsidian", "Cyber", "Use default"]);
  assert.deepEqual(overridden.map((item) => item.hint), [undefined, undefined, "Current", "Obsidian"]);
  const inherited = itemsFor("look", page, none);
  assert.equal(inherited[3].hint, "Current, Obsidian");
  assert.deepEqual(inherited[3].choice, { run: { kind: "setLook", look: "" } });
});

test("the default look step marks the default", () => {
  const items = itemsFor("defaultLook", { ...page, defaultLook: "paper" }, none);
  assert.deepEqual(items.map((item) => item.hint), ["Default", undefined, undefined]);
  assert.deepEqual(items[2].choice, { run: { kind: "setDefaultLook", look: "cyber" } });
});

test("destroyed pages show how many days are left", () => {
  const items = itemsFor("destroyed", page, {
    ...none,
    destroyed: [
      { id: "a", title: "Groceries", daysLeft: 12 },
      { id: "b", title: "", daysLeft: 1 },
    ],
  });
  assert.deepEqual(labels(items), ["Groceries", "Empty page"]);
  assert.deepEqual(items.map((item) => item.hint), ["12 days left", "1 day left"]);
  assert.deepEqual(items[0].choice, { run: { kind: "restore", id: "a" } });
  assert.equal(daysLeftText(0), "Last day");
});

test("syntax is one row that switches to the other mode, with its chord", () => {
  const plain = itemsFor("commands", page, none).find((item) => item.keywords?.includes("syntax"));
  assert.equal(plain?.label, "Switch to code");
  assert.equal(plain?.chord, "Cmd+Shift+C");
  assert.deepEqual(plain?.choice, { run: { kind: "toggleSyntax" } });
  const code = itemsFor("commands", { ...page, syntax: "code" }, none).find((item) => item.keywords?.includes("syntax"));
  assert.equal(code?.label, "Switch to plain text");
});

test("Next look is one row with its chord, beside the look picker", () => {
  const items = itemsFor("commands", page, none);
  const next = items.find((item) => item.label === "Next look");
  assert.equal(next?.chord, "Cmd+Shift+T");
  assert.deepEqual(next?.choice, { run: { kind: "nextLook" } });
  assert.equal(labels(items).indexOf("Look for this page…"), labels(items).indexOf("Next look") + 1);
});

test("Browse pages carries Cmd+P and opens the finder", () => {
  const browse = itemsFor("commands", page, none).find((item) => item.label === "Browse pages…");
  assert.equal(browse?.chord, "Cmd+P");
  assert.deepEqual(browse?.choice, { run: { kind: "find" } });
  assert.deepEqual(labels(filterItems(itemsFor("commands", page, none), "go to")), ["Browse pages…"]);
});

test("an empty destroyed list says so", () => {
  assert.equal(emptyText("destroyed", ""), "Nothing destroyed.");
  assert.equal(emptyText("destroyed", "x"), "Nothing matches.");
});

test("filtering ignores case and accents and finds words anywhere", () => {
  const items = [
    { label: "Café notes", choice: { step: "file" } },
    { label: "Open file…", keywords: "disk", choice: { step: "file" } },
  ] satisfies Item[];
  assert.deepEqual(labels(filterItems(items, "CAFE")), ["Café notes"]);
  assert.deepEqual(labels(filterItems(items, "notes caf")), ["Café notes"]);
  assert.deepEqual(labels(filterItems(items, "disk")), ["Open file…"]);
  assert.deepEqual(labels(filterItems(items, "zzz")), []);
});

test("prefix matches come first, then the rest in their original order", () => {
  const items = [
    { label: "Default look for new pages…", keywords: "paper", choice: { step: "defaultLook" } },
    { label: "Look for this page…", choice: { step: "look" } },
    { label: "Unpin page", choice: { step: "look" } },
    { label: "Pin page", choice: { step: "look" } },
  ] satisfies Item[];
  assert.deepEqual(labels(filterItems(items, "pin")), ["Pin page", "Unpin page"]);
  assert.deepEqual(labels(filterItems(items, "look")), ["Look for this page…", "Default look for new pages…"]);
  assert.deepEqual(labels(filterItems(items, "page")), ["Default look for new pages…", "Look for this page…", "Unpin page", "Pin page"]);
});

test("an empty query keeps every item in order", () => {
  const items = itemsFor("commands", page, none);
  assert.deepEqual(filterItems(items, "  "), items);
});

test("only an absolute typed path becomes an open row", () => {
  assert.equal(typedPath("  /Users/a/.zshrc "), "/Users/a/.zshrc");
  assert.equal(typedPath("/"), null);
  assert.equal(typedPath("~/notes"), null);
  assert.equal(typedPath("notes"), null);
  assert.equal(typedPath("   "), null);
});

test("a typed path adds one Open row in front of the matches", () => {
  const items = itemsFor("commands", page, none);
  const withRow = withTypedPath(filterItems(items, "/etc/hosts"), "/etc/hosts");
  assert.deepEqual(labels(withRow), ["Open /etc/hosts"]);
  assert.deepEqual(withRow[0].choice, { run: { kind: "openFile", path: "/etc/hosts" } });
  assert.deepEqual(withTypedPath(items, "pin"), items);
});

test("Open file in the root runs the picker and shows Cmd+O", () => {
  const open = itemsFor("commands", page, none).find((item) => item.label === "Open file…");
  assert.deepEqual(open?.choice, { run: { kind: "pickFiles" } });
  assert.equal(open?.chord, "Cmd+O");
  assert.equal(chordText("Cmd+O", false), "Ctrl+O");
});

test("only the picker closes the palette before it runs", () => {
  assert.equal(closesFirst({ kind: "pickFiles" }), true);
  assert.equal(closesFirst({ kind: "newPage" }), false);
  assert.equal(closesFirst({ kind: "openFile", path: "/a" }), false);
});

test("Write file back only appears for a gone file and Reload from disk only for a changed one", () => {
  const offered = (link: string) => labels(itemsFor("commands", { ...page, file: "/a/b.txt", link }, none));
  assert.ok(offered("gone").includes("Write file back"));
  assert.ok(!offered("gone").includes("Reload from disk"));
  assert.ok(offered("changed").includes("Reload from disk"));
  assert.ok(!offered("changed").includes("Write file back"));
  for (const link of ["linked", ""]) {
    assert.ok(!offered(link).includes("Write file back"));
    assert.ok(!offered(link).includes("Reload from disk"));
  }
});

test("the link commands run their own commands and come first", () => {
  const gone = itemsFor("commands", { ...page, file: "/a", link: "gone" }, none);
  const changed = itemsFor("commands", { ...page, file: "/a", link: "changed" }, none);
  assert.deepEqual(gone.find((item) => item.label === "Write file back")?.choice, { run: { kind: "writeBack" } });
  assert.deepEqual(changed.find((item) => item.label === "Reload from disk")?.choice, { run: { kind: "reloadDisk" } });
  assert.equal(labels(gone)[0], "Write file back");
  assert.equal(labels(changed)[0], "Reload from disk");
});

test("the result count reads naturally", () => {
  assert.equal(countText("Commands", 0), "Commands, no results");
  assert.equal(countText("Commands", 1), "Commands, 1 result");
  assert.equal(countText("Commands", 4), "Commands, 4 results");
});

test("Save as file is offered for a note and never for a file page", () => {
  const find = (state: Partial<PageState>) => itemsFor("commands", { ...page, ...state }, none).find((item) => item.label === "Save as file…");
  assert.equal(find({})?.chord, "Cmd+S");
  assert.deepEqual(find({})?.choice, { run: { kind: "saveFile" } });
  assert.equal(find({ file: "/a/b.txt" }), undefined);
  assert.equal(find({ hasPage: false }), undefined);
});

test("Save file only appears for a file page with unsaved text, with its chord", () => {
  const offered = (state: Partial<PageState>) => itemsFor("commands", { ...page, ...state }, none).find((item) => item.label === "Save file");
  assert.equal(offered({ file: "/a/b.txt", link: "linked", unsaved: true })?.chord, "Cmd+S");
  assert.deepEqual(offered({ file: "/a/b.txt", unsaved: true })?.choice, { run: { kind: "saveFile" } });
  assert.equal(offered({ file: "/a/b.txt", unsaved: false }), undefined);
  assert.equal(offered({ file: "", unsaved: true }), undefined);
  assert.equal(offered({ file: "/a/b.txt", link: "gone", unsaved: true })?.label, "Save file");
});

test("Save file comes first, after the link commands", () => {
  const items = labels(itemsFor("commands", { ...page, file: "/a", link: "gone", unsaved: true }, none));
  assert.deepEqual(items.slice(0, 3), ["Write file back", "Save file", "New page"]);
});

test("Move page earlier and later follow what the page can do, between Duplicate page and the syntax switch", () => {
  const labelsFor = (state: Partial<PageState>) => labels(itemsFor("commands", { ...page, ...state }, { ...none, formats }));
  const middle = labelsFor({ canMoveEarlier: true, canMoveLater: true });
  const duplicate = middle.indexOf("Duplicate page");
  assert.deepEqual(middle.slice(duplicate + 1, duplicate + 4), ["Move page earlier", "Move page later", "Switch to code"]);
  assert.equal(middle.indexOf("Format JSON"), middle.indexOf("Restore destroyed page…") + 1);
  assert.ok(!labelsFor({ canMoveEarlier: false, canMoveLater: true }).includes("Move page earlier"));
  assert.ok(labelsFor({ canMoveEarlier: false, canMoveLater: true }).includes("Move page later"));
  assert.ok(labelsFor({ canMoveEarlier: true, canMoveLater: false }).includes("Move page earlier"));
  assert.ok(!labelsFor({ canMoveEarlier: true, canMoveLater: false }).includes("Move page later"));
});

test("the move commands carry their step", () => {
  const items = itemsFor("commands", { ...page, canMoveEarlier: true, canMoveLater: true }, none);
  assert.deepEqual(items.find((item) => item.label === "Move page earlier")?.choice, { run: { kind: "move", step: -1 } });
  assert.deepEqual(items.find((item) => item.label === "Move page later")?.choice, { run: { kind: "move", step: 1 } });
});

test("full focus and always on top keep their label and show their state", () => {
  const find = (state: Partial<PageState>, label: string) => itemsFor("commands", { ...page, ...state }, none).find((item) => item.label === label);
  assert.equal(find({}, "Full focus")?.hint, "Off");
  assert.equal(find({ fullFocus: true }, "Full focus")?.hint, "On");
  assert.equal(find({}, "Always on top")?.hint, "Off");
  assert.equal(find({ alwaysOnTop: true }, "Always on top")?.hint, "On");
  assert.deepEqual(find({}, "Full focus")?.choice, { run: { kind: "toggleFocus" } });
  assert.deepEqual(find({}, "Always on top")?.choice, { run: { kind: "toggleOnTop" } });
});

test("the submenu rows show what is set now", () => {
  const find = (state: Partial<PageState>, label: string) => itemsFor("commands", { ...page, ...state }, none).find((item) => item.label === label)?.hint;
  assert.equal(find({}, "Look for this page…"), "Obsidian");
  assert.equal(find({ look: "cyber" }, "Look for this page…"), "Cyber");
  assert.equal(find({ defaultLook: "paper" }, "Default look for new pages…"), "Paper");
});

test("the window commands are offered even with no page", () => {
  const empty = labels(itemsFor("commands", { ...page, hasPage: false }, none));
  assert.ok(empty.includes("Full focus"));
  assert.ok(empty.includes("Always on top"));
  assert.ok(!empty.includes("Move page earlier"));
});

test("moving a page has the Option chords and the window commands have none", () => {
  const items = itemsFor("commands", { ...page, canMoveEarlier: true, canMoveLater: true }, none);
  assert.equal(items.find((item) => item.label === "Move page earlier")?.chord, "Cmd+Shift+Option+Up");
  assert.equal(items.find((item) => item.label === "Move page later")?.chord, "Cmd+Shift+Option+Down");
  for (const label of ["Full focus", "Always on top"]) {
    assert.equal(items.find((item) => item.label === label)?.chord, undefined);
  }
});

test("launch at login shows its state and the summon rows show their shortcuts", () => {
  const find = (state: Partial<PageState>, label: string) => itemsFor("commands", { ...page, ...state }, none).find((item) => item.label === label);
  assert.equal(find({}, "Launch at login")?.hint, "Off");
  assert.equal(find({ launchAtLogin: true }, "Launch at login")?.hint, "On");
  assert.deepEqual(find({}, "Launch at login")?.choice, { run: { kind: "toggleLogin" } });
  assert.equal(find({}, "Summon shortcut, centered…")?.hint, "Option+D");
  assert.deepEqual(find({}, "Summon shortcut, centered…")?.choice, { step: "recordCenter" });
  assert.equal(find({ summonSlab: "Cmd+Shift+Space" }, "Summon shortcut, side slab…")?.hint, "Cmd+Shift+Space");
  assert.deepEqual(find({}, "Summon shortcut, side slab…")?.choice, { step: "recordSlab" });
});

test("Reset summon shortcuts only shows once a shortcut was changed", () => {
  const offered = (summonIsDefault: boolean) => labels(itemsFor("commands", { ...page, summonIsDefault }, none)).includes("Reset summon shortcuts");
  assert.equal(offered(true), false);
  assert.equal(offered(false), true);
});

test("the recording levels hold no rows and tell you what to press", () => {
  assert.deepEqual(itemsFor("recordCenter", page, none), []);
  assert.deepEqual(itemsFor("recordSlab", page, none), []);
  assert.match(emptyText("recordCenter", ""), /Hold Cmd, Ctrl or Option/);
});
