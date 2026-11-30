import assert from "node:assert/strict";
import { test } from "node:test";
import { actionFor, caretActionFor, type KeyInput } from "./keys.ts";

function press(key: string, modifiers: Partial<KeyInput> = {}): KeyInput {
  return { key, metaKey: false, ctrlKey: false, shiftKey: false, altKey: false, ...modifiers };
}

test("Enter never triggers an action", () => {
  assert.equal(actionFor(press("Enter")), null);
  assert.equal(actionFor(press("Enter", { metaKey: true })), null);
  assert.equal(actionFor(press("Enter", { ctrlKey: true })), null);
  assert.equal(actionFor(press("Enter", { metaKey: true, shiftKey: true })), null);
});

test("Cmd+Shift with the arrows turns pages", () => {
  assert.equal(actionFor(press("ArrowUp", { metaKey: true, shiftKey: true })), "previousPage");
  assert.equal(actionFor(press("ArrowDown", { ctrlKey: true, shiftKey: true })), "nextPage");
});

test("Cmd with an arrow but no Shift is left to the text field", () => {
  assert.equal(actionFor(press("ArrowUp", { metaKey: true })), null);
  assert.equal(actionFor(press("ArrowDown", { metaKey: true })), null);
});

test("letters are read from the key whatever its case", () => {
  assert.equal(actionFor(press("X", { metaKey: true, shiftKey: true })), "destroyPage");
  assert.equal(actionFor(press("x", { metaKey: true, shiftKey: true })), "destroyPage");
  assert.equal(actionFor(press("P", { metaKey: true, shiftKey: true })), "palette");
});

test("Cmd+Shift+C switches syntax and Cmd+Shift+T cycles the look", () => {
  assert.equal(actionFor(press("c", { metaKey: true, shiftKey: true })), "toggleSyntax");
  assert.equal(actionFor(press("T", { ctrlKey: true, shiftKey: true })), "nextLook");
  assert.equal(actionFor(press("c", { metaKey: true })), null);
  assert.equal(actionFor(press("t", { metaKey: true })), null);
  assert.equal(actionFor(press("c", { metaKey: true, shiftKey: true, altKey: true })), null);
});

test("Cmd+X without Shift stays cut", () => {
  assert.equal(actionFor(press("x", { metaKey: true })), null);
});

test("Cmd+P browses pages and Cmd+Shift+P opens the palette like Cmd+K", () => {
  assert.equal(actionFor(press("p", { metaKey: true })), "browsePages");
  assert.equal(actionFor(press("P", { ctrlKey: true })), "browsePages");
  assert.equal(actionFor(press("p", { metaKey: true, shiftKey: true })), "palette");
});

test("Alt triggers nothing except the Cmd+Shift+Option arrows", () => {
  assert.equal(actionFor(press("n", { metaKey: true, altKey: true })), null);
  assert.equal(actionFor(press("Escape", { altKey: true })), null);
});

test("Escape on its own hides", () => {
  assert.equal(actionFor(press("Escape")), "hide");
});

test("punctuation and plain typing are never bound", () => {
  for (const key of ["[", "]", ",", ".", "/", ";", "a", "Tab"]) {
    assert.equal(actionFor(press(key, { metaKey: true, shiftKey: true })), null);
    assert.equal(actionFor(press(key)), null);
  }
});

test("Cmd or Ctrl with N makes a new page and with W destroys the page", () => {
  assert.equal(actionFor(press("n", { metaKey: true })), "newPage");
  assert.equal(actionFor(press("N", { ctrlKey: true })), "newPage");
  assert.equal(actionFor(press("w", { metaKey: true })), "destroyPage");
  assert.equal(actionFor(press("W", { ctrlKey: true })), "destroyPage");
});

test("N and W without Cmd or with Shift are left alone", () => {
  assert.equal(actionFor(press("n")), null);
  assert.equal(actionFor(press("w")), null);
  assert.equal(actionFor(press("n", { metaKey: true, shiftKey: true })), null);
  assert.equal(actionFor(press("w", { metaKey: true, shiftKey: true })), null);
});

test("Cmd or Ctrl with K opens the palette", () => {
  assert.equal(actionFor(press("k", { metaKey: true })), "palette");
  assert.equal(actionFor(press("K", { ctrlKey: true })), "palette");
});

test("K without Cmd, with Shift or with Alt is left alone", () => {
  assert.equal(actionFor(press("k")), null);
  assert.equal(actionFor(press("k", { metaKey: true, shiftKey: true })), null);
  assert.equal(actionFor(press("k", { metaKey: true, altKey: true })), null);
});

test("the chords that were there before still answer", () => {
  assert.equal(actionFor(press("p", { metaKey: true, shiftKey: true })), "palette");
  assert.equal(actionFor(press("x", { ctrlKey: true, shiftKey: true })), "destroyPage");
  assert.equal(actionFor(press("ArrowDown", { metaKey: true, shiftKey: true })), "nextPage");
  assert.equal(actionFor(press("Escape")), "hide");
});

test("Cmd+O and Ctrl+O open files, with or without caps", () => {
  assert.equal(actionFor(press("o", { metaKey: true })), "openFile");
  assert.equal(actionFor(press("O", { ctrlKey: true })), "openFile");
  assert.equal(actionFor(press("o")), null);
  assert.equal(actionFor(press("o", { metaKey: true, shiftKey: true })), null);
  assert.equal(actionFor(press("o", { metaKey: true, altKey: true })), null);
});

test("Cmd+S and Ctrl+S save, only without Shift or Alt", () => {
  assert.equal(actionFor(press("s", { metaKey: true })), "saveFile");
  assert.equal(actionFor(press("S", { ctrlKey: true })), "saveFile");
  assert.equal(actionFor(press("s")), null);
  assert.equal(actionFor(press("s", { metaKey: true, shiftKey: true })), null);
  assert.equal(actionFor(press("s", { metaKey: true, altKey: true })), null);
});

test("Cmd+Shift+Option with an arrow moves the page, nothing else with Option is a chord", () => {
  assert.equal(actionFor(press("ArrowUp", { metaKey: true, shiftKey: true, altKey: true })), "moveEarlier");
  assert.equal(actionFor(press("ArrowDown", { ctrlKey: true, shiftKey: true, altKey: true })), "moveLater");
  assert.equal(actionFor(press("ArrowUp", { metaKey: true, altKey: true })), null);
  assert.equal(actionFor(press("ArrowUp", { shiftKey: true, altKey: true })), null);
  assert.equal(actionFor(press("n", { metaKey: true, shiftKey: true, altKey: true })), null);
});

test("Option with Up or Down adds a caret, only without Cmd or Shift", () => {
  assert.equal(caretActionFor(press("ArrowUp", { altKey: true })), "caretAbove");
  assert.equal(caretActionFor(press("ArrowDown", { altKey: true })), "caretBelow");
  assert.equal(caretActionFor(press("ArrowUp", { altKey: true, shiftKey: true })), null);
  assert.equal(caretActionFor(press("ArrowDown", { altKey: true, metaKey: true, shiftKey: true })), null);
  assert.equal(caretActionFor(press("ArrowUp", { altKey: true, ctrlKey: true })), null);
  assert.equal(caretActionFor(press("ArrowUp")), null);
});

test("no other Option chord belongs to the carets", () => {
  for (const key of ["ArrowLeft", "ArrowRight", "d", "l", "Enter", "Escape"]) assert.equal(caretActionFor(press(key, { altKey: true })), null, key);
  assert.equal(caretActionFor(press("d", { altKey: true, metaKey: true })), null);
});

test("Cmd+D duplicates lines and Cmd+Shift+L selects every match, whatever the case", () => {
  assert.equal(caretActionFor(press("d", { metaKey: true })), "duplicateLines");
  assert.equal(caretActionFor(press("D", { ctrlKey: true })), "duplicateLines");
  assert.equal(caretActionFor(press("l", { metaKey: true, shiftKey: true })), "selectAll");
  assert.equal(caretActionFor(press("L", { ctrlKey: true, shiftKey: true })), "selectAll");
});

test("Cmd+Shift+D, Cmd+L and bare letters are not caret chords", () => {
  assert.equal(caretActionFor(press("d", { metaKey: true, shiftKey: true })), null);
  assert.equal(caretActionFor(press("l", { metaKey: true })), null);
  assert.equal(caretActionFor(press("d")), null);
  assert.equal(caretActionFor(press("l", { shiftKey: true })), null);
});

test("the caret chords never collide with the app chords", () => {
  const chords = [press("ArrowUp", { altKey: true }), press("ArrowDown", { altKey: true }), press("d", { metaKey: true }), press("l", { metaKey: true, shiftKey: true })];
  for (const chord of chords) assert.equal(actionFor(chord), null);
});
