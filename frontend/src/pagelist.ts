export function neighbour(ids: readonly string[], current: string | null, step: 1 | -1): string | null {
  if (ids.length === 0) return null;
  const index = current === null ? -1 : ids.indexOf(current);
  if (index === -1) return ids[step === 1 ? 0 : ids.length - 1];
  return ids[Math.min(Math.max(index + step, 0), ids.length - 1)];
}

export function successor(ids: readonly string[], removed: string): string | null {
  const index = ids.indexOf(removed);
  const rest = ids.filter((id) => id !== removed);
  if (rest.length === 0) return null;
  return rest[Math.min(index, rest.length - 1)];
}

export interface Movable {
  id: string;
  pinned: boolean;
}

export function moveOptions(pages: readonly Movable[], currentId: string | null): { earlier: boolean; later: boolean } {
  const current = pages.find((page) => page.id === currentId);
  if (current === undefined) return { earlier: false, later: false };
  const group = pages.filter((page) => page.pinned === current.pinned);
  const index = group.findIndex((page) => page.id === current.id);
  return { earlier: index > 0, later: index < group.length - 1 };
}
