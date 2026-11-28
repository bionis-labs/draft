import { splitPath } from "./ellipsis.ts";
import { languageName } from "./highlight.ts";
import type { LinkStatus } from "./link.ts";
import { fileName } from "./preview.ts";

export type SaveState = "saved" | "unsaved" | "saving";

export interface StripInput {
  file: string;
  syntax: string;
  language: string;
  error: string;
  note: string;
  status: LinkStatus;
  unsaved: boolean;
  saveChord: string;
}

export type StripContent =
  | { kind: "error"; message: string }
  | { kind: "note"; message: string }
  | { kind: "gone"; message: string }
  | { kind: "conflict"; message: string }
  | { kind: "unsaved"; message: string }
  | { kind: "file"; path: string; head: string; tail: string; label: string }
  | { kind: "code"; label: string }
  | { kind: "empty" };

export function stripContent(input: StripInput): StripContent {
  if (input.error !== "") return { kind: "error", message: input.error };
  if (input.note !== "") return { kind: "note", message: input.note };
  const base = fileName(input.file);
  if (input.status === "conflict") return { kind: "conflict", message: `${base} changed outside Draft.` };
  if (input.status === "gone") return { kind: "gone", message: `${base} is gone from disk. Your text is kept here.` };
  if (input.file !== "" && input.unsaved) return { kind: "unsaved", message: `Unsaved changes. Press ${input.saveChord} to save.` };
  const name = languageName(input.language);
  if (input.file !== "") return { kind: "file", path: input.file, ...splitPath(input.file), label: `file · ${name}` };
  if (input.syntax === "code") return { kind: "code", label: name === "Code" ? "Code" : `Code · ${name}` };
  return { kind: "empty" };
}
