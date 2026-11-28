# Wails 3 shell

Facts checked against the Wails 3 documentation (Context7, `v3.wails.io`, library `/llmstxt/v3_wails_io_llms_txt`) and by building and running the app on macOS on 2026-11-26. Anything not run is listed under Open items.

## What the shell is

Draft is one process. `cmd/draft` loads config, opens the notebook through `bridges.New`, then calls `desktop.Run`, which takes the single-instance lock, sweeps expired trash once and logs the count. `drivers/desktop` creates the Wails app with one bound service, `Pages`, and one window that loads the embedded frontend. The page calls `Pages` through generated TypeScript bindings. There is no HTTP API and no second process.

| Place | Holds |
|---|---|
| `drivers/desktop/app.go` | `Options`, `Run`: the app, the window, the closing hook, the global shortcut |
| `drivers/desktop/pages.go` | `Pages`, the bound service: `List`, `Read`, `NewPage`, `Edit`, `Pin`, `Unpin`, `SetLook`, `Destroy`, `Restore`, `Destroyed`, `OpenFile`, `TakeDisk`, `Overwrite`, `PickFiles` |
| `drivers/desktop/wire.go` | The wire structs `Page`, `Summary`, `Destroyed` and the functions that map use case views onto them |
| `drivers/desktop/failure.go` | Error mapping at the edge |
| `drivers/desktop/slab.go`, `placement.go` | Show, hide, toggle and the right slab arithmetic (`SlabBounds`) |
| `drivers/desktop/tray.go` | The tray icon and its two items |
| `frontend/embed.go` | `Assets()` over `frontend/dist`. Only `cmd` imports it |
| `frontend/bindings/` | Generated bindings, committed so a fresh clone type-checks |

Only `drivers/desktop` and `cmd/draft` may import Wails. `internal/archtest` enforces it, and no exception was added.

## Wire types and errors

The bindings come from the structs in `wire.go`, never from `domain` or use case types. Each has `json` tags in lower camel case, so the TypeScript fields read `id`, `title`, `daysLeft`. Methods take `context.Context` first; Wails passes the call context and leaves it out of the generated signature.

`Pages` maps errors before they leave Go, so the page only shows `error.message`:

| Error | Message |
|---|---|
| `domain.ErrNotFound` | That page no longer exists. |
| `domain.ErrConflict` | That page changed somewhere else. Try again. |
| `domain.ErrInvalid` with a `*domain.ValidationError` (found with `errors.AsType`) | The `<field>` `<reason>`. For example "The look is not paper, obsidian or cyber." |
| `domain.ErrInvalid` without one | That request was not valid. |
| anything else | Something went wrong. Your pages are untouched. The error is logged with `slog` under the key `error` and the operation name. Page bodies are never logged |

## Window behaviour

| Behaviour | How | Docs page |
|---|---|---|
| No Dock icon | `Mac.ActivationPolicy: ActivationPolicyAccessory`, plus `LSUIElement` in `build/darwin/Info.plist` and `Info.dev.plist` so the bundle never flashes in the Dock | Application options (Mac) |
| Close hides | `window.RegisterHook(events.Common.WindowClosing, ...)` calls `Hide` then `e.Cancel()`. `ApplicationShouldTerminateAfterLastWindowClosed` is left unset | Lifecycle, Window events |
| Summon from anywhere | `app.GlobalShortcut.Register("Alt+D", ...)` for the centered view and `"Alt+Shift+D"` for the side slab. The callback runs on its own goroutine | Global shortcuts |
| Toggle | Hide when the window is visible and focused. Otherwise place, show and focus | |
| Esc hides | `HideOnEscape: true` on the window, and the page also hides on Esc through the runtime (`Window.Hide()` from `@wailsio/runtime`) after flushing a pending save | Window options |
| One instance | `SingleInstance` with unique id `com.bionislabs.draft`. A second launch exits with code 0 and the first re-places, shows and focuses its window | Single instance |
| First show | On `events.Common.WindowRuntimeReady`, so the first frame already has content. `ApplicationStarted` is too early: the screen list is still empty | Window events |
| Tray | `app.SystemTray.New()` with `SetIcon`, `SetTooltip` and a menu with "Show Draft" and "Quit" (`app.Quit()`) | System tray |

The window is frameless, not resizable, hidden at creation, and its background is the opaque Obsidian `#0B0C0E`. No translucency, no private macOS API, no build tag.

## Right slab placement

`SlabBounds(workArea)` returns a rectangle 380 wide (or the work area width if that is narrower) and as tall as the work area, with its right edge on the work area's right edge. `slab.place` reads `app.Screen.GetPrimary().WorkArea` (logical pixels, menu bar and Dock already excluded) and calls `window.SetBounds`. It runs every time the window is shown, so a changed display layout is picked up. Center float is not built.

Checked on this Mac with `DRAFT_LOG_LEVEL=debug`: work area `{0 0 1920 1080}`, computed and read-back bounds `{1540 0 380 1080}`, and `CGWindowListCopyWindowInfo` listed the window on screen at X 1540, Y 0, 380 by 1080. This Mac hides the menu bar and the Dock, so the work area equals the screen. A screen with a visible menu bar has not been checked.

## The page

Plain TypeScript and Vite. No UI framework, and nothing in the shipped app runs Node. The page holds no business rules: it lists titles, shows a textarea, autosaves, and sends the chords below to `Pages`. Titles come back from Go after each save.

| Chord | Action |
|---|---|
| Cmd+N | New page |
| Cmd+Shift+Up, Cmd+Shift+Down | Previous page, next page |
| Cmd+Shift+X | Destroy this page (recoverable for 30 days) |
| Cmd+Shift+P | Pin or unpin |
| Esc | Hide the window |
| Tab | Types a tab character |

Ctrl is accepted wherever Cmd is. Letters and arrows are read from `event.key`, nothing is bound to punctuation and nothing uses Alt. The mapping is the pure function `actionFor` in `src/keys.ts`.

Autosave (`src/autosave.ts`) waits 150 ms after typing stops. Saves run one at a time in order, so a slow save cannot land after a newer one. Switching page, destroying, hiding, window blur and the page going hidden all flush a pending save first.

`npm run check` runs `tsc --noEmit` and then `node --test` over `src/**/*.test.ts` (18 tests: chords, page list moves, autosave timing and ordering). The gate runs it. Test files are excluded from `tsc` so no `@types/node` is needed.

## Versions

| Piece | Version |
|---|---|
| Go | 1.27.4 |
| `github.com/wailsapp/wails/v3` | v3.1.0 |
| `wails3` CLI | v3.1.0. Keep it the same as the module |
| `@wailsio/runtime` | 3.1.0 |
| TypeScript, Vite | 7.0.2, 8.4.0 (`^7.0.2`, `^8.2.4`) |

The linker prints "built for newer macOS version" warnings on macOS. They come from the cgo target and are harmless.

## Tasks

`Taskfile.yml` and `build/` come from `wails3 init -n draft -t vanilla` (TypeScript is the vanilla template's default) and are trimmed: no iOS, Android, server-mode or Docker-image tasks. App name `Draft`, identifier `com.bionislabs.draft`, binary `bin/draft`. `build/config.yml` holds the product info and `wails3 update build-assets` regenerates the plists and platform files from it.

| Command | Does |
|---|---|
| `wails3 build` | Generates bindings, builds the frontend, builds `bin/draft` |
| `wails3 task package` | Builds `bin/draft.app` and signs it ad hoc |
| `wails3 task run` | Builds and runs a dev bundle |
| `wails3 dev` | Dev mode with Vite and rebuild on Go changes |
| `wails3 task gate` | `./scripts/gate.sh` |

Binding generation is `wails3 generate bindings -ts -i ./cmd/draft`. It runs on every build and rewrites `frontend/bindings`. Commit the result when the wire structs change. Only macOS was built and run. The Windows and Linux task lines follow the template with `./cmd/draft` as the package and are untested.

## Developing

```sh
DRAFT_ROOT=/tmp/draft-dev DRAFT_LOG_LEVEL=debug ./bin/draft
```

`DRAFT_ROOT` points the notebook at a throwaway folder. Debug logging prints every binding call with its arguments and result, so use it only with test notes.

## Open items

- Not run: the global shortcut firing, the tray icon and its menu, Esc inside the focused textarea (native `HideOnEscape` and the page handler are both in, which one fires is unverified), focus returning to the previous app after a hide, placement on a screen with a visible menu bar, and `wails3 dev`.
- The tray uses the colored app icon at 44 px. A template icon (black and clear) would suit the macOS menu bar better.
- `drivers/desktop/tray.png` is a copy of `build/appicon.png` scaled down, and the app icon is a placeholder drawn for this skeleton.
- Center float, palette, ribbons, spine and look switching are the next step.
- Code signing and notarisation, and Windows and Linux passes (shortcut, tray and placement differ per platform).
