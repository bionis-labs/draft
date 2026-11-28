import type { Measure as CaretMeasure } from "./caret.ts";
import type { Change, Grid } from "./multi-engine.ts";

export interface Span {
  left: number;
  top: number;
  width: number;
  height: number;
}

export interface Measured {
  grid: Grid;
  origin: { left: number; top: number };
  lineHeight: number;
  caret(offset: number): CaretMeasure | null;
  spans(from: number, to: number): Span[];
}

export interface Mirror {
  measure(): Measured;
  patch(before: string, changes: Change[], after: string): void;
}

export function createMirror(note: HTMLTextAreaElement): Mirror {
  const root = document.createElement("pre");
  root.className = "mirror mirror-live";
  root.setAttribute("aria-hidden", "true");
  const text = document.createTextNode("");
  const sampleText = document.createTextNode("x");
  const base = document.createElement("i");
  base.className = "mirror-base";
  const sample = document.createElement("span");
  sample.append(sampleText, base);
  root.append(text, sample);
  note.parentElement?.append(root);
  const probe = document.createRange();
  let value = "";

  function sync(): void {
    const current = note.value;
    if (current !== value) {
      value = current;
      text.data = `${current}\n`;
    }
    root.style.width = `${note.clientWidth}px`;
    root.style.transform = `translateY(${-note.scrollTop}px)`;
  }

  function charBox(at: number): { rect: DOMRect | undefined; onChar: boolean; afterChar: boolean } {
    const onChar = at < value.length && value[at] !== "\n";
    const afterChar = at > 0 && value[at - 1] !== "\n";
    const from = onChar || !afterChar ? at : at - 1;
    probe.setStart(text, from);
    probe.setEnd(text, from + 1);
    const rects = probe.getClientRects();
    return { rect: onChar || !afterChar ? rects[0] : rects[rects.length - 1], onChar, afterChar };
  }

  function edge(at: number): { x: number; top: number; height: number } | null {
    const { rect, onChar, afterChar } = charBox(at);
    if (rect === undefined) return null;
    return { x: onChar || !afterChar ? rect.left : rect.right, top: rect.top, height: rect.height };
  }

  return {
    measure() {
      sync();
      const origin = root.getBoundingClientRect();
      const style = getComputedStyle(note);
      const lineHeight = parseFloat(style.lineHeight) || 24;
      probe.setStart(sampleText, 0);
      probe.setEnd(sampleText, 1);
      const baselineShift = base.getBoundingClientRect().top - (probe.getClientRects()[0]?.top ?? 0);
      const grid: Grid = {
        length: value.length,
        gap: lineHeight / 2,
        probe(offset) {
          const found = edge(offset);
          return found === null ? { x: 0, y: 0 } : { x: found.x - origin.left, y: found.top + found.height / 2 - origin.top };
        },
      };
      return {
        grid,
        origin,
        lineHeight,
        caret(offset) {
          const found = edge(offset);
          return found === null ? null : { x: found.x, y: found.top, height: found.height, baseline: found.top + baselineShift };
        },
        spans(from, to) {
          probe.setStart(text, from);
          probe.setEnd(text, to);
          return Array.from(probe.getClientRects(), (rect) => ({ left: rect.left, top: rect.top, width: rect.width, height: rect.height }));
        },
      };
    },
    patch(before, changes, after) {
      if (value !== before) return;
      for (let i = changes.length - 1; i >= 0; i -= 1) {
        const change = changes[i] as Change;
        text.replaceData(change.from, change.to - change.from, change.insert);
      }
      value = after;
    },
  };
}
