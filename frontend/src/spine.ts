import { neighbour } from "./pagelist.ts";

export const TICK_FULL = 26;
export const TICK_MIN = 12;
export const WHEEL_DEAD_ZONE = 4;
export const WHEEL_REST_MS = 110;

export interface SpineLayout {
  pitch: number;
  scrolls: boolean;
}

export interface ScrollWindow {
  index: number;
  pitch: number;
  height: number;
  scrollTop: number;
  count: number;
}

export function spineLayout(count: number, height: number): SpineLayout {
  const room = Math.max(0, height);
  if (count === 0) return { pitch: TICK_FULL, scrolls: false };
  const pitch = Math.min(TICK_FULL, Math.max(TICK_MIN, room / count));
  return { pitch, scrolls: count * pitch > room + 0.5 };
}

export function scrollTopFor(view: ScrollWindow): number {
  const top = view.index * view.pitch;
  const bottom = top + view.pitch;
  const furthest = Math.max(0, view.count * view.pitch - view.height);
  let scrollTop = view.scrollTop;
  if (top < scrollTop) scrollTop = top;
  else if (bottom > scrollTop + view.height) scrollTop = bottom - view.height;
  return Math.min(Math.max(scrollTop, 0), furthest);
}

export const DRAG_THRESHOLD = 5;

export interface Drag {
  start: number;
  first: number;
  last: number;
  pitch: number;
}

export function dragTarget(distance: number, drag: Drag): number {
  return Math.min(drag.last, Math.max(drag.first, drag.start + Math.round(distance / drag.pitch)));
}

export function dragOffset(index: number, drag: Drag, target: number): number {
  if (target > drag.start && index > drag.start && index <= target) return -drag.pitch;
  if (target < drag.start && index >= target && index < drag.start) return drag.pitch;
  return 0;
}

export function groupBounds(pinned: readonly boolean[], index: number): { first: number; last: number } {
  let first = index;
  let last = index;
  while (first > 0 && pinned[first - 1] === pinned[index]) first -= 1;
  while (last < pinned.length - 1 && pinned[last + 1] === pinned[index]) last += 1;
  return { first, last };
}

export function wheelStep(delta: number, sinceLastMs: number): 1 | -1 | 0 {
  if (Math.abs(delta) < WHEEL_DEAD_ZONE || sinceLastMs < WHEEL_REST_MS) return 0;
  return delta > 0 ? 1 : -1;
}

export function focusTarget(key: string, ids: readonly string[], focused: string | null): string | null {
  if (ids.length === 0) return null;
  if (key === "Home") return ids[0];
  if (key === "End") return ids[ids.length - 1];
  if (key === "ArrowDown") return neighbour(ids, focused, 1);
  if (key === "ArrowUp") return neighbour(ids, focused, -1);
  return null;
}
