import assert from "node:assert/strict";
import { test } from "node:test";
import { stripContent, type StripInput } from "./strip.ts";

const base: StripInput = { file: "", syntax: "plain", language: "plain", error: "", note: "", status: "", unsaved: false, saveChord: "Cmd+S" };

test("a plain note shows nothing on the left", () => {
  assert.deepEqual(stripContent(base), { kind: "empty" });
});

test("a real file shows its path split for the middle ellipsis and its language", () => {
  const content = stripContent({ ...base, file: "/home/user/.config/zsh/.zshrc", syntax: "code", language: "shell" });
  assert.equal(content.kind, "file");
  if (content.kind === "file") {
    assert.equal(content.path, "/home/user/.config/zsh/.zshrc");
    assert.equal(content.head + content.tail, content.path);
    assert.equal(content.label, "file · Shell");
  }
});

test("a real file whose language is unknown says Code", () => {
  const content = stripContent({ ...base, file: "/etc/hosts", syntax: "code", language: "plain" });
  assert.equal(content.kind === "file" && content.label, "file · Code");
});

test("a note set to code shows its language, or just Code when it is not detected", () => {
  assert.deepEqual(stripContent({ ...base, syntax: "code", language: "json" }), { kind: "code", label: "Code · JSON" });
  assert.deepEqual(stripContent({ ...base, syntax: "code", language: "go" }), { kind: "code", label: "Code · Go" });
  assert.deepEqual(stripContent({ ...base, syntax: "code", language: "plain" }), { kind: "code", label: "Code" });
});

test("an error beats a note, and a note beats the path", () => {
  const busy = { ...base, file: "/etc/hosts", syntax: "code", language: "plain", note: "3 words." };
  assert.deepEqual(stripContent(busy), { kind: "note", message: "3 words." });
  assert.deepEqual(stripContent({ ...busy, error: "Could not save." }), { kind: "error", message: "Could not save." });
});

test("a gone file says so with its name and keeps the text", () => {
  const gone = { ...base, file: "/home/user/notes/todo.txt", syntax: "code", status: "gone" } satisfies StripInput;
  assert.deepEqual(stripContent(gone), { kind: "gone", message: "todo.txt is gone from disk. Your text is kept here." });
});

test("a conflict names the file and beats a gone line", () => {
  const conflict = { ...base, file: "/home/user/notes/todo.txt", syntax: "code", status: "conflict" } satisfies StripInput;
  assert.deepEqual(stripContent(conflict), { kind: "conflict", message: "todo.txt changed outside Draft." });
});

test("an error or a note still beats the link lines", () => {
  const gone = { ...base, file: "/a/b.txt", status: "gone" } satisfies StripInput;
  assert.equal(stripContent({ ...gone, error: "Could not save." }).kind, "error");
  assert.equal(stripContent({ ...gone, note: "3 words." }).kind, "note");
});

test("a file with unsaved text says how to save, with the chord for this system", () => {
  const dirty = { ...base, file: "/a/b.txt", syntax: "code", language: "plain", unsaved: true } satisfies StripInput;
  assert.deepEqual(stripContent(dirty), { kind: "unsaved", message: "Unsaved changes. Press Cmd+S to save." });
  assert.deepEqual(stripContent({ ...dirty, saveChord: "Ctrl+S" }), { kind: "unsaved", message: "Unsaved changes. Press Ctrl+S to save." });
});

test("a saved file or an unsaved note never shows the unsaved line", () => {
  assert.equal(stripContent({ ...base, file: "/a/b.txt", unsaved: false }).kind, "file");
  assert.deepEqual(stripContent({ ...base, file: "", unsaved: true }), { kind: "empty" });
});

test("errors, notes, the conflict and the gone line all beat the unsaved line", () => {
  const dirty = { ...base, file: "/a/b.txt", unsaved: true } satisfies StripInput;
  assert.equal(stripContent({ ...dirty, error: "x" }).kind, "error");
  assert.equal(stripContent({ ...dirty, note: "x" }).kind, "note");
  assert.equal(stripContent({ ...dirty, status: "conflict" }).kind, "conflict");
  assert.equal(stripContent({ ...dirty, status: "gone" }).kind, "gone");
});
