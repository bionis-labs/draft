# Engineering proposal

Draft follows the Go engineering conventions Bionis Labs uses for its other desktop apps: layered, domain-driven and test-first. This page lists the conventions, what is different for Draft, and how the code is laid out. The core described here is built. The Wails shell is in `wails-shell.md`.

## Inherited unchanged

- Layers `domain`, `usecases`, `drivers`, `bridges`, with `config`, `cmd` and `internal` around them. Imports point inward only.
- `domain` and `usecases` use the standard library only. They never read the clock or the environment and carry no struct tags.
- Ports are small interfaces declared by the use case that needs them, in `ports.go`.
- Parse, don't validate. Domain types have unexported fields and are never serialised.
- Zero comments, except `// shortcut: <limit>, <when to upgrade>`.
- No `util`, `common` or `helpers`. Functions stay under 80 lines. Black-box tests with hand-written fakes and `testify/require`. A contract suite for every port with two adapters.
- `internal/archtest` enforces the layer and style rules. A gate script runs format, vet, tests with `-race` and the frontend type check. Never add an exception.
- Commit subjects read `area: lowercase imperative`.

## Different on purpose

| The usual Bionis Labs app | Draft | Why |
|---|---|---|
| A separate engine process, a Wails shell that only opens a window, all calls over loopback HTTP | One process. Wails services bound to the web view, plus typed events | Draft has no agents and no long-running work. A second process costs startup time and gives nothing back. The summon has to take tens of milliseconds |
| SQLite event log is the source of truth | Plain files in `~/.draft/pages`, decided below | Notes must outlive the app |
| Bound services rejected (Wails would be the only way in) | Bound services accepted, kept thin | The same use cases can later be served another way, since the binding lives in `drivers/desktop` |
| Roster, board, runs, personas | Notebook, pages, real files, trash | Different product |

The Wails rule still holds: only `drivers/desktop` and `cmd/draft` may import it. The bound service in `drivers/desktop` maps wire types to use case input and view types. The bindings that Wails generates (TypeScript) come from those wire types, never from `domain`.

## Layout

```
draft/
├── cmd/draft/main.go            load config, wire, sweep the trash, run the Wails app
├── config/                      environment into one typed Config
├── domain/                      Page, PageID, Body, Look, FilePath, TrashedPage and their rules
├── usecases/
│   ├── capture/                 new page, edit a page (autosave)
│   ├── notebook/                list, pin, unpin, set a page's look
│   ├── trash/                   destroy, restore, list destroyed, sweep after 30 days
│   └── files/                   open a real file as a page, once
├── drivers/
│   ├── filestore/               pages as text files in ~/.draft/pages, state.json, trash folder, real files
│   ├── memory/                  the same store in memory, for tests
│   ├── desktop/                 Wails: window, global shortcut, tray, hide on close, bound service
│   └── system/                  clock and time-ordered ids
├── bridges/                     composition root
├── frontend/                    the web UI, embedded
├── internal/{archtest,contract}
└── docs/
```

Domain events are left out on purpose. Storage is plain files, so there is no event log to feed, and the aggregate behaviours return new values. Add events when something needs to react to a change.

The use case ports are small and declared by their consumers. `filestore` and `memory` both satisfy `internal/contract.Store`, and `filestore` also reads real files for `files.Disk`.

`transform` deserves its own package: formatting JSON, sorting lines and converting timestamps are pure functions with good tests, and the palette is a thin list over them.

## Storage

| | One file per page in a folder | One SQLite file |
|---|---|---|
| Survives the app | Yes. Open in any editor, back up with anything | Needs a reader |
| Autosave per keystroke | Write a temp file, rename. Fast for small text | A small transaction |
| Order, pins, trash | A tiny state file, or file names | Columns |
| Search across 5,000 pages | Scan, still fast for plain text | Indexed |
| Matches the promise of full export | Directly | By export |
| Crash safety | Rename is atomic | WAL |

Decided: files in a folder, `~/.draft/pages`. Pages are small and few. The "notes outlive the app" principle is worth more than indexed search, and `memory` plus `filestore` is the usual pair behind one contract suite.

Details that follow from the decisions:

- Destroyed pages move to a trash folder next to `pages` and are deleted after 30 days. The expiry runs when the app starts and once a day while it is resident.
- Order, pins and per-page look overrides live in one small state file beside the pages, written with the same temp-and-rename. The default look lives there too.
- A real file is a page that points at a path on disk. Draft keeps a private copy of the last text it synced in `~/.draft/shadow`, and compares the file against that copy whenever the page is loaded. The page then reports a link: linked (file equals the copy), gone (file missing, the page keeps the copy) or changed (file differs from the copy). Edits to a real file page never touch the file: they go to a work copy in `~/.draft/work`, and the page reports `unsaved` while that copy differs from the synced one. Only `Commit` (Cmd+S or the ear) writes the file, and it refuses when the file changed outside Draft and differs from the page's text. Committing a gone page recreates the file. The page offers `TakeDisk` (accept the file's text) and `Overwrite` (write my text over the file, or back into a missing one). The desktop shell polls the open page about every 1.5 s while the window is visible, instead of a platform file watcher: it reloads silently when the page has no unsaved change and shows one line when it has.
- Destroying a real file page removes it from the notebook. It never deletes the file on disk.
- The syntax choice is plain text or code. Language detection for code is a pure function in `transform`, and a real file uses its extension first.

## Wails 3 facts this relies on

All checked with Context7 against `v3.wails.io`.

- `app.GlobalShortcut.Register("Alt+D", ...)` summons the window centered from anywhere, and `"Alt+Shift+D"` as the side slab. No Hammerspoon needed.
- A `WindowClosing` hook that calls `Hide` and cancels the event keeps the app resident. Do not set `ApplicationShouldTerminateAfterLastWindowClosed`.
- `ActivationPolicyAccessory` removes the Dock icon. `SystemTray.AttachWindow` can show the window under a menu bar icon and hide it on blur.
- `SetPosition`, `SetSize`, `Center` and `GetScreen` cover every placement except "beside the app you are in", which needs another app's window frame. Wails cannot read it. A small macOS accessibility driver of our own would.
- The chosen looks are fully opaque, so Draft does not need `MacBackdropTranslucent` or the `private_mac_apis` build tag.
- `Service` registration and `wails3 generate bindings` give typed calls from the frontend.

## The editor

The editor stays a native `textarea`. Several carets are drawn over it and edited by our own engine, which was chosen over CodeMirror 6 after a spike (CodeMirror stays the way out if real files above about 2,000 lines become normal).

- `multi-engine.ts` is pure: selections, per-range edits, line duplication, Cmd+Shift+L matching, and vertical placement from pixel positions (`Probe`: the x and y of an offset), so tabs, proportional text and wrapped lines line up. `multi-history.ts` groups the native undo steps of one multi-caret edit.
- `multi-mirror.ts` measures offsets in a hidden copy of the text that shares the textarea's font and padding. `multi-view.ts` owns the events, draws the carets and the secondary selections in two layers, runs each edit as one native `execCommand` per caret, and sends one `input` event so autosave runs once.
- With one caret nothing here runs: no mirror, no layout reads. Keys the engine does not know collapse to one caret.
- Formats read every caret and selection through `planFormats` in `scopes.ts` and replace all the ranges as one undo step.
- `frontend/browser/multi-caret.mjs` drives the built page in headless Chrome against a mock Wails runtime (`npm run build` first, then `npm run check:browser`).

## Risks to measure early

1. Summon latency of a hidden, resident window on the target Mac, measured with the first keystroke.
2. Memory held by a resident web view.
3. A keystroke typed while the window is still appearing must not be lost.
4. Autosave under a crash and under a full disk.
5. A platform file watcher in place of the polling, if polling ever costs too much.
6. Building and summoning on Windows and Linux. Wails makes the three platforms easy to target, but global shortcuts, tray behavior and window placement differ and need a pass on each.
