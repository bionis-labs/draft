import type { Format, FormatResult } from "../bindings/github.com/bionis-labs/draft/drivers/desktop/index.ts";
import { parseEffect, parseScope, planFormats, skipsBlank, type Range } from "./scopes.ts";

export interface Replacement extends Range {
  text: string;
}

export interface FormatIo {
  run(id: string, text: string): Promise<FormatResult>;
  copy(text: string): Promise<void>;
  tell(text: string): void;
  replace(replacements: Replacement[]): void;
}

export interface FormatField {
  text(): string;
  selections(): Range[];
}

export function replaceInNote(note: HTMLTextAreaElement, replacements: Replacement[]): void {
  const [only] = replacements;
  if (only === undefined) return;
  const scroll = note.scrollTop;
  note.focus({ preventScroll: true });
  note.setSelectionRange(only.start, only.end);
  const done = only.text === "" ? document.execCommand("delete") : document.execCommand("insertText", false, only.text);
  if (!done) {
    note.setRangeText(only.text, only.start, only.end, "end");
    note.dispatchEvent(new Event("input", { bubbles: true }));
  }
  note.scrollTop = scroll;
}

export async function runFormat(format: Format, field: FormatField, io: FormatIo): Promise<void> {
  const scope = parseScope(format.scope);
  const effect = parseEffect(format.effect);
  const text = field.text();
  const plans = planFormats(scope, text, field.selections());
  if (skipsBlank(scope, effect) && plans.every((plan) => plan.blank)) {
    io.tell("The page is empty. Nothing to change.");
    return;
  }
  const results = await Promise.all(plans.map((plan) => io.run(format.id, plan.target)));
  const changes = plans.flatMap((plan, index): Replacement[] => {
    const result = results[index];
    return result === undefined ? [] : [{ ...plan.range, text: result.text }];
  });
  switch (effect) {
    case "replace": {
      const changed = changes.filter((change, index) => change.text !== plans[index]?.target);
      if (changed.length === 0) io.tell("Nothing to change.");
      else if (field.text() !== text) io.tell("The page changed meanwhile. Run it again.");
      else io.replace(changed);
      return;
    }
    case "insert":
      if (field.text() !== text) io.tell("The page changed meanwhile. Run it again.");
      else io.replace(changes);
      return;
    case "copy":
      await io.copy(results.map((result) => result.text).join("\n"));
      io.tell("Copied.");
      return;
    case "report":
      io.tell(results.map((result) => result.note).filter((note) => note !== "").join("; "));
      return;
  }
}
