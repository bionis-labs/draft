import type { Caret } from "./anchor.ts";

let mirror: HTMLPreElement | null = null;

function mirrorFor(field: HTMLTextAreaElement): HTMLPreElement {
  if (mirror === null) {
    mirror = document.createElement("pre");
    mirror.className = "mirror";
    mirror.setAttribute("aria-hidden", "true");
    document.body.append(mirror);
  }
  mirror.style.width = `${field.clientWidth}px`;
  return mirror;
}

export interface Measure extends Caret {
  baseline: number;
}

export function caretBox(field: HTMLTextAreaElement): Measure {
  const box = mirrorFor(field);
  const position = field.selectionEnd;
  box.textContent = field.value.slice(0, position);
  const base = document.createElement("span");
  base.style.cssText = "display:inline-block;width:0;height:0";
  const probe = document.createElement("span");
  probe.textContent = /^\S*/.exec(field.value.slice(position))?.[0] || "\u200b";
  box.append(base, probe);

  const lineHeight = parseFloat(getComputedStyle(field).lineHeight) || 24;
  const bounds = field.getBoundingClientRect();
  const x = bounds.left + probe.offsetLeft;
  const top = bounds.top + probe.offsetTop - (lineHeight - probe.offsetHeight) / 2 - field.scrollTop;
  const baseline = base.getBoundingClientRect().top - box.getBoundingClientRect().top + bounds.top - field.scrollTop;
  return { x, y: top, height: lineHeight, baseline };
}

export interface Bar {
  x: number;
  y: number;
  height: number;
  visible: boolean;
}

const PROSE = { ascend: 0.95, descend: 0.28 };
const CODE = { ascend: 0.95, descend: 0.24 };

export function barFor(box: Measure, view: { top: number; bottom: number }, fontSize: number, code: boolean): Bar {
  const reach = code ? CODE : PROSE;
  const y = box.baseline - fontSize * reach.ascend;
  const height = fontSize * (reach.ascend + reach.descend);
  return { x: box.x, y, height, visible: y >= view.top && y + height <= view.bottom };
}
