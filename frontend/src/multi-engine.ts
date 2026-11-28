export interface Range {
  anchor: number;
  head: number;
  goal?: number;
}

export interface Selection {
  ranges: Range[];
  primary: number;
}

export interface Change {
  from: number;
  to: number;
  insert: string;
}

export interface Edit {
  changes: Change[];
  selection: Selection;
}

export interface Point {
  x: number;
  y: number;
}

export type Probe = (offset: number) => Point;

export interface Grid {
  probe: Probe;
  length: number;
  gap: number;
}

export interface Line {
  from: number;
  to: number;
}

export const start = (range: Range): number => Math.min(range.anchor, range.head);
export const end = (range: Range): number => Math.max(range.anchor, range.head);
export const isEmpty = (range: Range): boolean => range.anchor === range.head;

export function cursor(at: number, goal?: number): Range {
  return goal === undefined ? { anchor: at, head: at } : { anchor: at, head: at, goal };
}

export function single(range: Range): Selection {
  return { ranges: [range], primary: 0 };
}

export function primaryRange(selection: Selection): Range {
  return selection.ranges[selection.primary] ?? cursor(0);
}

export function normalize(ranges: Range[], primary: number): Selection {
  const marked = ranges.map((range, index) => ({ range, main: index === primary }));
  marked.sort((a, b) => start(a.range) - start(b.range) || end(a.range) - end(b.range));
  const kept: { range: Range; main: boolean }[] = [];
  for (const item of marked) {
    const last = kept.at(-1);
    const touches =
      last !== undefined &&
      (start(item.range) < end(last.range) || (isEmpty(item.range) && isEmpty(last.range) && start(item.range) === start(last.range)));
    if (last === undefined || !touches) {
      kept.push({ ...item });
      continue;
    }
    const lo = Math.min(start(last.range), start(item.range));
    const hi = Math.max(end(last.range), end(item.range));
    const forward = last.range.head >= last.range.anchor;
    last.range = forward ? { anchor: lo, head: hi } : { anchor: hi, head: lo };
    last.main = last.main || item.main;
  }
  const index = kept.findIndex((item) => item.main);
  return { ranges: kept.map((item) => item.range), primary: index < 0 ? kept.length - 1 : index };
}

export function lineStart(text: string, at: number): number {
  return at === 0 ? 0 : text.lastIndexOf("\n", at - 1) + 1;
}

export function lineEnd(text: string, at: number): number {
  const found = text.indexOf("\n", at);
  return found < 0 ? text.length : found;
}

function lowSurrogate(code: number): boolean {
  return code >= 0xdc00 && code <= 0xdfff;
}

function highSurrogate(code: number): boolean {
  return code >= 0xd800 && code <= 0xdbff;
}

export function stepBack(text: string, at: number): number {
  if (at <= 0) return 0;
  return at >= 2 && lowSurrogate(text.charCodeAt(at - 1)) && highSurrogate(text.charCodeAt(at - 2)) ? at - 2 : at - 1;
}

export function stepForward(text: string, at: number): number {
  if (at >= text.length) return text.length;
  return highSurrogate(text.charCodeAt(at)) && lowSurrogate(text.charCodeAt(at + 1)) ? at + 2 : at + 1;
}

export function firstWhere(from: number, to: number, test: (at: number) => boolean): number {
  let lo = from;
  let hi = to + 1;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (test(mid)) hi = mid;
    else lo = mid + 1;
  }
  return lo;
}

export function lineAt(grid: Grid, offset: number): Line {
  const y = grid.probe(offset).y;
  const from = firstWhere(0, offset, (at) => grid.probe(at).y > y - grid.gap);
  const to = firstWhere(offset, grid.length, (at) => grid.probe(at).y >= y + grid.gap) - 1;
  return { from, to };
}

export function lineBelow(grid: Grid, line: Line): Line | null {
  return line.to >= grid.length ? null : lineAt(grid, line.to + 1);
}

export function lineAbove(grid: Grid, line: Line): Line | null {
  return line.from <= 0 ? null : lineAt(grid, line.from - 1);
}

export function closestOffset(grid: Grid, line: Line, x: number): number {
  const after = firstWhere(line.from, line.to, (at) => grid.probe(at).x >= x);
  if (after > line.to) return line.to;
  if (after === line.from) return after;
  const before = after - 1;
  return x - grid.probe(before).x <= grid.probe(after).x - x ? before : after;
}

export function offsetNear(grid: Grid, x: number, y: number): number {
  const first = firstWhere(0, grid.length, (at) => grid.probe(at).y >= y - grid.gap);
  return closestOffset(grid, lineAt(grid, Math.min(first, grid.length)), x);
}

export function visibleSpan(grid: Grid, top: number, bottom: number): Line {
  const margin = grid.gap * 4;
  const from = firstWhere(0, grid.length, (at) => grid.probe(at).y >= top - margin);
  const to = firstWhere(0, grid.length, (at) => grid.probe(at).y > bottom + margin);
  return { from, to: Math.min(to, grid.length) };
}

function verticalTarget(grid: Grid, head: number, direction: -1 | 1, goal: number): number | null {
  const here = lineAt(grid, head);
  const there = direction < 0 ? lineAbove(grid, here) : lineBelow(grid, here);
  return there === null ? null : closestOffset(grid, there, goal);
}

export function addVertical(grid: Grid, selection: Selection, direction: -1 | 1): Selection {
  const edge = direction < 0 ? selection.ranges[0] : selection.ranges.at(-1);
  if (edge === undefined) return selection;
  const goal = edge.goal ?? grid.probe(edge.head).x;
  const target = verticalTarget(grid, edge.head, direction, goal);
  if (target === null) return selection;
  const ranges = [...selection.ranges, cursor(target, goal)];
  return normalize(ranges, ranges.length - 1);
}

export function moveHorizontal(text: string, selection: Selection, direction: -1 | 1, extend: boolean, toLineEdge: boolean): Selection {
  const ranges = selection.ranges.map((range): Range => {
    let head = range.head;
    if (toLineEdge) head = direction < 0 ? lineStart(text, range.head) : lineEnd(text, range.head);
    else if (!extend && !isEmpty(range)) head = direction < 0 ? start(range) : end(range);
    else head = direction < 0 ? stepBack(text, range.head) : stepForward(text, range.head);
    return extend ? { anchor: range.anchor, head } : cursor(head);
  });
  return normalize(ranges, selection.primary);
}

export function moveVertical(grid: Grid, selection: Selection, direction: -1 | 1, extend: boolean): Selection {
  const ranges = selection.ranges.map((range): Range => {
    const goal = range.goal ?? grid.probe(range.head).x;
    const target = verticalTarget(grid, range.head, direction, goal);
    const head = target ?? (direction < 0 ? 0 : grid.length);
    return extend ? { anchor: range.anchor, head, goal } : cursor(head, goal);
  });
  return normalize(ranges, selection.primary);
}

const WORD = /[\p{L}\p{N}_]/u;

export function wordAt(text: string, at: number): Range | null {
  let lo = at;
  let hi = at;
  while (lo > 0 && WORD.test(text[lo - 1] ?? "")) lo -= 1;
  while (hi < text.length && WORD.test(text[hi] ?? "")) hi += 1;
  return lo === hi ? null : { anchor: lo, head: hi };
}

export function selectNext(text: string, selection: Selection): Selection {
  const main = selection.ranges[selection.primary];
  if (main === undefined) return selection;
  if (isEmpty(main)) {
    const ranges = selection.ranges.map((range) => wordAt(text, range.head) ?? range);
    return normalize(ranges, selection.primary);
  }
  const needle = text.slice(start(main), end(main));
  const taken = (at: number): boolean => selection.ranges.some((range) => start(range) < at + needle.length && end(range) > at);
  let from = Math.max(...selection.ranges.map(end));
  for (let pass = 0; pass < 2; pass += 1) {
    for (let found = text.indexOf(needle, from); found >= 0; found = text.indexOf(needle, found + 1)) {
      if (taken(found)) continue;
      const ranges = [...selection.ranges, { anchor: found, head: found + needle.length }];
      return normalize(ranges, ranges.length - 1);
    }
    from = 0;
  }
  return selection;
}

export function selectAllMatches(text: string, selection: Selection): Selection {
  const main = selection.ranges[selection.primary];
  if (main === undefined) return selection;
  const target = isEmpty(main) ? wordAt(text, main.head) : main;
  if (target === null) return selection;
  const needle = text.slice(start(target), end(target));
  const ranges: Range[] = [];
  let primary = 0;
  for (let found = text.indexOf(needle); found >= 0; found = text.indexOf(needle, found + needle.length)) {
    if (found === start(target)) primary = ranges.length;
    ranges.push({ anchor: found, head: found + needle.length });
  }
  return normalize(ranges, primary);
}

export function columnSelect(grid: Grid, anchor: number, head: number, anchorX: number, headX: number): Selection {
  const from = lineAt(grid, anchor);
  const to = lineAt(grid, head);
  const downward = from.from <= to.from;
  const bottom = downward ? to : from;
  const left = Math.min(anchorX, headX);
  const right = Math.max(anchorX, headX);
  const ranges: Range[] = [];
  for (let line: Line | null = downward ? from : to; line !== null; line = line.from >= bottom.from ? null : lineBelow(grid, line)) {
    const lo = closestOffset(grid, line, left);
    const hi = closestOffset(grid, line, right);
    ranges.push(headX < anchorX ? { anchor: hi, head: lo } : { anchor: lo, head: hi });
  }
  return normalize(ranges, downward ? ranges.length - 1 : 0);
}

export function scrollTarget(top: number, lineHeight: number, scrollTop: number, viewHeight: number): number {
  if (top < scrollTop + lineHeight) return Math.max(top - lineHeight * 2, 0);
  if (top + lineHeight > scrollTop + viewHeight - lineHeight) return top - viewHeight + lineHeight * 3;
  return scrollTop;
}

function mapPosition(changes: Change[], at: number): number {
  let delta = 0;
  for (const change of changes) {
    if (change.to <= at) delta += change.insert.length - (change.to - change.from);
    else if (change.from < at) return change.from + delta + change.insert.length;
    else break;
  }
  return at + delta;
}

function mergeChanges(changes: Change[]): Change[] {
  const sorted = [...changes].sort((a, b) => a.from - b.from || a.to - b.to);
  const merged: Change[] = [];
  for (const change of sorted) {
    const last = merged.at(-1);
    if (last !== undefined && change.from < last.to) last.to = Math.max(last.to, change.to);
    else merged.push({ ...change });
  }
  return merged;
}

function build(selection: Selection, raw: Change[]): Edit {
  const changes = mergeChanges(raw);
  const ranges = selection.ranges.map((range, index): Range => {
    const own = raw[index];
    const at = own === undefined ? end(range) : own.insert.length > 0 ? own.to : own.from;
    return cursor(mapPosition(changes, at));
  });
  return { changes, selection: normalize(ranges, selection.primary) };
}

export function typeText(selection: Selection, insert: string): Edit {
  return build(
    selection,
    selection.ranges.map((range) => ({ from: start(range), to: end(range), insert })),
  );
}

export function typeEach(selection: Selection, parts: string[]): Edit {
  return build(
    selection,
    selection.ranges.map((range, index) => ({ from: start(range), to: end(range), insert: parts[index] ?? "" })),
  );
}

export function replaceEach(selection: Selection, changes: Change[]): Edit {
  const ranges = changes.map((change): Range => ({ anchor: change.from, head: change.to }));
  const main = primaryRange(selection);
  const inside = changes.findIndex((change) => change.from <= main.head && main.head <= change.to);
  return build({ ranges, primary: inside < 0 ? changes.length - 1 : inside }, changes);
}

export function backspace(text: string, selection: Selection): Edit {
  return build(
    selection,
    selection.ranges.map((range) => {
      if (!isEmpty(range)) return { from: start(range), to: end(range), insert: "" };
      return { from: stepBack(text, range.head), to: range.head, insert: "" };
    }),
  );
}

export function deleteForward(text: string, selection: Selection): Edit {
  return build(
    selection,
    selection.ranges.map((range) => {
      if (!isEmpty(range)) return { from: start(range), to: end(range), insert: "" };
      return { from: range.head, to: stepForward(text, range.head), insert: "" };
    }),
  );
}

export function deleteToLineStart(text: string, selection: Selection): Edit {
  return build(
    selection,
    selection.ranges.map((range) => {
      if (!isEmpty(range)) return { from: start(range), to: end(range), insert: "" };
      const from = lineStart(text, range.head);
      return { from: from === range.head ? stepBack(text, from) : from, to: range.head, insert: "" };
    }),
  );
}

export function deleteWordBackward(text: string, selection: Selection): Edit {
  return build(
    selection,
    selection.ranges.map((range) => {
      if (!isEmpty(range)) return { from: start(range), to: end(range), insert: "" };
      let from = range.head;
      while (from > 0 && /\s/.test(text[from - 1] ?? "") && text[from - 1] !== "\n") from -= 1;
      const word = WORD.test(text[from - 1] ?? "");
      while (from > 0 && !/\s/.test(text[from - 1] ?? "") && WORD.test(text[from - 1] ?? "") === word) from -= 1;
      return { from: from === range.head ? stepBack(text, from) : from, to: range.head, insert: "" };
    }),
  );
}

export function selectedText(text: string, selection: Selection): string[] {
  return selection.ranges.map((range) => text.slice(start(range), end(range)));
}

export function apply(text: string, changes: Change[]): string {
  let out = "";
  let at = 0;
  for (const change of changes) {
    out += text.slice(at, change.from) + change.insert;
    at = change.to;
  }
  return out + text.slice(at);
}
