import type { Format } from "../bindings/github.com/bionis-labs/draft/drivers/desktop/index.ts";
import { placePalette } from "./anchor.ts";
import {
  chordText,
  countText,
  emptyText,
  filterItems,
  closesFirst,
  itemsFor,
  placeholders,
  titles,
  withTypedPath,
  type Command,
  type DestroyedPage,
  type Item,
  type Level,
  type PageState,
} from "./commands.ts";
import { actionFor } from "./keys.ts";
import { messageOf } from "./messages.ts";
import { mac } from "./platform.ts";
import { shortcutFromEvent } from "./shortcut.ts";

export interface PaletteDeps {
  note: HTMLTextAreaElement;
  page(): PageState;
  destroyed(): Promise<DestroyedPage[]>;
  formats(): Format[];
  perform(command: Command): Promise<void>;
}

export interface Palette {
  open(): void;
  close(): void;
  isOpen(): boolean;
}

interface Remembered {
  start: number;
  end: number;
  direction: "forward" | "backward" | "none";
  scroll: number;
}


function find<T extends HTMLElement>(id: string): T {
  return document.getElementById(id) as T;
}

export function createPalette(deps: PaletteDeps): Palette {
  const root = find<HTMLDivElement>("palette");
  const input = find<HTMLInputElement>("palette-query");
  const crumb = find<HTMLSpanElement>("palette-crumb");
  const list = find<HTMLUListElement>("palette-list");
  const empty = find<HTMLParagraphElement>("palette-empty");
  const failure = find<HTMLParagraphElement>("palette-error");
  const count = find<HTMLParagraphElement>("palette-count");

  let isShown = false;
  let pointer = { x: -1, y: -1 };
  let busy = false;
  let level: Level = "commands";
  let active = 0;
  let shown: Item[] = [];
  let destroyed: DestroyedPage[] = [];
  let remembered: Remembered = { start: 0, end: 0, direction: "none", scroll: 0 };

  function showError(message: string): void {
    failure.textContent = message;
    failure.hidden = false;
  }

  function clearError(): void {
    failure.textContent = "";
    failure.hidden = true;
  }

  function optionId(index: number): string {
    return `palette-option-${index}`;
  }

  function setActive(index: number): void {
    if (index === active || shown.length === 0) return;
    list.children[active]?.setAttribute("aria-selected", "false");
    active = index;
    const option = list.children[active];
    option?.setAttribute("aria-selected", "true");
    option?.scrollIntoView({ block: "nearest" });
    input.setAttribute("aria-activedescendant", optionId(active));
  }

  function optionFor(item: Item, index: number): HTMLLIElement {
    const option = document.createElement("li");
    option.id = optionId(index);
    option.className = "option";
    option.setAttribute("role", "option");
    option.setAttribute("aria-selected", String(index === active));
    if (item.gap) option.dataset.gap = "";

    const label = document.createElement("span");
    label.className = "option-label";
    label.textContent = item.label;
    if (item.detail !== undefined && item.detail !== "") {
      const detail = document.createElement("span");
      detail.className = "option-detail";
      detail.textContent = item.detail;
      label.append(detail);
    }
    if (item.description !== undefined) option.title = item.description;

    const meta = document.createElement("span");
    meta.className = "option-meta";
    if (item.chord !== undefined) {
      const key = document.createElement("kbd");
      key.textContent = chordText(item.chord, mac);
      meta.append(key);
    } else {
      meta.textContent = item.hint ?? "";
    }

    option.append(label, meta);
    option.addEventListener("mousemove", (event) => {
      const moved = event.clientX !== pointer.x || event.clientY !== pointer.y;
      pointer = { x: event.clientX, y: event.clientY };
      if (moved) setActive(index);
    });
    option.addEventListener("click", () => void choose(item));
    return option;
  }

  function render(): void {
    const title = titles[level];
    input.setAttribute("aria-label", title);
    input.placeholder = placeholders[level];
    crumb.hidden = level === "commands";
    crumb.textContent = title;

    const sources = { destroyed, formats: deps.formats() };
    const matches = filterItems(itemsFor(level, deps.page(), sources), input.value);
    shown = level === "commands" ? withTypedPath(matches, input.value) : matches;
    active = Math.min(active, Math.max(shown.length - 1, 0));
    list.replaceChildren(...shown.map(optionFor));
    list.toggleAttribute("data-grouped", level === "commands" && input.value.trim() === "");
    list.hidden = shown.length === 0;
    empty.hidden = shown.length > 0;
    empty.textContent = emptyText(level, input.value);
    input.setAttribute("aria-expanded", String(shown.length > 0));
    if (shown.length > 0) input.setAttribute("aria-activedescendant", optionId(active));
    else input.removeAttribute("aria-activedescendant");
    list.children[active]?.scrollIntoView({ block: "nearest" });
    count.textContent = countText(title, shown.length);
  }

  function place(): void {
    const placed = placePalette({ width: window.innerWidth, height: window.innerHeight });
    root.style.left = `${placed.left}px`;
    root.style.width = `${placed.width}px`;
    root.style.maxHeight = `${placed.maxHeight}px`;
    root.style.top = `${placed.top}px`;
  }

  async function enter(next: Level): Promise<void> {
    clearError();
    if (next === "destroyed") {
      try {
        destroyed = await deps.destroyed();
      } catch (error) {
        showError(messageOf(error));
        return;
      }
    }
    level = next;
    active = 0;
    input.value = "";
    render();
    input.focus();
  }

  async function run(command: Command): Promise<void> {
    busy = true;
    clearError();
    if (closesFirst(command)) close(false);
    try {
      await deps.perform(command);
      if (command.kind === "restore") {
        destroyed = await deps.destroyed();
        render();
      } else {
        close(document.activeElement === input);
      }
    } catch (error) {
      showError(messageOf(error));
    } finally {
      busy = false;
    }
  }

  async function choose(item: Item | undefined): Promise<void> {
    if (item === undefined || busy) return;
    if ("step" in item.choice) await enter(item.choice.step);
    else await run(item.choice.run);
  }

  function close(restore: boolean): void {
    if (!isShown) return;
    isShown = false;
    root.removeAttribute("data-open");
    root.inert = true;
    input.value = "";
    if (restore) {
      deps.note.focus({ preventScroll: true });
      deps.note.setSelectionRange(remembered.start, remembered.end, remembered.direction);
      deps.note.scrollTop = remembered.scroll;
    }
  }

  function open(): void {
    if (isShown) return;
    isShown = true;
    const { note } = deps;
    remembered = {
      start: note.selectionStart,
      end: note.selectionEnd,
      direction: note.selectionDirection ?? "none",
      scroll: note.scrollTop,
    };
    level = "commands";
    active = 0;
    destroyed = [];
    input.value = "";
    clearError();
    render();
    place();
    root.inert = false;
    root.setAttribute("data-open", "");
    input.focus();
  }

  function move(step: 1 | -1): void {
    if (shown.length > 0) setActive((active + step + shown.length) % shown.length);
  }

  function record(event: KeyboardEvent): void {
    event.preventDefault();
    event.stopPropagation();
    if (event.key === "Escape") {
      void enter("commands");
      return;
    }
    const shortcut = shortcutFromEvent(event);
    if (shortcut === null) return;
    void run({ kind: "setSummon", which: level === "recordCenter" ? "center" : "slab", shortcut });
  }

  input.addEventListener("keydown", (event) => {
    if (event.isComposing) return;
    if (level === "recordCenter" || level === "recordSlab") {
      record(event);
      return;
    }
    if (event.key === "Escape" || actionFor(event) === "palette") {
      event.preventDefault();
      event.stopPropagation();
      close(true);
    } else if (actionFor(event) === "browsePages") {
      event.preventDefault();
      event.stopPropagation();
      void choose(shown.find((item) => "run" in item.choice && item.choice.run.kind === "find"));
    } else if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      move(event.key === "ArrowDown" ? 1 : -1);
    } else if (event.key === "Enter") {
      event.preventDefault();
      event.stopPropagation();
      void choose(shown[active]);
    } else if (event.key === "Backspace" && input.value === "" && level !== "commands") {
      event.preventDefault();
      void enter("commands");
    } else if (event.key === "Tab") {
      event.preventDefault();
    }
  });

  input.addEventListener("input", () => {
    clearError();
    active = 0;
    render();
  });

  input.addEventListener("blur", (event) => {
    if (isShown && !busy) close(event.relatedTarget === null);
  });

  root.addEventListener("mousedown", (event) => {
    if (event.target !== input) event.preventDefault();
  });

  return { open, close: () => close(true), isOpen: () => isShown };
}
