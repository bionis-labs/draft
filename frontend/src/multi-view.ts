import { barFor } from "./caret.ts";
import { caretActionFor } from "./keys.ts";
import {
  addVertical,
  backspace,
  columnSelect,
  cursor,
  deleteForward,
  deleteToLineStart,
  deleteWordBackward,
  duplicateLines,
  end,
  isEmpty,
  lineEnd,
  lineStart,
  moveHorizontal,
  moveVertical,
  normalize,
  offsetNear,
  primaryRange,
  replaceEach,
  scrollTarget,
  selectAllMatches,
  selectedText,
  single,
  start,
  typeEach,
  typeText,
  visibleSpan,
  type Change,
  type Edit,
  type Range,
  type Selection,
} from "./multi-engine.ts";
import { History, type StepKind } from "./multi-history.ts";
import { createMirror, type Measured, type Mirror } from "./multi-mirror.ts";
import type { Range as Bounds } from "./scopes.ts";

const IDLE_MS = 600;
const RAPID_MS = 90;
const UNDO_GUARD = 4096;

export interface MultiLayers {
  selections: HTMLElement;
  carets: HTMLElement;
}

export interface Replacement extends Bounds {
  text: string;
}

export interface MultiCaret {
  active(): boolean;
  selections(): Bounds[];
  replaceAll(replacements: Replacement[]): void;
  collapse(): void;
  reset(): void;
}

function pooled(pool: HTMLElement[], index: number, parent: HTMLElement, className: string): HTMLElement {
  let element = pool[index];
  if (element === undefined) {
    element = document.createElement("i");
    element.className = className;
    parent.append(element);
    pool.push(element);
  }
  element.hidden = false;
  return element;
}

function hideFrom(pool: HTMLElement[], used: number): void {
  for (let i = used; i < pool.length; i += 1) (pool[i] as HTMLElement).hidden = true;
}

function firstEndingAfter(ranges: Range[], from: number): number {
  let lo = 0;
  let hi = ranges.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (end(ranges[mid] as Range) < from) lo = mid + 1;
    else hi = mid;
  }
  return lo;
}

function countText(count: number): string {
  return count === 1 ? "1 caret" : `${count} carets`;
}

export function createMultiCaret(note: HTMLTextAreaElement, layers: MultiLayers, tell: (text: string) => void): MultiCaret {
  let mirror: Mirror | null = null;
  let selection: Selection = single(cursor(0));
  let known = "";
  let expected = { start: 0, end: 0 };
  let committing = false;
  let replaying = false;
  let emitting = false;
  let composing = false;
  let valueBeforeHistory = "";
  let queued = 0;
  let idleTimer = 0;
  let lastMove = 0;
  let drawn = 0;
  let announced = 1;
  let drag: { anchor: number; x: number; base: Selection } | null = null;
  const history = new History();
  const bars: HTMLElement[] = [];
  const boxes: HTMLElement[] = [];

  const multi = (): boolean => selection.ranges.length > 1;

  function measure(): Measured {
    mirror ??= createMirror(note);
    return mirror.measure();
  }

  function nativeRange(): Range {
    const lo = note.selectionStart;
    const hi = note.selectionEnd;
    return note.selectionDirection === "backward" ? { anchor: hi, head: lo } : { anchor: lo, head: hi };
  }

  function currentSelection(): Selection {
    return multi() ? selection : single(nativeRange());
  }

  function wake(): void {
    delete layers.carets.dataset.idle;
    window.clearTimeout(idleTimer);
    idleTimer = window.setTimeout(() => (layers.carets.dataset.idle = ""), IDLE_MS);
  }

  function schedule(): void {
    wake();
    if (queued === 0) queued = requestAnimationFrame(draw);
  }

  function reportCount(): void {
    const count = multi() ? selection.ranges.length : 1;
    if (count === announced) return;
    announced = count;
    tell(countText(count));
  }

  function setSelection(next: Selection): void {
    selection = next;
    known = note.value;
    const main = primaryRange(next);
    expected = { start: start(main), end: end(main) };
    note.setSelectionRange(expected.start, expected.end, main.head < main.anchor ? "backward" : "forward");
    reportCount();
    schedule();
  }

  function collapse(): void {
    if (multi()) setSelection(single(primaryRange(selection)));
  }

  function collapseToNative(): void {
    if (!multi()) return;
    selection = single(nativeRange());
    expected = { start: note.selectionStart, end: note.selectionEnd };
    reportCount();
    schedule();
  }

  function drop(): boolean {
    if (!multi() || note.value === known) return false;
    collapse();
    return true;
  }

  function draw(): void {
    queued = 0;
    if (!multi()) {
      hideFrom(bars, 0);
      hideFrom(boxes, 0);
      drawn = 0;
      return;
    }
    if (drop()) return;
    const measured = measure();
    const field = note.getBoundingClientRect();
    const fontSize = parseFloat(getComputedStyle(note).fontSize) || 16;
    const code = document.documentElement.dataset.code === "true";
    const span = visibleSpan(measured.grid, field.top - measured.origin.top, field.bottom - measured.origin.top);
    const now = performance.now();
    const snap = now - lastMove < RAPID_MS || selection.ranges.length !== drawn;
    lastMove = now;
    const focused = document.activeElement === note;
    const { ranges, primary } = selection;
    let usedBars = 0;
    let usedBoxes = 0;
    for (let i = firstEndingAfter(ranges, span.from); i < ranges.length; i += 1) {
      const range = ranges[i] as Range;
      if (start(range) > span.to) break;
      if (!isEmpty(range)) {
        if (i === primary) continue;
        for (const rect of measured.spans(start(range), end(range))) {
          const box = pooled(boxes, usedBoxes, layers.selections, "msel-box");
          usedBoxes += 1;
          box.style.cssText = `transform:translate(${rect.left - field.left}px,${rect.top - field.top}px);width:${Math.max(rect.width, 5)}px;height:${rect.height}px`;
        }
        continue;
      }
      if (!focused) continue;
      const box = measured.caret(range.head);
      if (box === null) continue;
      const placed = barFor(box, field, fontSize, code);
      if (!placed.visible) continue;
      const bar = pooled(bars, usedBars, layers.carets, "mcaret");
      usedBars += 1;
      bar.toggleAttribute("data-snap", snap);
      bar.style.height = `${placed.height}px`;
      bar.style.transform = `translate(${placed.x - field.left}px, ${placed.y - field.top}px)`;
    }
    hideFrom(bars, usedBars);
    hideFrom(boxes, usedBoxes);
    drawn = ranges.length;
  }

  function scrollMainIntoView(): void {
    const measured = measure();
    const box = measured.caret(primaryRange(selection).head);
    if (box === null) return;
    note.scrollTop = scrollTarget(box.y - measured.origin.top, measured.lineHeight, note.scrollTop, note.clientHeight);
  }

  function place(next: Selection): void {
    setSelection(next);
    scrollMainIntoView();
  }

  function emit(inputType: string): void {
    emitting = true;
    note.dispatchEvent(new InputEvent("input", { bubbles: true, inputType }));
    emitting = false;
  }

  function execute(change: Change): void {
    note.setSelectionRange(change.from, change.to);
    const done = change.insert === "" ? document.execCommand("delete") : document.execCommand("insertText", false, change.insert);
    if (done) return;
    note.setRangeText(change.insert, change.from, change.to, "end");
    note.dispatchEvent(new Event("input", { bubbles: true }));
  }

  function commit(edit: Edit, kind: StepKind = "other"): void {
    const text = note.value;
    const live = edit.changes.filter((change) => change.from !== change.to || change.insert !== "");
    if (live.length === 0) {
      place(edit.selection);
      return;
    }
    const before = currentSelection();
    const scroll = note.scrollTop;
    committing = true;
    for (let i = live.length - 1; i >= 0; i -= 1) execute(live[i] as Change);
    committing = false;
    note.scrollTop = scroll;
    const after = note.value;
    history.record({ kind, time: performance.now(), beforeValue: text, afterValue: after, before, after: edit.selection });
    mirror?.patch(text, live, after);
    emit("insertText");
    place(edit.selection);
  }

  function replay(redo: boolean): boolean {
    const plan = history.replay(redo, valueBeforeHistory);
    if (plan === null) return false;
    replaying = true;
    for (let guard = 0; note.value !== plan.goal && guard < UNDO_GUARD; guard += 1) document.execCommand(redo ? "redo" : "undo");
    replaying = false;
    emit("");
    place(plan.selection);
    return true;
  }

  function insertTab(): void {
    if (document.execCommand("insertText", false, "\t")) return;
    note.setRangeText("\t", note.selectionStart, note.selectionEnd, "end");
    note.dispatchEvent(new Event("input", { bubbles: true }));
  }

  note.addEventListener("keydown", (event) => {
    if (composing || event.isComposing) return;
    drop();
    const command = event.metaKey || event.ctrlKey;
    const action = caretActionFor(event);
    if (action !== null) {
      event.preventDefault();
      if (action === "duplicateLines") {
        if (!multi()) commit(duplicateLines(note.value, nativeRange()));
      } else if (action === "selectAll") place(selectAllMatches(note.value, currentSelection()));
      else place(addVertical(measure().grid, currentSelection(), action === "caretAbove" ? -1 : 1));
      return;
    }
    if (command && !event.shiftKey && !event.altKey && event.key.toLowerCase() === "x" && !multi() && note.selectionStart === note.selectionEnd) {
      const at = note.selectionStart;
      note.setSelectionRange(lineStart(note.value, at), Math.min(lineEnd(note.value, at) + 1, note.value.length));
      return;
    }
    const plain = !command && !event.altKey && !event.shiftKey;
    if (event.key === "Escape" && plain && multi()) {
      event.preventDefault();
      event.stopPropagation();
      place(single(primaryRange(selection)));
      return;
    }
    if (event.key === "Tab" && plain) {
      event.preventDefault();
      if (multi()) commit(typeText(selection, "\t"));
      else insertTab();
      return;
    }
    if (!multi() || event.altKey) return;
    const text = note.value;
    switch (event.key) {
      case "ArrowLeft":
      case "ArrowRight":
        event.preventDefault();
        place(moveHorizontal(text, selection, event.key === "ArrowLeft" ? -1 : 1, event.shiftKey, command));
        return;
      case "Home":
      case "End":
        event.preventDefault();
        place(moveHorizontal(text, selection, event.key === "Home" ? -1 : 1, event.shiftKey, true));
        return;
      case "ArrowUp":
      case "ArrowDown":
        if (command) return;
        event.preventDefault();
        place(moveVertical(measure().grid, selection, event.key === "ArrowUp" ? -1 : 1, event.shiftKey));
        return;
    }
  });

  note.addEventListener("beforeinput", (event) => {
    const kind = event.inputType;
    if (kind === "historyUndo" || kind === "historyRedo") {
      valueBeforeHistory = note.value;
      return;
    }
    if (committing || composing || event.isComposing || !multi() || drop()) return;
    const text = note.value;
    let edit: Edit;
    switch (kind) {
      case "insertText":
        if (event.data === null) {
          collapse();
          return;
        }
        event.preventDefault();
        commit(typeText(selection, event.data), "type");
        return;
      case "insertLineBreak":
      case "insertParagraph":
        edit = typeText(selection, "\n");
        break;
      case "deleteContentBackward":
        edit = backspace(text, selection);
        break;
      case "deleteContentForward":
        edit = deleteForward(text, selection);
        break;
      case "deleteWordBackward":
        edit = deleteWordBackward(text, selection);
        break;
      case "deleteSoftLineBackward":
      case "deleteHardLineBackward":
        edit = deleteToLineStart(text, selection);
        break;
      default:
        collapse();
        return;
    }
    event.preventDefault();
    commit(edit);
  });

  note.addEventListener("input", (event) => {
    const kind = (event as InputEvent).inputType;
    if (kind === "historyUndo" || kind === "historyRedo") {
      if (!history.isEmpty() && replay(kind === "historyRedo")) return;
      collapseToNative();
      return;
    }
    if (!emitting) collapseToNative();
  });

  window.addEventListener(
    "input",
    (event) => {
      if (event.target === note && (committing || replaying)) event.stopImmediatePropagation();
    },
    true,
  );

  note.addEventListener("compositionstart", () => {
    composing = true;
    collapse();
  });

  note.addEventListener("compositionend", () => {
    composing = false;
  });

  note.addEventListener("copy", (event) => {
    if (!multi()) return;
    event.preventDefault();
    event.clipboardData?.setData("text/plain", selectedText(note.value, selection).join("\n"));
  });

  note.addEventListener("cut", (event) => {
    if (!multi()) return;
    event.preventDefault();
    event.clipboardData?.setData("text/plain", selectedText(note.value, selection).join("\n"));
    commit(typeText(selection, ""));
  });

  note.addEventListener("paste", (event) => {
    if (!multi()) return;
    event.preventDefault();
    const clip = (event.clipboardData?.getData("text/plain") ?? "").replace(/\r\n/g, "\n");
    const parts = clip.split("\n");
    commit(parts.length === selection.ranges.length ? typeEach(selection, parts) : typeText(selection, clip));
  });

  document.addEventListener("selectionchange", () => {
    if (!multi() || committing || replaying || document.activeElement !== note) return;
    if (note.selectionStart === expected.start && note.selectionEnd === expected.end) return;
    collapseToNative();
  });

  function pointer(measured: Measured, event: MouseEvent): { x: number; y: number; offset: number } {
    const box = note.getBoundingClientRect();
    const x = Math.min(Math.max(event.clientX, box.left + 1), box.right - 20) - measured.origin.left;
    const y = Math.min(Math.max(event.clientY, box.top + 1), box.bottom - 1) - measured.origin.top;
    return { x, y, offset: offsetNear(measured.grid, x, y) };
  }

  note.addEventListener("mousedown", (event) => {
    if (event.button !== 0) return;
    if (!event.altKey) {
      collapse();
      return;
    }
    event.preventDefault();
    note.focus({ preventScroll: true });
    const point = pointer(measure(), event);
    const base = currentSelection();
    drag = { anchor: point.offset, x: point.x, base };
    const ranges = [...base.ranges, cursor(point.offset)];
    setSelection(normalize(ranges, ranges.length - 1));
  });

  document.addEventListener("mousemove", (event) => {
    if (drag === null) return;
    const measured = measure();
    const point = pointer(measured, event);
    if (point.offset === drag.anchor) {
      const ranges = [...drag.base.ranges, cursor(drag.anchor)];
      setSelection(normalize(ranges, ranges.length - 1));
      return;
    }
    setSelection(columnSelect(measured.grid, drag.anchor, point.offset, drag.x, point.x));
  });

  document.addEventListener("mouseup", () => {
    drag = null;
  });

  note.addEventListener("scroll", () => {
    if (multi()) schedule();
  });
  note.addEventListener("focus", () => {
    if (multi()) schedule();
  });
  note.addEventListener("blur", () => {
    if (multi()) schedule();
  });
  window.addEventListener("blur", collapse);
  new ResizeObserver(() => {
    if (multi()) schedule();
  }).observe(note);

  return {
    active: multi,
    selections: () => currentSelection().ranges.map((range) => ({ start: start(range), end: end(range) })),
    replaceAll(replacements) {
      const changes = replacements.map((item): Change => ({ from: item.start, to: item.end, insert: item.text }));
      note.focus({ preventScroll: true });
      commit(replaceEach(currentSelection(), changes));
    },
    collapse,
    reset() {
      collapse();
      history.clear();
    },
  };
}
