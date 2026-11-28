import { Events } from "@wailsio/runtime";
import { Pages, type Format, type Page, type Summary } from "../bindings/github.com/bionis-labs/draft/drivers/desktop/index.ts";
import { Autosaver } from "./autosave.ts";
import type { Command, PageState } from "./commands.ts";
import { chordText } from "./commands.ts";
import { byId } from "./dom.ts";
import { createEar } from "./ear-view.ts";
import { droppedPaths, failureMessage } from "./drops.ts";
import { createFinder } from "./finder.ts";
import { keepsStrip } from "./focus.ts";
import { replaceInNote, runFormat } from "./format-run.ts";
import { createCaretView } from "./caret-view.ts";
import { createMultiCaret } from "./multi-view.ts";
import { createHighlighter } from "./highlight-view.ts";
import { actionFor, type Action } from "./keys.ts";
import { clampSelection, decide, isConflictMessage, statusOf } from "./link.ts";
import { createLive } from "./live.ts";
import { applyLook, cycleLook, effectiveLook, INITIAL_LOOK, lookNotice, setCustomLooks } from "./looks.ts";
import { messageOf } from "./messages.ts";
import { turnDirection } from "./motion.ts";
import { fileName } from "./preview.ts";
import { moveOptions, neighbour, successor } from "./pagelist.ts";
import { createPalette } from "./palette.ts";
import { mac } from "./platform.ts";
import { shortcutLabel } from "./shortcut.ts";
import { createRibbons } from "./ribbons-view.ts";
import { createSpine } from "./spine-view.ts";
import { createStrip } from "./strip-view.ts";
import type { SaveState } from "./strip.ts";
import { createTransitions } from "./transitions.ts";

type Arrival = "none" | "turn" | "rise" | "fade";

const SAVED_QUIET_MS = 1000;
const NOTICE_MS = 4000;
const LOOK_NOTICE_MS = 1800;
const DETECT_QUIET_MS = 400;
const LINK_POLL_MS = 1500;

const slab = byId("slab", HTMLElement);
const note = byId("note", HTMLTextAreaElement);
const announce = createLive(byId("announce", HTMLElement));
const strip = createStrip({
  writeBack: () => void go(writeBack),
  loadTheirs: () => void go(reloadDisk),
  keepMine: () => void go(keepMine),
});
const ear = createEar(() => void go(saveFile));
const layer = byId("hl", HTMLElement);
const highlighter = createHighlighter(note, layer);
const multi = createMultiCaret(note, { selections: byId("msel", HTMLElement), carets: byId("mcarets", HTMLElement) }, (text) => {
  announce(text);
  caretView.refresh();
});
const caretView = createCaretView(note, byId("caret", HTMLElement), multi.active);
const transitions = createTransitions(note, byId("ghosts", HTMLElement), layer);
const finder = createFinder({
  find: async (query) => (await Pages.Find(query)) ?? [],
  currentId: () => currentId,
  defaultLook: () => defaultLook,
  open: (id) => void go(() => select(id)),
  background: [byId("ribbons", HTMLElement), byId("sheet", HTMLElement), byId("strip", HTMLElement)],
  restoreFocus: () => note.focus(),
});
const ribbons = createRibbons(byId("ribbons", HTMLElement), (id) => void go(() => select(id)));
const spine = createSpine(byId("spine", HTMLElement), {
  select: (id) => void go(() => select(id)),
  turn: (step) => void go(() => turn(step)),
  move: (id, step) => void go(() => movePage(step, id)),
});

let summaries: Summary[] = [];
let currentId: string | null = null;
let defaultLook: string = INITIAL_LOOK;
let formats: Format[] = [];
let language = "plain";
let problem = "";
let notice = "";
let noticeTimer = 0;
let detectTimer = 0;
let edits = 0;
let saveState: SaveState = "saved";
let conflictId: string | null = null;
let panelVisible = true;
let fullFocus = false;
let alwaysOnTop = false;
let unsavedAnnounced = false;
let announcedStatus = "";
let savedTimer = 0;
let queue: Promise<unknown> = Promise.resolve();

function serial<T>(task: () => Promise<T>): Promise<T> {
  const run = queue.then(task);
  queue = run.catch(() => undefined);
  return run;
}

function fail(error: unknown): void {
  problem = messageOf(error);
  showStrip();
}

function go(task: () => Promise<void>): Promise<void> {
  return serial(task).catch(fail);
}

function setSave(state: SaveState): void {
  saveState = state;
  slab.dataset.save = state;
  syncEar();
  showStrip();
}

function fileUnsaved(): boolean {
  return (currentSummary()?.file ?? "") !== "" && saveState !== "saved";
}

function syncEar(): void {
  ear.set(fileUnsaved(), chordText("Cmd+S", mac));
}

function currentSummary(): Summary | undefined {
  return summaries.find((summary) => summary.id === currentId);
}

function showStrip(): void {
  const current = currentSummary();
  const status = statusOf(current?.link ?? "", conflictId !== null && conflictId === currentId);
  const unsaved = fileUnsaved();
  slab.toggleAttribute("data-keep-strip", keepsStrip({ status, unsaved, error: problem }));
  strip.show({
    file: current?.file ?? "",
    syntax: current?.syntax ?? "plain",
    language,
    error: problem,
    note: notice,
    status,
    unsaved,
    saveChord: chordText("Cmd+S", mac),
  });
  if (unsaved && !unsavedAnnounced) announce("Unsaved changes");
  unsavedAnnounced = unsaved;
  const key = `${currentId}:${status}`;
  if (key === announcedStatus) return;
  announcedStatus = key;
  if (status === "gone") announce("The file is gone from disk. Your text is kept here.");
  if (status === "conflict") announce("The file changed outside Draft.");
}

function notify(text: string, ms = NOTICE_MS): void {
  notice = text;
  showStrip();
  announce(text);
  window.clearTimeout(noticeTimer);
  noticeTimer = window.setTimeout(() => {
    notice = "";
    showStrip();
  }, ms);
}

function paintCode(): void {
  highlighter.render(currentSummary()?.syntax ?? "plain", language, note.value);
}

async function detectLanguage(file: string, text: string): Promise<string | null> {
  return Pages.DetectLanguage(file, text).catch(() => null);
}

async function refreshLanguage(): Promise<void> {
  const current = currentSummary();
  if (current === undefined || current.syntax !== "code") return;
  const found = await detectLanguage(current.file, note.value);
  if (found === null || currentId !== current.id || found === language) return;
  language = found;
  paintCode();
  showStrip();
}

function render(): void {
  ribbons.render(summaries, currentId, defaultLook);
  spine.render(summaries, currentId, defaultLook);
  showStrip();
  syncEar();
  applyLook(document.documentElement, effectiveLook(currentSummary()?.look ?? "", defaultLook));
}

const autosaver = new Autosaver(
  async (id, body) => {
    const started = edits;
    if (id === currentId) setSave("saving");
    const saved = await Pages.Edit(id, body);
    summaries = summaries.map((summary) => (summary.id === id ? { ...summary, title: saved.title } : summary));
    problem = "";
    if (id === currentId && saved.file !== "") {
      setSave(saved.unsaved || edits !== started ? "unsaved" : "saved");
    } else if (id === currentId && edits === started) {
      setSave("saved");
      window.clearTimeout(savedTimer);
      savedTimer = window.setTimeout(() => announce("Saved"), SAVED_QUIET_MS);
    }
    render();
  },
  (error) => {
    setSave("unsaved");
    fail(error);
  },
);

async function refresh(): Promise<void> {
  summaries = (await Pages.List()) ?? [];
  render();
}

async function select(id: string, arrival: Arrival = "turn"): Promise<void> {
  if (id === currentId) {
    note.focus();
    return;
  }
  await autosaver.flush();
  const page = await Pages.Read(id);
  const direction = turnDirection(summaries.map((summary) => summary.id), currentId, id);
  const detected = page.syntax === "code" ? await detectLanguage(page.file, page.body) : null;
  const show = (): void => {
    if (conflictId !== id) conflictId = null;
    currentId = id;
    multi.reset();
    note.value = page.body;
    language = detected ?? "plain";
    window.clearTimeout(detectTimer);
    setSave(page.unsaved ? "unsaved" : "saved");
    render();
    paintCode();
    caretView.snap();
  };
  const arrive = (): void => {
    show();
    spine.settle(id);
    ribbons.settle(id);
  };
  if (arrival === "turn") transitions.turn(direction, show);
  else if (arrival === "rise") transitions.rise(arrive);
  else if (arrival === "fade") transitions.fade(show);
  else show();
  note.focus();
  checkSoon();
}

async function newPage(arrival: Arrival = "rise"): Promise<void> {
  await autosaver.flush();
  const page = await Pages.NewPage();
  summaries = (await Pages.List()) ?? [];
  await select(page.id, arrival);
}

async function destroyPage(): Promise<void> {
  if (currentId === null) return;
  const id = currentId;
  const closedFile = (currentSummary()?.file ?? "") !== "";
  const unsavedFile = closedFile && saveState !== "saved";
  await autosaver.flush();
  await transitions.sink([...spine.exiting(id), ...ribbons.exiting(id)]);
  try {
    await Pages.Destroy(id);
    const next = successor(summaries.map((summary) => summary.id), id);
    summaries = (await Pages.List()) ?? [];
    currentId = null;
    if (next === null) await newPage();
    else await select(next, "fade");
  } finally {
    transitions.release();
    render();
  }
  if (unsavedFile) notify("Closed with unsaved changes. They stay in Destroyed pages for 30 days.");
  else announce(closedFile ? "Closed. The file stays on disk." : "Destroyed. It stays recoverable for 30 days.");
}

async function duplicatePage(): Promise<void> {
  if (currentId === null) return;
  await autosaver.flush();
  const copy = await Pages.Duplicate(currentId);
  summaries = (await Pages.List()) ?? [];
  await select(copy.id, "rise");
}

async function toggleSyntax(): Promise<void> {
  if (currentId === null) return;
  const syntax = currentSummary()?.syntax === "code" ? "plain" : "code";
  await Pages.SetSyntax(currentId, syntax);
  await refresh();
  language = "plain";
  paintCode();
  await refreshLanguage();
  caretView.snap();
  notify(`Syntax: ${syntax === "code" ? "Code" : "Plain text"}`, LOOK_NOTICE_MS);
}

async function togglePin(): Promise<void> {
  const current = currentSummary();
  if (current === undefined) return;
  if (current.pinned) await Pages.Unpin(current.id);
  else await Pages.Pin(current.id);
  await refresh();
  if (!current.pinned) ribbons.settle(current.id);
}

async function setLook(look: string): Promise<void> {
  if (currentId === null) return;
  const saved = await Pages.SetLook(currentId, look);
  summaries = summaries.map((summary) => (summary.id === saved.id ? saved : summary));
  render();
  caretView.snap();
}

async function nextLook(): Promise<void> {
  const override = cycleLook(currentSummary()?.look ?? "", defaultLook);
  await setLook(override);
  notify(lookNotice(override, defaultLook), LOOK_NOTICE_MS);
}

async function setDefaultLook(look: string): Promise<void> {
  defaultLook = await Pages.SetDefaultLook(look);
  render();
  caretView.snap();
}

async function openPaths(paths: readonly string[]): Promise<string[]> {
  if (paths.length === 0) return [];
  await autosaver.flush();
  const opened: string[] = [];
  const failures: string[] = [];
  for (const path of paths) {
    try {
      opened.push((await Pages.OpenFile(path)).id);
    } catch (error) {
      failures.push(messageOf(error));
    }
  }
  summaries = (await Pages.List()) ?? [];
  const last = opened.at(-1);
  if (last === undefined || last === currentId) render();
  else await select(last, "rise");
  return failures;
}

async function openAndReport(paths: readonly string[]): Promise<void> {
  problem = "";
  const failures = await openPaths(paths);
  if (failures.length === 0) return;
  problem = failureMessage(failures);
  showStrip();
}

async function openTyped(path: string): Promise<void> {
  const failures = await openPaths([path]);
  if (failures.length > 0) throw new Error(failureMessage(failures));
}

async function pickAndOpen(): Promise<void> {
  const paths = (await Pages.PickFiles()) ?? [];
  if (paths.length === 0) {
    note.focus();
    return;
  }
  await openAndReport(paths);
}

function adoptPage(page: Page): void {
  summaries = summaries.map((summary) => (summary.id === page.id ? { ...summary, title: page.title, link: page.link } : summary));
}

function enterConflict(id: string): void {
  conflictId = id;
  setSave("unsaved");
  problem = "";
  render();
}

async function takeDisk(id: string): Promise<boolean> {
  const started = edits;
  const page = await Pages.TakeDisk(id);
  if (currentId !== id) return false;
  adoptPage(page);
  if (edits !== started) {
    enterConflict(id);
    return false;
  }
  const { start, end } = clampSelection(note.selectionStart, note.selectionEnd, page.body.length);
  const scroll = note.scrollTop;
  multi.reset();
  note.value = page.body;
  note.setSelectionRange(start, end);
  note.scrollTop = scroll;
  conflictId = null;
  problem = "";
  setSave("saved");
  render();
  paintCode();
  caretView.refresh();
  void refreshLanguage();
  return true;
}

async function reloadDisk(): Promise<void> {
  if (currentId === null) return;
  if (await takeDisk(currentId)) announce("Reloaded from disk");
}

async function saveAsFile(id: string): Promise<void> {
  const page = await Pages.SaveAs(id, note.value);
  note.focus({ preventScroll: true });
  if (page === null) return;
  summaries = (await Pages.List()) ?? [];
  language = "plain";
  setSave("saved");
  render();
  paintCode();
  caretView.snap();
  await refreshLanguage();
  notify(`Saved as ${fileName(page.file)}`);
}

async function saveFile(): Promise<void> {
  await autosaver.flush();
  const current = currentSummary();
  if (current === undefined) return;
  if (current.file === "") return saveAsFile(current.id);
  if (current.link === "linked" && saveState === "saved") return;
  const started = edits;
  let page: Page;
  try {
    page = await Pages.SaveFile(current.id, note.value);
  } catch (error) {
    if (!isConflictMessage(messageOf(error))) throw error;
    enterConflict(current.id);
    return;
  }
  adoptPage(page);
  problem = "";
  if (conflictId === current.id) conflictId = null;
  if (edits === started) setSave("saved");
  render();
  announce(`Saved ${fileName(current.file)}`);
}

async function writeBack(): Promise<void> {
  if (currentId === null) return;
  const id = currentId;
  await autosaver.flush();
  const started = edits;
  const page = await Pages.Overwrite(id, note.value);
  adoptPage(page);
  problem = "";
  if (edits === started) setSave("saved");
  render();
  announce("Written back to the file");
}

async function keepMine(): Promise<void> {
  if (currentId === null) return;
  const id = currentId;
  const started = edits;
  const page = await Pages.Overwrite(id, note.value);
  adoptPage(page);
  conflictId = null;
  problem = "";
  if (edits === started) setSave("saved");
  render();
  announce("Kept your version");
}

async function checkLink(): Promise<void> {
  const id = currentId;
  const current = currentSummary();
  if (id === null || current === undefined || current.file === "") return;
  const started = edits;
  const page = await Pages.Read(id);
  if (currentId !== id) return;
  const before = current.link;
  adoptPage(page);
  const settled = edits === started && autosaver.isIdle();
  const action = decide(page.link, page.unsaved || saveState !== "saved" || conflictId === id);
  if (action === "reload") {
    if (await takeDisk(id)) announce("Reloaded from disk");
    return;
  }
  if (action === "conflict") {
    enterConflict(id);
    return;
  }
  const cleared = action === "ok" && conflictId === id;
  if (cleared) conflictId = null;
  if (settled && conflictId !== id) setSave(page.unsaved ? "unsaved" : "saved");
  if (cleared || page.link !== before) render();
}

function checkSoon(): void {
  if (!panelVisible || document.visibilityState !== "visible") return;
  void serial(checkLink).catch(() => undefined);
}

async function movePage(step: number, id: string | null = currentId): Promise<void> {
  if (id === null) return;
  const moved = await Pages.MovePage(id, step);
  if (moved === null) return;
  summaries = moved;
  render();
  announce(step < 0 ? "Moved earlier" : "Moved later");
}

async function toggleFocus(): Promise<void> {
  fullFocus = !fullFocus;
  slab.toggleAttribute("data-focus", fullFocus);
  void Pages.SetDimmed(fullFocus).catch(() => undefined);
  announce(fullFocus ? "Full focus on" : "Full focus off");
}

async function toggleOnTop(): Promise<void> {
  try {
    alwaysOnTop = await Pages.SetAlwaysOnTop(!alwaysOnTop);
  } catch (error) {
    fail(error);
    return;
  }
  slab.toggleAttribute("data-top", alwaysOnTop);
  announce(alwaysOnTop ? "Always on top on" : "Always on top off");
}

async function restore(id: string): Promise<void> {
  await Pages.Restore(id);
  await refresh();
}

async function turn(step: 1 | -1): Promise<void> {
  const next = neighbour(summaries.map((summary) => summary.id), currentId, step);
  if (next !== null) await select(next);
}

async function hide(): Promise<void> {
  await autosaver.flush();
  await Pages.HidePanel();
}

function pageState(): PageState {
  const current = currentSummary();
  const moves = moveOptions(summaries, currentId);
  return {
    canMoveEarlier: moves.earlier,
    canMoveLater: moves.later,
    fullFocus,
    alwaysOnTop,
    hasPage: current !== undefined,
    pinned: current?.pinned ?? false,
    file: current?.file ?? "",
    link: current?.link ?? "",
    unsaved: fileUnsaved(),
    look: current?.look ?? "",
    syntax: current?.syntax ?? "plain",
    defaultLook,
    launchAtLogin,
    summonCenter: shortcutLabel(summon.center, mac),
    summonSlab: shortcutLabel(summon.slab, mac),
    summonIsDefault: summon.center === DEFAULT_CENTER && summon.slab === DEFAULT_SLAB,
  };
}

async function perform(command: Command): Promise<void> {
  switch (command.kind) {
    case "newPage":
      return newPage();
    case "find":
      multi.collapse();
      return finder.open();
    case "togglePin":
      return togglePin();
    case "destroyPage":
      return destroyPage();
    case "duplicate":
      return duplicatePage();
    case "toggleSyntax":
      return toggleSyntax();
    case "nextLook":
      return nextLook();
    case "format":
      return runFormat(
        command.format,
        { text: () => note.value, selections: multi.selections },
        {
          run: (id, text) => Pages.RunFormat(id, text),
          copy: (text) => navigator.clipboard.writeText(text),
          tell: notify,
          replace: (replacements) => (multi.active() ? multi.replaceAll(replacements) : replaceInNote(note, replacements)),
        },
      );
    case "setLook":
      return setLook(command.look);
    case "setDefaultLook":
      return setDefaultLook(command.look);
    case "restore":
      return restore(command.id);
    case "openFile":
      return openTyped(command.path);
    case "pickFiles":
      return pickAndOpen();
    case "move":
      return movePage(command.step);
    case "toggleFocus":
      return toggleFocus();
    case "toggleOnTop":
      return toggleOnTop();
    case "toggleLogin":
      return toggleLogin();
    case "setSummon":
      return setSummon(command.which, command.shortcut);
    case "resetSummon":
      return resetSummon();
    case "saveFile":
      return saveFile();
    case "writeBack":
      return writeBack();
    case "reloadDisk":
      return reloadDisk();
  }
}

const palette = createPalette({
  note,
  page: pageState,
  destroyed: async () => (await Pages.Destroyed()) ?? [],
  formats: () => formats,
  perform: (command) => serial(() => perform(command)),
});

const handlers: Record<Action, () => Promise<void>> = {
  newPage: () => newPage(),
  previousPage: () => turn(-1),
  nextPage: () => turn(1),
  moveEarlier: () => movePage(-1),
  moveLater: () => movePage(1),
  destroyPage,
  toggleSyntax,
  nextLook,
  palette: async () => palette.open(),
  browsePages: async () => {
    multi.collapse();
    finder.open();
  },
  openFile: pickAndOpen,
  saveFile,
  hide,
};

document.addEventListener("keydown", (event) => {
  if (palette.isOpen() || finder.isOpen()) return;
  const action = actionFor(event);
  if (action === null) return;
  event.preventDefault();
  void go(handlers[action]);
});

note.addEventListener("input", () => {
  if (currentId === null) return;
  edits += 1;
  problem = "";
  showStrip();
  window.clearTimeout(savedTimer);
  setSave("unsaved");
  autosaver.schedule(currentId, note.value);
  paintCode();
  window.clearTimeout(detectTimer);
  detectTimer = window.setTimeout(() => void refreshLanguage(), DETECT_QUIET_MS);
});

window.addEventListener("blur", () => void autosaver.flush());
function unveil(): void {
  slab.removeAttribute("data-away");
  slab.removeAttribute("data-leaving");
}

function panelChanged(visible: boolean): void {
  panelVisible = visible;
  if (visible) {
    unveil();
    checkSoon();
    void loadThemes();
    void loadSettings();
    return;
  }
  slab.setAttribute("data-away", "");
  multi.collapse();
  palette.close();
  finder.close(false);
  void autosaver.flush();
}

document.addEventListener("visibilitychange", () => panelChanged(!document.hidden));
for (const wake of ["keydown", "pointerdown"]) document.addEventListener(wake, () => slab.getAttribute("data-leaving") === null && slab.removeAttribute("data-away"), true);
window.addEventListener("focus", () => slab.getAttribute("data-leaving") === null && slab.removeAttribute("data-away"));
Events.On("panel-leaving", (event) => slab.toggleAttribute("data-leaving", Boolean(Array.isArray(event.data) ? event.data[0] : event.data)));
Events.On("panel-visible", (event) => panelChanged(Boolean(Array.isArray(event.data) ? event.data[0] : event.data)));

const DEFAULT_CENTER = "Alt+D";
const DEFAULT_SLAB = "Alt+Shift+D";

let launchAtLogin = false;
let summon = { center: DEFAULT_CENTER, slab: DEFAULT_SLAB };

async function loadSettings(): Promise<void> {
  const [login, keys] = await Promise.all([Pages.LaunchAtLogin().catch(() => launchAtLogin), Pages.SummonShortcuts().catch(() => summon)]);
  launchAtLogin = login;
  summon = keys;
}

async function toggleLogin(): Promise<void> {
  launchAtLogin = await Pages.SetLaunchAtLogin(!launchAtLogin);
  announce(launchAtLogin ? "Launch at login on" : "Launch at login off");
}

async function setSummon(which: "center" | "slab", shortcut: string): Promise<void> {
  summon = await Pages.SetSummonShortcut(which, shortcut);
  notify(`Summon shortcut: ${shortcutLabel(shortcut, mac)}`);
}

async function resetSummon(): Promise<void> {
  summon = await Pages.ResetSummonShortcuts();
  notify("Summon shortcuts: back to the defaults");
}

let knownProblems = "";

async function loadThemes(): Promise<void> {
  const list = await Pages.Themes().catch((error: unknown) => {
    fail(error);
    return null;
  });
  if (list === null) return;
  if (setCustomLooks(list.themes ?? [])) render();
  const problems = list.problems ?? [];
  const summary = JSON.stringify(problems);
  if (summary === knownProblems) return;
  knownProblems = summary;
  const first = problems[0];
  if (first !== undefined) notify(`Theme ${first.file}: ${first.reason}`);
}

async function start(): Promise<void> {
  defaultLook = await Pages.DefaultLook().catch((error: unknown) => {
    fail(error);
    return INITIAL_LOOK;
  });
  formats = (await Pages.Formats().catch((error: unknown) => {
    fail(error);
    return null;
  })) ?? [];
  await loadThemes();
  await loadSettings();
  summaries = (await Pages.List()) ?? [];
  const last = summaries.at(-1);
  if (last === undefined) await newPage("none");
  else await select(last.id, "none");
  requestAnimationFrame(() => requestAnimationFrame(() => document.documentElement.setAttribute("data-fade", "")));
}

window.setInterval(checkSoon, LINK_POLL_MS);

Events.On("files-dropped", (event) => void go(() => openAndReport(droppedPaths(event.data))));

void go(start);
