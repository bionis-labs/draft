import type { Format } from "../bindings/github.com/bionis-labs/draft/drivers/desktop/index.ts";
import { allLooks, lookLabel } from "./looks.ts";

export type Level = "commands" | "look" | "defaultLook" | "destroyed" | "recordCenter" | "recordSlab";

export type Command =
  | { kind: "newPage" }
  | { kind: "find" }
  | { kind: "togglePin" }
  | { kind: "destroyPage" }
  | { kind: "duplicate" }
  | { kind: "toggleSyntax" }
  | { kind: "nextLook" }
  | { kind: "format"; format: Format }
  | { kind: "setLook"; look: string }
  | { kind: "setDefaultLook"; look: string }
  | { kind: "restore"; id: string }
  | { kind: "openFile"; path: string }
  | { kind: "pickFiles" }
  | { kind: "move"; step: -1 | 1 }
  | { kind: "toggleFocus" }
  | { kind: "toggleOnTop" }
  | { kind: "toggleLogin" }
  | { kind: "setSummon"; which: "center" | "slab"; shortcut: string }
  | { kind: "resetSummon" }
  | { kind: "saveFile" }
  | { kind: "writeBack" }
  | { kind: "reloadDisk" };

export type Choice = { step: Level } | { run: Command };

export interface Item {
  label: string;
  choice: Choice;
  hint?: string;
  chord?: string;
  keywords?: string;
  detail?: string;
  gap?: boolean;
  description?: string;
}

export interface PageState {
  hasPage: boolean;
  pinned: boolean;
  file: string;
  link: string;
  unsaved: boolean;
  canMoveEarlier: boolean;
  canMoveLater: boolean;
  fullFocus: boolean;
  alwaysOnTop: boolean;
  look: string;
  syntax: string;
  defaultLook: string;
  launchAtLogin: boolean;
  summonCenter: string;
  summonSlab: string;
  summonIsDefault: boolean;
}

export interface Sources {
  destroyed: readonly DestroyedPage[];
  formats: readonly Format[];
}

export interface DestroyedPage {
  id: string;
  title: string;
  daysLeft: number;
}

export function itemsFor(level: Level, page: PageState, sources: Sources): Item[] {
  switch (level) {
    case "commands":
      return rootItems(page, sources.formats);
    case "look":
      return lookItems(page);
    case "defaultLook":
      return defaultLookItems(page.defaultLook);
    case "destroyed":
      return sources.destroyed.map(destroyedItem);
    case "recordCenter":
    case "recordSlab":
      return [];
  }
}

function rootItems(page: PageState, formats: readonly Format[]): Item[] {
  const items: Item[] = [];
  const file = page.hasPage ? fileItems(page) : [];
  items.push(...file);
  items.push({ label: "New page", chord: "Cmd+N", gap: file.length > 0, keywords: "add create blank", choice: { run: { kind: "newPage" } } });
  if (page.hasPage) {
    items.push({ label: "Browse pages…", chord: "Cmd+P", keywords: "go to jump switch find search contact sheet thumbnails grid", choice: { run: { kind: "find" } } });
  }
  items.push({ label: "Open file…", chord: "Cmd+O", keywords: "real file disk path add pick browse", choice: { run: { kind: "pickFiles" } } });
  if (page.hasPage && page.file === "") {
    items.push({ label: "Save as file…", chord: "Cmd+S", keywords: "write disk store export real convert", choice: { run: { kind: "saveFile" } } });
  }
  if (page.hasPage) items.push(...startGroup(pageItems(page)));
  items.push(...startGroup(appItems(page)));
  if (page.hasPage) items.push(...startGroup(formats.map(formatItem)));
  return items;
}

function startGroup(items: Item[]): Item[] {
  return items.map((item, index) => (index === 0 ? { ...item, gap: true } : item));
}

function fileItems(page: PageState): Item[] {
  const items: Item[] = [];
  if (page.link === "gone") {
    items.push({ label: "Write file back", keywords: "recreate restore save disk missing deleted", choice: { run: { kind: "writeBack" } } });
  }
  if (page.link === "changed") {
    items.push({ label: "Reload from disk", keywords: "theirs refresh outside changed external", choice: { run: { kind: "reloadDisk" } } });
  }
  if (page.file !== "" && page.unsaved) {
    items.push({ label: "Save file", chord: "Cmd+S", keywords: "write disk store", choice: { run: { kind: "saveFile" } } });
  }
  return items;
}

function pageItems(page: PageState): Item[] {
  const items: Item[] = [
    { label: page.pinned ? "Unpin page" : "Pin page", keywords: "keep mark bookmark top", choice: { run: { kind: "togglePin" } } },
    { label: "Duplicate page", keywords: "copy clone", choice: { run: { kind: "duplicate" } } },
  ];
  if (page.canMoveEarlier) items.push({ label: "Move page earlier", chord: "Cmd+Shift+Option+Up", keywords: "reorder left up before", choice: { run: { kind: "move", step: -1 } } });
  if (page.canMoveLater) items.push({ label: "Move page later", chord: "Cmd+Shift+Option+Down", keywords: "reorder right down after", choice: { run: { kind: "move", step: 1 } } });
  items.push({
    label: page.syntax === "code" ? "Switch to plain text" : "Switch to code",
    chord: "Cmd+Shift+C",
    keywords: "syntax language highlight color toggle",
    choice: { run: { kind: "toggleSyntax" } },
  });
  items.push({
    label: "Next look",
    chord: "Cmd+Shift+T",
    keywords: "theme cycle change switch paper obsidian cyber appearance",
    choice: { run: { kind: "nextLook" } },
  });
  items.push({
    label: "Look for this page…",
    hint: lookLabel(page.look === "" ? page.defaultLook : page.look),
    keywords: "theme paper obsidian cyber appearance override",
    choice: { step: "look" },
  });
  items.push({
    label: page.file === "" ? "Destroy page" : "Close page",
    chord: "Cmd+W",
    keywords: "delete remove trash close",
    choice: { run: { kind: "destroyPage" } },
  });
  return items;
}

function appItems(page: PageState): Item[] {
  return [
    {
      label: "Full focus",
      hint: page.fullFocus ? "On" : "Off",
      keywords: "toggle zen distraction chrome hide ribbons spine dim darken",
      choice: { run: { kind: "toggleFocus" } },
    },
    {
      label: "Always on top",
      hint: page.alwaysOnTop ? "On" : "Off",
      keywords: "toggle float pin above window",
      choice: { run: { kind: "toggleOnTop" } },
    },
    {
      label: "Launch at login",
      hint: page.launchAtLogin ? "On" : "Off",
      keywords: "toggle startup boot autostart resident",
      choice: { run: { kind: "toggleLogin" } },
    },
    {
      label: "Summon shortcut, centered…",
      hint: page.summonCenter,
      keywords: "hotkey keyboard global change customize record bind",
      choice: { step: "recordCenter" },
    },
    {
      label: "Summon shortcut, side slab…",
      hint: page.summonSlab,
      keywords: "hotkey keyboard global change customize record bind",
      choice: { step: "recordSlab" },
    },
    ...(page.summonIsDefault ? [] : [{ label: "Reset summon shortcuts", keywords: "hotkey default restore", choice: { run: { kind: "resetSummon" } } } satisfies Item]),
    {
      label: "Default look for new pages…",
      hint: lookLabel(page.defaultLook),
      keywords: "theme paper obsidian cyber appearance",
      choice: { step: "defaultLook" },
    },
    { label: "Restore destroyed page…", keywords: "destroyed trash recover deleted undo", choice: { step: "destroyed" } },
  ];
}

function formatItem(format: Format): Item {
  return { label: format.label, keywords: format.keywords, description: format.description, choice: { run: { kind: "format", format } } };
}

function lookItems(page: PageState): Item[] {
  const overridden = page.look !== "";
  const choices: Item[] = allLooks().map((look) => ({
    label: lookLabel(look),
    hint: overridden && page.look === look ? "Current" : undefined,
    choice: { run: { kind: "setLook", look } },
  }));
  choices.push({
    label: "Use default",
    hint: overridden ? lookLabel(page.defaultLook) : `Current, ${lookLabel(page.defaultLook)}`,
    keywords: "reset",
    choice: { run: { kind: "setLook", look: "" } },
  });
  return choices;
}

function defaultLookItems(defaultLook: string): Item[] {
  return allLooks().map((look) => ({
    label: lookLabel(look),
    hint: defaultLook === look ? "Default" : undefined,
    choice: { run: { kind: "setDefaultLook", look } },
  }));
}

function destroyedItem(page: DestroyedPage): Item {
  return { label: page.title || "Empty page", hint: daysLeftText(page.daysLeft), choice: { run: { kind: "restore", id: page.id } } };
}

export function daysLeftText(days: number): string {
  if (days <= 0) return "Last day";
  return days === 1 ? "1 day left" : `${days} days left`;
}

export function typedPath(raw: string): string | null {
  const path = raw.trim();
  return path.startsWith("/") && path.length > 1 ? path : null;
}

export function withTypedPath(items: readonly Item[], query: string): Item[] {
  const path = typedPath(query);
  if (path === null) return [...items];
  return [{ label: `Open ${path}`, choice: { run: { kind: "openFile", path } } }, ...items];
}

export function closesFirst(command: Command): boolean {
  return command.kind === "pickFiles";
}

export function fold(text: string): string {
  return text.normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();
}

function rank(label: string, words: readonly string[]): number {
  const folded = fold(label);
  if (folded.startsWith(words.join(" "))) return 0;
  return folded.split(/\s+/).some((word) => word.startsWith(words[0])) ? 1 : 2;
}

export function filterItems(items: readonly Item[], query: string): Item[] {
  const words = fold(query).split(/\s+/).filter((word) => word !== "");
  if (words.length === 0) return [...items];
  return items
    .filter((item) => {
      const haystack = fold(`${item.label} ${item.keywords ?? ""}`);
      return words.every((word) => haystack.includes(word));
    })
    .map((item, order) => ({ item, order, rank: rank(item.label, words) }))
    .sort((a, b) => a.rank - b.rank || a.order - b.order)
    .map(({ item }) => item);
}

export const titles: Record<Level, string> = {
  commands: "Commands",
  look: "Look for this page",
  defaultLook: "Default look for new pages",
  destroyed: "Restore a page",
  recordCenter: "Summon shortcut, centered",
  recordSlab: "Summon shortcut, side slab",
};

export const placeholders: Record<Level, string> = {
  commands: "Type a command",
  look: "Choose a look",
  defaultLook: "Choose a look",
  destroyed: "Choose a page to restore",
  recordCenter: "Press the new shortcut, Esc to cancel",
  recordSlab: "Press the new shortcut, Esc to cancel",
};

export function emptyText(level: Level, query: string): string {
  if (level === "recordCenter" || level === "recordSlab") return "Hold Cmd, Ctrl or Option and press a letter, digit, F key, Space or an arrow.";
  if (query.trim() !== "") return "Nothing matches.";
  return level === "destroyed" ? "Nothing destroyed." : "No commands.";
}

export function countText(title: string, count: number): string {
  const results = count === 0 ? "no results" : count === 1 ? "1 result" : `${count} results`;
  return `${title}, ${results}`;
}

export function chordText(chord: string, mac: boolean): string {
  return mac ? chord : chord.replace("Cmd", "Ctrl");
}
