export const RIBBON_FULL = 18;
export const RIBBON_MIN = 10;
export const RIBBON_GAP = 8;

export interface RibbonLayout {
  width: number;
  pitch: number;
}

export type LabelSide = "start" | "end";

export function ribbonLayout(count: number, area: number): RibbonLayout {
  const room = Math.max(0, area);
  if (count <= 1) return { width: RIBBON_FULL, pitch: RIBBON_FULL + RIBBON_GAP };
  const roomy = (room - (count - 1) * RIBBON_GAP) / count;
  if (roomy >= RIBBON_FULL) return { width: RIBBON_FULL, pitch: RIBBON_FULL + RIBBON_GAP };
  if (roomy >= RIBBON_MIN) return { width: roomy, pitch: roomy + RIBBON_GAP };
  return { width: RIBBON_MIN, pitch: Math.max(0, (room - RIBBON_MIN) / (count - 1)) };
}

export function ribbonExtent(count: number, layout: RibbonLayout): number {
  return count === 0 ? 0 : (count - 1) * layout.pitch + layout.width;
}

export function ribbonOverlap(layout: RibbonLayout): number {
  return Math.max(0, layout.width - layout.pitch);
}

export function labelSide(index: number, layout: RibbonLayout, area: number): LabelSide {
  return index * layout.pitch + layout.width / 2 > area / 2 ? "end" : "start";
}
