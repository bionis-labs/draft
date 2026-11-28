import type { Summary } from "../bindings/github.com/bionis-labs/draft/drivers/desktop/index.ts";
import { byId } from "./dom.ts";
import { columnCount, gridStep, resultText } from "./grid.ts";
import { applyPageLook, effectiveLook } from "./looks.ts";
import { accessibleName, pageName } from "./marks.ts";
import { messageOf } from "./messages.ts";
import { bodyLines, fileName } from "./preview.ts";

const SEARCH_DELAY_MS = 80;
const PREVIEW_LINES = 3;

export interface FinderDeps {
  find(query: string): Promise<Summary[]>;
  currentId(): string | null;
  defaultLook(): string;
  open(id: string): void;
  background: readonly HTMLElement[];
  restoreFocus(): void;
}

export interface Finder {
  open(): Promise<void>;
  close(restoreFocus: boolean): void;
  isOpen(): boolean;
}

function mark(shape: "pin" | "file"): HTMLElement {
  const node = document.createElement("span");
  node.className = "card-mark";
  node.dataset.shape = shape;
  return node;
}

export function createFinder(deps: FinderDeps): Finder {
  const root = byId("finder", HTMLElement);
  const input = byId("finder-query", HTMLInputElement);
  const grid = byId("finder-grid", HTMLElement);
  const empty = byId("finder-empty", HTMLElement);
  const count = byId("finder-count", HTMLElement);

  let shown = false;
  let results: Summary[] = [];
  let active = 0;
  let timer = 0;
  let request = 0;

  function cardFor(summary: Summary, index: number): HTMLElement {
    const card = document.createElement("div");
    card.id = `finder-card-${index}`;
    card.className = "card";
    card.dataset.index = String(index);
    applyPageLook(card, effectiveLook(summary.look, deps.defaultLook()));
    card.setAttribute("role", "option");
    card.setAttribute("aria-selected", String(index === active));
    card.setAttribute("aria-label", accessibleName(summary));

    const title = document.createElement("strong");
    title.className = "card-title";
    title.textContent = pageName(summary.title);
    const preview = document.createElement("span");
    preview.className = "card-preview";
    preview.textContent = bodyLines(summary.preview, summary.title).slice(0, PREVIEW_LINES).join("\n");
    const marks = document.createElement("span");
    marks.className = "card-marks";
    if (summary.pinned) marks.append(mark("pin"));
    if (summary.file !== "") {
      const name = document.createElement("span");
      name.className = "card-file";
      name.textContent = fileName(summary.file);
      marks.append(mark("file"), name);
    }
    card.append(title, preview, marks);
    return card;
  }

  function paint(): void {
    Array.from(grid.children).forEach((card, index) => card.setAttribute("aria-selected", String(index === active)));
    const card = grid.children[active];
    if (card === undefined) {
      input.removeAttribute("aria-activedescendant");
      return;
    }
    card.scrollIntoView({ block: "nearest" });
    input.setAttribute("aria-activedescendant", card.id);
  }

  function render(problem = ""): void {
    grid.replaceChildren(...results.map(cardFor));
    grid.hidden = results.length === 0;
    empty.hidden = results.length > 0;
    empty.textContent = problem !== "" ? problem : input.value.trim() === "" ? "There are no pages yet." : "No page has that. Check the spelling or try fewer letters.";
    count.textContent = resultText(results.length);
    input.setAttribute("aria-expanded", String(results.length > 0));
    paint();
  }

  async function load(query: string, keep: string | null): Promise<void> {
    const mine = ++request;
    try {
      const found = await deps.find(query);
      if (mine !== request) return;
      results = found;
      active = Math.max(0, results.findIndex((summary) => summary.id === keep));
      render();
    } catch (error) {
      if (mine !== request) return;
      results = [];
      render(messageOf(error));
    }
  }

  async function openActive(): Promise<void> {
    if (timer !== 0) {
      window.clearTimeout(timer);
      timer = 0;
      await load(input.value, null);
    }
    const summary = results[active];
    if (summary === undefined) return;
    close(false);
    deps.open(summary.id);
  }

  function close(restoreFocus: boolean): void {
    if (!shown) return;
    shown = false;
    window.clearTimeout(timer);
    timer = 0;
    request += 1;
    root.removeAttribute("data-open");
    root.inert = true;
    for (const node of deps.background) node.inert = false;
    if (restoreFocus) deps.restoreFocus();
  }

  input.addEventListener("input", () => {
    window.clearTimeout(timer);
    timer = window.setTimeout(() => {
      timer = 0;
      void load(input.value, null);
    }, SEARCH_DELAY_MS);
  });

  input.addEventListener("keydown", (event) => {
    if (event.isComposing) return;
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      close(true);
    } else if (event.key === "Enter") {
      event.preventDefault();
      event.stopPropagation();
      void openActive();
    } else if (event.key === "Tab") {
      event.preventDefault();
    } else if (event.key.startsWith("Arrow")) {
      const tops = Array.from(grid.children, (card) => (card instanceof HTMLElement ? card.offsetTop : 0));
      const next = gridStep(event.key, active, results.length, columnCount(tops));
      if (next === null) return;
      event.preventDefault();
      active = next;
      paint();
    }
  });

  root.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || event.target === input) return;
    event.preventDefault();
    event.stopPropagation();
    close(true);
  });

  root.addEventListener("mousedown", (event) => {
    if (event.target !== input) event.preventDefault();
  });

  grid.addEventListener("mousemove", (event) => {
    const card = event.target instanceof Element ? event.target.closest<HTMLElement>(".card") : null;
    const index = Number(card?.dataset.index);
    if (card !== null && Number.isInteger(index) && index !== active) {
      active = index;
      paint();
    }
  });

  grid.addEventListener("click", (event) => {
    const card = event.target instanceof Element ? event.target.closest<HTMLElement>(".card") : null;
    const index = Number(card?.dataset.index);
    if (card === null || !Number.isInteger(index)) return;
    active = index;
    void openActive();
  });

  return {
    async open() {
      if (shown) return;
      input.value = "";
      await load("", deps.currentId());
      shown = true;
      for (const node of deps.background) node.inert = true;
      root.inert = false;
      root.setAttribute("data-open", "");
      input.focus({ preventScroll: true });
      paint();
    },
    close,
    isOpen: () => shown,
  };
}
