export type Action = "newPage" | "previousPage" | "nextPage" | "destroyPage" | "toggleSyntax" | "nextLook" | "palette" | "browsePages" | "openFile" | "saveFile" | "moveEarlier" | "moveLater" | "hide";

export interface KeyInput {
  key: string;
  metaKey: boolean;
  ctrlKey: boolean;
  shiftKey: boolean;
  altKey: boolean;
}

const shiftedChords: Record<string, Action> = {
  ArrowUp: "previousPage",
  ArrowDown: "nextPage",
  x: "destroyPage",
  c: "toggleSyntax",
  t: "nextLook",
  p: "palette",
};

const movingChords: Record<string, Action> = {
  ArrowUp: "moveEarlier",
  ArrowDown: "moveLater",
};

const plainChords: Record<string, Action> = {
  n: "newPage",
  w: "destroyPage",
  k: "palette",
  p: "browsePages",
  o: "openFile",
  s: "saveFile",
};

export function actionFor(event: KeyInput): Action | null {
  const hasCommand = event.metaKey || event.ctrlKey;
  if (event.altKey) return hasCommand && event.shiftKey ? (movingChords[event.key] ?? null) : null;
  if (!hasCommand) return event.key === "Escape" && !event.shiftKey ? "hide" : null;
  if (!event.shiftKey) return plainChords[event.key.toLowerCase()] ?? null;
  const key = event.key.length === 1 ? event.key.toLowerCase() : event.key;
  return shiftedChords[key] ?? null;
}

export type CaretAction = "caretAbove" | "caretBelow" | "duplicateLines" | "selectAll";

export function caretActionFor(event: KeyInput): CaretAction | null {
  const hasCommand = event.metaKey || event.ctrlKey;
  const key = event.key.length === 1 ? event.key.toLowerCase() : event.key;
  if (event.altKey) {
    if (hasCommand || event.shiftKey) return null;
    return key === "ArrowUp" ? "caretAbove" : key === "ArrowDown" ? "caretBelow" : null;
  }
  if (!hasCommand) return null;
  if (key === "d" && !event.shiftKey) return "duplicateLines";
  return key === "l" && event.shiftKey ? "selectAll" : null;
}
