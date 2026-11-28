import { GLIDE } from "./motion.ts";

const reduce = window.matchMedia("(prefers-reduced-motion: reduce)");

export function reducedMotion(): boolean {
  return reduce.matches;
}

export function play(node: Element, frames: Keyframe[], duration: number, fill: FillMode = "none"): Animation | null {
  if (reducedMotion()) return null;
  return node.animate(frames, { duration, easing: GLIDE, fill });
}
