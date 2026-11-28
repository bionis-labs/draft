export interface Caret {
  x: number;
  y: number;
  height: number;
}

export interface Viewport {
  width: number;
  height: number;
}

export interface Placed {
  left: number;
  top: number;
  width: number;
  maxHeight: number;
}

const margin = 12;
const widest = 340;
const tallest = 400;
const shortest = 160;
const riseShare = 0.16;

function clamp(value: number, low: number, high: number): number {
  return Math.min(Math.max(value, low), Math.max(low, high));
}

export function placePalette(viewport: Viewport): Placed {
  const width = Math.min(widest, viewport.width - 2 * margin);
  const top = Math.max(margin, Math.round(viewport.height * riseShare));
  return {
    left: Math.round((viewport.width - width) / 2),
    top,
    width,
    maxHeight: clamp(viewport.height - top - margin, shortest, tallest),
  };
}
