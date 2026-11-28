import type { Theme } from "../bindings/github.com/bionis-labs/draft/drivers/desktop/index.ts";

export const LOOKS = ["paper", "obsidian", "cyber"] as const;

export type BuiltInLook = (typeof LOOKS)[number];

export const INITIAL_LOOK: BuiltInLook = "obsidian";

const labels: Record<BuiltInLook, string> = { paper: "Paper", obsidian: "Obsidian", cyber: "Cyber" };

const ROOT_ONLY = new Set(["mark", "mark-now"]);

let customs: readonly Theme[] = [];
let applied: string[] = [];

export function setCustomLooks(next: readonly Theme[]): boolean {
  const changed = JSON.stringify(next) !== JSON.stringify(customs);
  customs = next;
  return changed;
}

export function allLooks(): string[] {
  return [...LOOKS, ...customs.map((theme) => theme.id)];
}

function customFor(look: string): Theme | undefined {
  return customs.find((theme) => theme.id === look);
}

export function isBuiltIn(value: string): value is BuiltInLook {
  return (LOOKS as readonly string[]).includes(value);
}

export function isLook(value: string): boolean {
  return isBuiltIn(value) || customFor(value) !== undefined;
}

export function lookLabel(look: string): string {
  if (isBuiltIn(look)) return labels[look];
  return customFor(look)?.name ?? labels[INITIAL_LOOK];
}

export function effectiveLook(override: string, defaultLook: string): string {
  if (isLook(override)) return override;
  if (isLook(defaultLook)) return defaultLook;
  return INITIAL_LOOK;
}

export function cycleLook(override: string, defaultLook: string): string {
  const all = allLooks();
  const current = effectiveLook(override, defaultLook);
  const next = all[(all.indexOf(current) + 1) % all.length];
  return next === effectiveLook("", defaultLook) ? "" : next;
}

export function lookNotice(override: string, defaultLook: string): string {
  return `Look: ${lookLabel(effectiveLook(override, defaultLook))}, ${isLook(override) ? "this page only" : "default"}`;
}

export function applyLook(root: HTMLElement, look: string): void {
  for (const property of applied) root.style.removeProperty(property);
  applied = [];
  const theme = customFor(look);
  const base = theme?.base ?? look;
  if (root.dataset.look !== base) root.dataset.look = base;
  if (theme === undefined) return;
  const set = (property: string, value: string): void => {
    root.style.setProperty(property, value);
    applied.push(property);
  };
  for (const [name, value] of Object.entries(theme.colors ?? {})) if (value !== undefined && !ROOT_ONLY.has(name)) set(`--${name}`, value);
  if (theme.font !== "") set("--note", theme.font);
  if (theme.scheme !== "") set("color-scheme", theme.scheme);
}

const MARK_PROPERTIES = ["--mark-dark", "--mark-light", "--mark-now-dark", "--mark-now-light"];

export function applyPageLook(element: HTMLElement, look: string): void {
  for (const property of MARK_PROPERTIES) element.style.removeProperty(property);
  const theme = customFor(look);
  element.dataset.pageLook = theme?.base ?? look;
  if (theme === undefined) return;
  const colors = theme.colors ?? {};
  const mark = colors.mark ?? colors.accent;
  const now = colors["mark-now"] ?? colors.head;
  if (mark !== undefined) for (const property of ["--mark-dark", "--mark-light"]) element.style.setProperty(property, mark);
  if (now !== undefined) for (const property of ["--mark-now-dark", "--mark-now-light"]) element.style.setProperty(property, now);
}
