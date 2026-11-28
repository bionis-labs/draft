export const TAIL_MIN = 12;
export const TAIL_MAX = 28;

export interface SplitPath {
  head: string;
  tail: string;
}

export function splitPath(path: string): SplitPath {
  const nameStart = Math.max(path.lastIndexOf("/"), path.lastIndexOf("\\")) + 1;
  const nameLength = path.length - nameStart;
  const tailLength = Math.min(TAIL_MAX, Math.max(TAIL_MIN, nameLength), path.length);
  const cut = path.length - tailLength;
  return { head: path.slice(0, cut), tail: path.slice(cut) };
}
