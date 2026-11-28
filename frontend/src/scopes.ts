export type Scope = "text" | "lines" | "caretlines" | "none";

export type Effect = "replace" | "insert" | "copy" | "report";

export interface Range {
  start: number;
  end: number;
}

export interface FormatPlan {
  range: Range;
  target: string;
  blank: boolean;
}

export function parseScope(raw: string): Scope {
  return raw === "lines" || raw === "caretlines" || raw === "none" ? raw : "text";
}

export function parseEffect(raw: string): Effect {
  return raw === "insert" || raw === "copy" || raw === "report" ? raw : "replace";
}

export function lineSpan(text: string, selection: Range): Range {
  const start = text.lastIndexOf("\n", selection.start - 1) + 1;
  const end = selection.end > selection.start && text.charAt(selection.end - 1) === "\n" ? selection.end - 1 : selection.end;
  const next = text.indexOf("\n", end);
  return { start, end: next === -1 ? text.length : next };
}

export function rangeFor(scope: Scope, text: string, selection: Range): Range {
  const selected = selection.end > selection.start;
  const whole = { start: 0, end: text.length };
  switch (scope) {
    case "none":
      return selection;
    case "caretlines":
      return lineSpan(text, selection);
    case "lines":
      return selected ? lineSpan(text, selection) : whole;
    case "text":
      return selected ? selection : whole;
  }
}

export function planFormat(scope: Scope, text: string, selection: Range): FormatPlan {
  const range = rangeFor(scope, text, selection);
  const target = text.slice(range.start, range.end);
  return { range, target, blank: target.trim() === "" };
}

function mergeRanges(ranges: Range[]): Range[] {
  const sorted = [...ranges].sort((a, b) => a.start - b.start || a.end - b.end);
  const merged: Range[] = [];
  for (const range of sorted) {
    const last = merged.at(-1);
    if (last !== undefined && range.start < last.end) last.end = Math.max(last.end, range.end);
    else merged.push({ ...range });
  }
  return merged;
}

export function planFormats(scope: Scope, text: string, selections: Range[]): FormatPlan[] {
  const selected = selections.filter((selection) => selection.end > selection.start);
  const used = (scope === "text" || scope === "lines") && selected.length > 0 ? selected : selections;
  const ranges = used.length === 0 ? [{ start: 0, end: 0 }] : used;
  return mergeRanges(ranges.map((selection) => rangeFor(scope, text, selection))).map((range) => {
    const target = text.slice(range.start, range.end);
    return { range, target, blank: target.trim() === "" };
  });
}

export function replaceRange(text: string, range: Range, replacement: string): { text: string; caret: number } {
  return {
    text: text.slice(0, range.start) + replacement + text.slice(range.end),
    caret: range.start + replacement.length,
  };
}

export function skipsBlank(scope: Scope, effect: Effect): boolean {
  return effect === "replace" && (scope === "text" || scope === "lines");
}
