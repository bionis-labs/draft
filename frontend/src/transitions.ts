import { play, reducedMotion } from "./animate.ts";
import {
  DURATION,
  type Direction,
  fadeIn,
  fadeOut,
  riseIn,
  sinkOut,
  turnIn,
  turnOut,
} from "./motion.ts";

const OVERDUE_MS = 100;

export interface Exit {
  node: Element;
  frames: Keyframe[];
}

export interface Transitions {
  turn(direction: Direction, mutate: () => void): void;
  rise(mutate: () => void): void;
  fade(mutate: () => void): void;
  sink(rows: readonly Exit[]): Promise<void>;
  release(): void;
}

export function createTransitions(note: HTMLTextAreaElement, ghosts: HTMLElement, highlight: HTMLElement): Transitions {
  let held: Animation[] = [];

  function release(): void {
    for (const animation of held) animation.cancel();
    held = [];
  }

  function ghost(): HTMLElement | null {
    if (reducedMotion() || held.length > 0) return null;
    const layer = document.createElement("div");
    layer.className = "ghost";
    const text = document.createElement("pre");
    text.className = "ghost-text";
    text.style.width = `${note.clientWidth}px`;
    text.style.transform = `translateY(${-note.scrollTop}px)`;
    const face = getComputedStyle(note);
    text.style.fontFamily = face.fontFamily;
    text.style.fontSize = face.fontSize;
    text.style.lineHeight = face.lineHeight;
    if (document.documentElement.getAttribute("data-code") === "true") text.innerHTML = highlight.innerHTML;
    else text.textContent = note.value;
    layer.append(text);
    ghosts.append(layer);
    return layer;
  }

  function swap(out: Keyframe[] | null, arriving: Keyframe[], duration: number, mutate: () => void): void {
    const leaving = out === null ? null : ghost();
    release();
    mutate();
    if (leaving !== null && out !== null) {
      const run = play(leaving, out, duration, "forwards");
      if (run === null) leaving.remove();
      else void run.finished.then(() => leaving.remove(), () => leaving.remove());
    }
    play(note, arriving, duration);
  }

  return {
    turn: (direction, mutate) => swap(turnOut(direction), turnIn(direction), DURATION.turn, mutate),
    rise: (mutate) => swap(fadeOut, riseIn, DURATION.rise, mutate),
    fade: (mutate) => swap(null, fadeIn, DURATION.rise, mutate),
    async sink(rows) {
      release();
      const runs = [play(note, sinkOut, DURATION.sink, "forwards")];
      for (const row of rows) runs.push(play(row.node, row.frames, DURATION.sink, "forwards"));
      held = runs.filter((run): run is Animation => run !== null);
      const finished = Promise.all(held.map((run) => run.finished));
      const overdue = new Promise((resolve) => setTimeout(resolve, DURATION.sink + OVERDUE_MS));
      await Promise.race([finished, overdue]).catch(() => undefined);
    },
    release,
  };
}
