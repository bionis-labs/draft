export function droppedPaths(data: unknown): string[] {
  if (!Array.isArray(data)) return [];
  const inner: unknown = data.length === 1 && Array.isArray(data[0]) ? data[0] : data;
  if (!Array.isArray(inner)) return [];
  return inner.filter((item): item is string => typeof item === "string" && item !== "");
}

export function failureMessage(messages: readonly string[]): string {
  if (messages.length === 0) return "";
  if (messages.length === 1) return messages[0];
  return `${messages.length} files could not be opened.`;
}
