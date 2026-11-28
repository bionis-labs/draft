export const GLIDE = "cubic-bezier(0.65, 0, 0.35, 1)";

export const DURATION = { turn: 120, rise: 160, sink: 160, settle: 160, summon: 160 } as const;

export type Direction = 1 | -1;

const SLIDE = 18;
const LIFT = 14;

export function turnDirection(ids: readonly string[], from: string | null, to: string): Direction {
  const start = from === null ? -1 : ids.indexOf(from);
  return ids.indexOf(to) >= start ? 1 : -1;
}

export const fadeIn: Keyframe[] = [{ opacity: 0 }, { opacity: 1 }];

export const fadeOut: Keyframe[] = [{ opacity: 1 }, { opacity: 0 }];

export function turnIn(direction: Direction): Keyframe[] {
  return [
    { transform: `translateX(${direction * SLIDE}px)`, opacity: 0 },
    { transform: "translateX(0)", opacity: 1 },
  ];
}

export function turnOut(direction: Direction): Keyframe[] {
  return [
    { transform: "translateX(0)", opacity: 1 },
    { transform: `translateX(${-direction * SLIDE}px)`, opacity: 0 },
  ];
}

export const riseIn: Keyframe[] = [
  { transform: `translateY(${LIFT}px)`, opacity: 0 },
  { transform: "translateY(0)", opacity: 1 },
];

export const sinkOut: Keyframe[] = [...riseIn].reverse();

export const tickSettleIn: Keyframe[] = [
  { transform: "translateX(10px)", opacity: 0 },
  { transform: "translateX(0)", opacity: 1 },
];

export const ribbonSettleIn: Keyframe[] = [
  { transform: "translateY(-60%)", opacity: 0 },
  { transform: "translateY(0)", opacity: 1 },
];

export function reversed(frames: readonly Keyframe[]): Keyframe[] {
  return [...frames].reverse();
}
