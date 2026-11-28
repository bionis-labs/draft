export interface ChordInput {
  code: string;
  metaKey: boolean;
  ctrlKey: boolean;
  altKey: boolean;
  shiftKey: boolean;
}

const NAMED: Record<string, string> = {
  Space: "Space",
  ArrowUp: "Up",
  ArrowDown: "Down",
  ArrowLeft: "Left",
  ArrowRight: "Right",
};

function keyOf(code: string): string | null {
  const letter = /^Key([A-Z])$/.exec(code);
  if (letter !== null) return letter[1];
  const digit = /^Digit([0-9])$/.exec(code);
  if (digit !== null) return digit[1];
  if (/^F([1-9]|1[0-2])$/.test(code)) return code;
  return NAMED[code] ?? null;
}

export function shortcutFromEvent(event: ChordInput): string | null {
  const key = keyOf(event.code);
  if (key === null) return null;
  if (!event.metaKey && !event.ctrlKey && !event.altKey) return null;
  const modifiers = [event.metaKey ? "Cmd" : "", event.ctrlKey ? "Ctrl" : "", event.altKey ? "Alt" : "", event.shiftKey ? "Shift" : ""];
  return [...modifiers.filter((modifier) => modifier !== ""), key].join("+");
}

export function shortcutLabel(shortcut: string, mac: boolean): string {
  return shortcut
    .split("+")
    .map((part) => (part === "Alt" && mac ? "Option" : part === "Cmd" && !mac ? "Ctrl" : part))
    .join("+");
}
