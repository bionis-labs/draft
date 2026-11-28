import assert from "node:assert/strict";
import { test } from "node:test";
import { shortcutFromEvent, shortcutLabel, type ChordInput } from "./shortcut.ts";

function press(code: string, held: Partial<ChordInput> = {}): ChordInput {
  return { code, metaKey: false, ctrlKey: false, altKey: false, shiftKey: false, ...held };
}

test("a chord is read from the physical key so a layout cannot change it", () => {
  assert.equal(shortcutFromEvent(press("KeyD", { altKey: true })), "Alt+D");
  assert.equal(shortcutFromEvent(press("KeyD", { altKey: true, shiftKey: true })), "Alt+Shift+D");
  assert.equal(shortcutFromEvent(press("Space", { metaKey: true, shiftKey: true })), "Cmd+Shift+Space");
  assert.equal(shortcutFromEvent(press("Digit7", { ctrlKey: true, altKey: true })), "Ctrl+Alt+7");
  assert.equal(shortcutFromEvent(press("F12", { metaKey: true })), "Cmd+F12");
  assert.equal(shortcutFromEvent(press("ArrowUp", { altKey: true })), "Alt+Up");
});

test("a chord needs Cmd, Ctrl or Alt and a key that is not a modifier or punctuation", () => {
  assert.equal(shortcutFromEvent(press("KeyD")), null);
  assert.equal(shortcutFromEvent(press("KeyD", { shiftKey: true })), null);
  assert.equal(shortcutFromEvent(press("AltLeft", { altKey: true })), null);
  assert.equal(shortcutFromEvent(press("MetaLeft", { metaKey: true })), null);
  assert.equal(shortcutFromEvent(press("Semicolon", { altKey: true })), null);
  assert.equal(shortcutFromEvent(press("Tab", { altKey: true })), null);
  assert.equal(shortcutFromEvent(press("F13", { altKey: true })), null);
});

test("the label says Option on a Mac and Ctrl for Cmd elsewhere", () => {
  assert.equal(shortcutLabel("Alt+Shift+D", true), "Option+Shift+D");
  assert.equal(shortcutLabel("Cmd+Shift+Space", true), "Cmd+Shift+Space");
  assert.equal(shortcutLabel("Cmd+Shift+Space", false), "Ctrl+Shift+Space");
  assert.equal(shortcutLabel("Alt+D", false), "Alt+D");
});
