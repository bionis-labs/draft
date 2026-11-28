import type { Summary } from "../bindings/github.com/bionis-labs/draft/drivers/desktop/index.ts";
import { play } from "./animate.ts";
import { applyPageLook, effectiveLook } from "./looks.ts";
import type { Exit } from "./transitions.ts";
import { syncChildren } from "./keyed.ts";
import { accessibleName, pageName } from "./marks.ts";
import { DURATION, reversed, ribbonSettleIn } from "./motion.ts";
import { labelSide, ribbonLayout } from "./ribbons.ts";

interface Row {
  wrap: HTMLElement;
  button: HTMLButtonElement;
  label: HTMLElement;
}

export interface RibbonsView {
  render(pages: readonly Summary[], currentId: string | null, defaultLook: string): void;
  settle(id: string): void;
  exiting(id: string): Exit[];
}

function createRow(id: string): Row {
  const wrap = document.createElement("div");
  wrap.className = "rw";
  const button = document.createElement("button");
  button.type = "button";
  button.className = "ribbon";
  button.dataset.id = id;
  const label = document.createElement("span");
  label.className = "riblabel";
  label.setAttribute("aria-hidden", "true");
  wrap.append(button, label);
  return { wrap, button, label };
}

export function createRibbons(host: HTMLElement, onSelect: (id: string) => void): RibbonsView {
  const rows = new Map<string, Row>();
  let order: string[] = [];

  function layout(): void {
    const area = host.clientWidth;
    const sizes = ribbonLayout(order.length, area);
    host.style.setProperty("--rib-w", `${sizes.width}px`);
    host.style.setProperty("--rib-pitch", `${sizes.pitch}px`);
    order.forEach((id, index) => {
      const row = rows.get(id);
      if (row === undefined) return;
      row.wrap.style.setProperty("--i", String(index));
      row.wrap.dataset.side = labelSide(index, sizes, area);
    });
  }

  host.addEventListener("click", (event) => {
    const button = event.target instanceof Element ? event.target.closest<HTMLButtonElement>(".ribbon") : null;
    if (button?.dataset.id !== undefined) onSelect(button.dataset.id);
  });

  new ResizeObserver(layout).observe(host);

  return {
    render(pages, currentId, defaultLook) {
      const pinned = pages.filter((page) => page.pinned);
      order = pinned.map((page) => page.id);
      for (const id of rows.keys()) if (!order.includes(id)) rows.delete(id);
      for (const page of pinned) {
        const row = rows.get(page.id) ?? createRow(page.id);
        rows.set(page.id, row);
        applyPageLook(row.wrap, effectiveLook(page.look, defaultLook));
        row.button.dataset.kind = page.file === "" ? "note" : "file";
        row.button.setAttribute("aria-label", accessibleName(page));
        if (page.id === currentId) row.button.setAttribute("aria-current", "page");
        else row.button.removeAttribute("aria-current");
        row.label.textContent = pageName(page.title);
      }
      syncChildren(host, order.flatMap((id) => rows.get(id)?.wrap ?? []));
      layout();
    },
    settle(id) {
      const row = rows.get(id);
      if (row !== undefined) play(row.wrap, ribbonSettleIn, DURATION.settle, "backwards");
    },
    exiting(id) {
      const row = rows.get(id);
      return row === undefined ? [] : [{ node: row.wrap, frames: reversed(ribbonSettleIn) }];
    },
  };
}
