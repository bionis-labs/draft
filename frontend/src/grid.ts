export function columnCount(tops: readonly number[]): number {
  if (tops.length === 0) return 1;
  return tops.filter((top) => top === tops[0]).length;
}

export function gridStep(key: string, active: number, count: number, columns: number): number | null {
  if (count === 0) return null;
  const last = count - 1;
  switch (key) {
    case "ArrowLeft":
      return Math.max(0, active - 1);
    case "ArrowRight":
      return Math.min(last, active + 1);
    case "ArrowUp":
      return active - columns < 0 ? active : active - columns;
    case "ArrowDown": {
      if (active + columns <= last) return active + columns;
      const lastRowStart = Math.floor(last / columns) * columns;
      return active >= lastRowStart ? active : last;
    }
    case "Home":
      return 0;
    case "End":
      return last;
  }
  return null;
}

export function resultText(count: number): string {
  if (count === 0) return "No pages found";
  return count === 1 ? "1 page" : `${count} pages`;
}
