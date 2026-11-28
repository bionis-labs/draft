export type LinkAction = "ok" | "reload" | "conflict" | "gone";

export type LinkStatus = "" | "gone" | "conflict";

export const CONFLICT_MESSAGE = "That page changed somewhere else. Try again.";

export function decide(link: string, hasUnsaved: boolean): LinkAction {
  if (link === "gone") return "gone";
  if (link === "changed") return hasUnsaved ? "conflict" : "reload";
  return "ok";
}

export function isConflictMessage(message: string): boolean {
  return message === CONFLICT_MESSAGE;
}

export function statusOf(link: string, conflicted: boolean): LinkStatus {
  if (conflicted) return "conflict";
  return link === "gone" ? "gone" : "";
}

export function clampSelection(start: number, end: number, length: number): { start: number; end: number } {
  const to = (value: number): number => Math.min(Math.max(value, 0), length);
  return { start: to(start), end: to(end) };
}
