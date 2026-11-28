import { byId } from "./dom.ts";
import { stripContent, type StripInput } from "./strip.ts";

export interface StripView {
  show(input: StripInput): void;
}

export interface StripActions {
  writeBack(): void;
  loadTheirs(): void;
  keepMine(): void;
}

export function createStrip(actions: StripActions): StripView {
  const error = byId("strip-error", HTMLElement);
  const note = byId("strip-note", HTMLElement);
  const file = byId("strip-file", HTMLElement);
  const code = byId("strip-code", HTMLElement);
  const head = byId("strip-head", HTMLElement);
  const tail = byId("strip-tail", HTMLElement);
  const kind = byId("strip-kind", HTMLElement);
  const gone = byId("strip-gone", HTMLElement);
  const goneText = byId("strip-gone-text", HTMLElement);
  const conflict = byId("strip-conflict", HTMLElement);
  const conflictText = byId("strip-conflict-text", HTMLElement);
  const unsaved = byId("strip-unsaved", HTMLElement);

  byId("strip-write", HTMLButtonElement).addEventListener("click", actions.writeBack);
  byId("strip-theirs", HTMLButtonElement).addEventListener("click", actions.loadTheirs);
  byId("strip-mine", HTMLButtonElement).addEventListener("click", actions.keepMine);

  return {
    show(input) {
      const content = stripContent(input);
      error.hidden = content.kind !== "error";
      note.hidden = content.kind !== "note";
      file.hidden = content.kind !== "file";
      code.hidden = content.kind !== "code";
      gone.hidden = content.kind !== "gone";
      conflict.hidden = content.kind !== "conflict";
      unsaved.hidden = content.kind !== "unsaved";
      unsaved.textContent = content.kind === "unsaved" ? content.message : "";
      goneText.textContent = content.kind === "gone" ? content.message : "";
      conflictText.textContent = content.kind === "conflict" ? content.message : "";
      error.textContent = content.kind === "error" ? content.message : "";
      note.textContent = content.kind === "note" ? content.message : "";
      code.textContent = content.kind === "code" ? content.label : "";
      if (content.kind === "file") {
        head.textContent = content.head;
        tail.textContent = content.tail;
        kind.textContent = content.label;
        file.title = content.path;
      }
    },
  };
}
