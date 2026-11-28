export function bodyLines(preview: string, title: string): string[] {
  const lines = preview.split("\n").filter((line) => line.trim() !== "");
  const name = title.trim();
  if (name !== "" && lines.length > 0 && lines[0].trim().startsWith(name)) lines.shift();
  return lines;
}

export function fileName(path: string): string {
  return path.slice(Math.max(path.lastIndexOf("/"), path.lastIndexOf("\\")) + 1);
}
