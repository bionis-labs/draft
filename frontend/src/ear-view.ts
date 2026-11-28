import { byId } from "./dom.ts";

export interface Ear {
  set(active: boolean, chord: string): void;
}

export function createEar(onSave: () => void): Ear {
  const ear = byId("ear", HTMLButtonElement);
  const slab = byId("slab", HTMLElement);
  ear.addEventListener("click", onSave);

  return {
    set(active, chord) {
      slab.toggleAttribute("data-ear", active);
      ear.inert = !active;
      ear.tabIndex = active ? 0 : -1;
      if (active) ear.removeAttribute("aria-hidden");
      else ear.setAttribute("aria-hidden", "true");
      ear.title = active ? `Save file, ${chord}` : "";
    },
  };
}
