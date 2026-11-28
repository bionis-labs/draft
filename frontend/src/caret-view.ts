import { barFor, caretBox } from "./caret.ts";

const IDLE_MS = 600;
const RAPID_MS = 90;

export interface CaretView {
  refresh(): void;
  snap(): void;
}

export function createCaretView(note: HTMLTextAreaElement, bar: HTMLElement, suspended: () => boolean): CaretView {
  let queued = 0;
  let idleTimer = 0;
  let snapNext = true;
  let lastMove = 0;

  function place(): void {
    queued = 0;
    const collapsed = note.selectionStart === note.selectionEnd;
    if (document.activeElement !== note || !collapsed || note.readOnly || suspended()) {
      hide();
      return;
    }
    const field = note.getBoundingClientRect();
    const style = getComputedStyle(note);
    const placed = barFor(caretBox(note), field, parseFloat(style.fontSize) || 16, document.documentElement.dataset.code === "true");
    if (!placed.visible) {
      hide();
      return;
    }
    const now = performance.now();
    const rapid = now - lastMove < RAPID_MS;
    lastMove = now;
    if (bar.hidden || snapNext || rapid) bar.dataset.snap = "";
    else delete bar.dataset.snap;
    bar.style.height = `${placed.height}px`;
    bar.style.transform = `translate(${placed.x - field.left}px, ${placed.y - field.top}px)`;
    bar.hidden = false;
    snapNext = false;
  }

  function hide(): void {
    bar.hidden = true;
    snapNext = true;
  }

  function wake(): void {
    delete bar.dataset.idle;
    window.clearTimeout(idleTimer);
    idleTimer = window.setTimeout(() => (bar.dataset.idle = ""), IDLE_MS);
  }

  function refresh(): void {
    wake();
    if (queued === 0) queued = requestAnimationFrame(place);
  }

  document.addEventListener("selectionchange", refresh);
  note.addEventListener("input", refresh);
  note.addEventListener("scroll", refresh);
  note.addEventListener("focus", refresh);
  note.addEventListener("blur", refresh);
  new ResizeObserver(refresh).observe(note);

  return {
    refresh,
    snap() {
      snapNext = true;
      refresh();
    },
  };
}
