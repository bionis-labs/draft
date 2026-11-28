import type { Summary } from "../bindings/github.com/bionis-labs/draft/drivers/desktop/index.ts";

export type PageFacts = Pick<Summary, "title" | "pinned" | "file">;

export type Mark = "note" | "pin" | "file" | "pinned-file";

export const EMPTY_TITLE = "Empty page";

export function markOf(page: Pick<PageFacts, "pinned" | "file">): Mark {
  if (page.file !== "") return page.pinned ? "pinned-file" : "file";
  return page.pinned ? "pin" : "note";
}

export function pageName(title: string): string {
  return title.trim() === "" ? EMPTY_TITLE : title;
}

export function accessibleName(page: PageFacts): string {
  const parts = [pageName(page.title)];
  if (page.pinned) parts.push("pinned");
  if (page.file !== "") parts.push("file");
  return parts.join(", ");
}
