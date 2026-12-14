# Draft

This is my note-taking app.

It only does that.

Yep, that's it. It takes notes.

Press a shortcut from anywhere, write, press Esc. Draft saves itself and gets out of the way. No accounts, no sync, no AI, no network requests. Just pages.

macOS 12 or later, Apple Silicon and Intel. Windows and Linux are on the list.

## Install

```sh
brew install --cask bionis-labs/tap/draft
```

Or download `Draft.dmg` from the [releases](https://github.com/bionis-labs/draft/releases) page, open it and drag Draft to Applications. It is one universal build for both kinds of Mac.

Draft is signed ad hoc and not notarised yet. Homebrew clears the quarantine flag for you. With the DMG, right-click the app and choose Open the first time.

## Using it

| Do this | Press |
|---|---|
| Summon or hide Draft, centered | `Option+D` |
| Summon or hide Draft as a slab on the right edge | `Option+Shift+D` |
| Everything else, by typing its name | `Cmd+K` |
| Browse and search your pages | `Cmd+P` |
| New page | `Cmd+N` |
| Previous or next page | `Cmd+Shift+Up` and `Cmd+Shift+Down` |
| Save a note as a real file, or write a file back | `Cmd+S` |
| Open files | `Cmd+O` |
| Destroy this page (undo with `Cmd+Z`) | `Cmd+W` |
| Switch between plain text and code | `Cmd+Shift+C` |
| Next look | `Cmd+Shift+T` |

`Option+D` is taken from every other app while Draft runs, so on a US keyboard you lose the ∂ character. If that hurts, change the shortcut: open the palette and type "summon".

The full map, with the reasoning behind every key, is in [docs/design/shortcuts.md](docs/design/shortcuts.md).

## What it does

- **Pages.** One page per thought. Ribbons across the top, a spine you can open, drag to reorder.
- **Saves itself.** Every keystroke. Notes live as plain text files in `~/.draft/pages`, so you can open them in any editor and back them up with anything.
- **Real files too.** Open a file, edit it, save with `Cmd+S`. Turn a note into a file with the same shortcut.
- **Multiple carets.** `Option+Up`, `Option+Down`, `Option+click`, `Cmd+Shift+L`, the usual suspects.
- **Syntax highlighting** when a page is code, picked by file extension.
- **Looks.** Paper (warm white, brick red ribbon), Obsidian (black, amber ribbon) and Cyber (night purple, hot pink ribbon), per page or as the default. `Cmd+Shift+T` cycles them. [Write your own](docs/themes.md) by dropping a JSON file in `~/.draft/themes`. There is even a skill file, so your coding agent can make one for you.
- **Command palette.** `Cmd+K` finds everything that is not a shortcut, by typing its name.
- **Full focus**, **always on top**, and **launch at login**, all in the palette.
- **A trash** with a restore command, because fingers are fast.

## What it will not do

Accounts, sync, AI, network requests, folders, tags, collaboration, plugins, a markdown preview, a settings window with eleven tabs. If you need those, you have good options. This one is for the note you want to write in the next two seconds.

## Build it yourself

You need Go 1.27, Node, and the [Wails 3](https://v3.wails.io) CLI.

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 build
bin/draft
```

Draft writes a log to `~/.draft/logs/draft-YYYY-MM-DD.log`, one file per day, and deletes files older than 7 days when it starts or rolls to a new day. It records the summon shortcuts, the tray, show and hide, and a warning when the main thread stops responding. Set `DRAFT_LOG_LEVEL=debug` for more.

Run the checks (Go tests with the race detector, the architecture rules, the frontend tests):

```sh
./scripts/gate.sh
```

Releases are built on a macOS runner when a `v*` tag is pushed: GoReleaser makes the `Draft.app` zips and the Homebrew cask, then `scripts/dmg.sh` makes the universal `Draft.dmg` and attaches it to the release. To try the build locally without publishing:

```sh
goreleaser release --snapshot --clean --skip=publish
sh scripts/dmg.sh dist
```

## How it is built

Go and Wails 3, with a plain TypeScript frontend and no framework. The Go side is layered (`domain`, `usecases`, `drivers`, `bridges`) and a test fails if a layer imports the wrong neighbour. [docs/engineering](docs/engineering/README.md) has the layout and the reasons.

[GLOSSARY.md](GLOSSARY.md) lists the words the product uses, so that "page", "look" and "destroy" mean one thing each.

## Contributing

Issues and pull requests are welcome. Small and focused wins. Run `./scripts/gate.sh` before you push, and keep the code free of comments, since the names are supposed to do that job.

## License

MIT. See [LICENSE](LICENSE).
