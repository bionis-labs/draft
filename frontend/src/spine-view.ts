import type { Summary } from "../bindings/github.com/bionis-labs/draft/drivers/desktop/index.ts";
import { play } from "./animate.ts";
import { applyPageLook, effectiveLook } from "./looks.ts";
import { syncChildren } from "./keyed.ts";
import { accessibleName, markOf, pageName } from "./marks.ts";
import { DURATION, reversed, tickSettleIn } from "./motion.ts";
import { DRAG_THRESHOLD, dragOffset, dragTarget, focusTarget, groupBounds, scrollTopFor, spineLayout, wheelStep, type Drag } from "./spine.ts";
import type { Exit } from "./transitions.ts";

interface Tick {
  button: HTMLButtonElement;
  title: HTMLElement;
  chips: HTMLElement;
}

export interface SpineHandlers {
  select(id: string): void;
  turn(step: 1 | -1): void;
  move(id: string, step: number): void;
}

export interface SpineView {
  render(pages: readonly Summary[], currentId: string | null, defaultLook: string): void;
  settle(id: string): void;
  exiting(id: string): Exit[];
}

function createTick(id: string): Tick {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "tick";
  button.dataset.id = id;
  const mark = document.createElement("span");
  mark.className = "mark";
  mark.append(document.createElement("i"));
  const label = document.createElement("span");
  label.className = "label";
  const title = document.createElement("span");
  title.className = "label-text";
  const chips = document.createElement("span");
  chips.className = "chips";
  label.append(title, chips);
  button.append(mark, label);
  return { button, title, chips };
}

function chip(text: string): HTMLElement {
  const node = document.createElement("span");
  node.className = "chip";
  node.textContent = text;
  return node;
}

export function createSpine(host: HTMLElement, handlers: SpineHandlers): SpineView {
  const ticks = new Map<string, Tick>();
  let order: string[] = [];
  let currentId: string | null = null;
  let stop: string | null = null;
  let lastWheel = Number.NEGATIVE_INFINITY;
  let lastHeight = -1;
  let pinned: boolean[] = [];
  let press: { id: string; startY: number; pointerId: number; drag: Drag; active: boolean } | null = null;
  let swallowClick = false;

  function tickAt(index: number): HTMLButtonElement | undefined {
    return ticks.get(order[index])?.button;
  }

  function shiftTicks(distance: number, target: number): void {
    if (press === null) return;
    order.forEach((id, index) => {
      const button = tickAt(index);
      if (button === undefined) return;
      const offset = id === press?.id ? distance : dragOffset(index, press!.drag, target);
      button.style.transform = offset === 0 ? "" : `translateY(${offset}px)`;
    });
  }

  function endPress(): void {
    if (press === null) return;
    const finished = press;
    press = null;
    delete host.dataset.dragging;
    for (const tick of ticks.values()) {
      tick.button.style.transform = "";
      delete tick.button.dataset.dragging;
    }
    if (finished.active) swallowClick = true;
    window.setTimeout(() => (swallowClick = false));
  }

  function rove(): void {
    for (const [id, tick] of ticks) tick.button.tabIndex = id === stop ? 0 : -1;
  }

  function layout(): void {
    const { pitch, scrolls } = spineLayout(order.length, host.clientHeight);
    host.style.setProperty("--tick-pitch", `${pitch}px`);
    const index = currentId === null ? -1 : order.indexOf(currentId);
    host.scrollTop = scrolls && index >= 0
      ? scrollTopFor({ index, pitch, height: host.clientHeight, scrollTop: host.scrollTop, count: order.length })
      : 0;
  }

  host.addEventListener("pointerdown", (event) => {
    const button = event.target instanceof Element ? event.target.closest<HTMLButtonElement>(".tick") : null;
    const id = button?.dataset.id;
    if (event.button !== 0 || id === undefined || press !== null) return;
    const start = order.indexOf(id);
    const { first, last } = groupBounds(pinned, start);
    const pitch = parseFloat(getComputedStyle(host).getPropertyValue("--tick-pitch")) || 26;
    press = { id, startY: event.clientY, pointerId: event.pointerId, drag: { start, first, last, pitch }, active: false };
  });

  host.addEventListener("pointermove", (event) => {
    if (press === null || event.pointerId !== press.pointerId) return;
    const distance = event.clientY - press.startY;
    if (!press.active) {
      if (Math.abs(distance) < DRAG_THRESHOLD) return;
      press.active = true;
      host.dataset.dragging = "";
      const button = ticks.get(press.id)?.button;
      button?.setPointerCapture(event.pointerId);
      if (button !== undefined) button.dataset.dragging = "";
    }
    const { drag } = press;
    const bounded = Math.min(Math.max(distance, (drag.first - drag.start) * drag.pitch), (drag.last - drag.start) * drag.pitch);
    shiftTicks(bounded, dragTarget(distance, drag));
  });

  host.addEventListener("pointerup", (event) => {
    if (press === null || event.pointerId !== press.pointerId) return;
    const { id, drag, active, startY } = press;
    const target = dragTarget(event.clientY - startY, drag);
    endPress();
    if (active && target !== drag.start) handlers.move(id, target - drag.start);
  });

  host.addEventListener("pointercancel", endPress);

  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && press?.active === true) {
      event.stopPropagation();
      endPress();
    }
  }, true);

  host.addEventListener(
    "click",
    (event) => {
      if (!swallowClick) return;
      swallowClick = false;
      event.stopPropagation();
      event.preventDefault();
    },
    true,
  );

  host.addEventListener("click", (event) => {
    const button = event.target instanceof Element ? event.target.closest<HTMLButtonElement>(".tick") : null;
    if (button?.dataset.id !== undefined) handlers.select(button.dataset.id);
  });

  host.addEventListener("keydown", (event) => {
    if (event.metaKey || event.ctrlKey || event.altKey || event.shiftKey) return;
    const focused = event.target instanceof HTMLElement ? (event.target.dataset.id ?? null) : null;
    const target = focusTarget(event.key, order, focused);
    if (target === null) return;
    event.preventDefault();
    stop = target;
    rove();
    ticks.get(target)?.button.focus();
  });

  host.addEventListener(
    "wheel",
    (event) => {
      event.preventDefault();
      const now = performance.now();
      const step = wheelStep(event.deltaY || event.deltaX, now - lastWheel);
      if (step === 0) return;
      lastWheel = now;
      handlers.turn(step);
    },
    { passive: false },
  );

  new ResizeObserver(() => {
    if (host.clientHeight === lastHeight) return;
    lastHeight = host.clientHeight;
    layout();
  }).observe(host);

  return {
    render(pages, current, defaultLook) {
      currentId = current;
      order = pages.map((page) => page.id);
      pinned = pages.map((page) => page.pinned);
      for (const id of ticks.keys()) if (!order.includes(id)) ticks.delete(id);
      for (const page of pages) {
        const tick = ticks.get(page.id) ?? createTick(page.id);
        ticks.set(page.id, tick);
        tick.button.dataset.mark = markOf(page);
        applyPageLook(tick.button, effectiveLook(page.look, defaultLook));
        tick.button.setAttribute("aria-label", accessibleName(page));
        if (page.id === current) tick.button.setAttribute("aria-current", "page");
        else tick.button.removeAttribute("aria-current");
        tick.title.textContent = pageName(page.title);
        tick.title.toggleAttribute("data-empty", page.title.trim() === "");
        const chips: HTMLElement[] = [];
        if (page.file !== "") chips.push(chip("file"));
        tick.chips.replaceChildren(...chips);
      }
      syncChildren(host, order.flatMap((id) => ticks.get(id)?.button ?? []));
      if (!host.contains(document.activeElement) || stop === null || !order.includes(stop)) stop = current;
      rove();
      layout();
    },
    settle(id) {
      const tick = ticks.get(id);
      if (tick !== undefined) play(tick.button, tickSettleIn, DURATION.settle, "backwards");
    },
    exiting(id) {
      const tick = ticks.get(id);
      return tick === undefined ? [] : [{ node: tick.button, frames: reversed(tickSettleIn) }];
    },
  };
}
