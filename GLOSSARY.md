# Glossary

Words the product uses. Each term has one meaning. Terms marked proposed are not decided and move here only when the maintainers confirm them.

## Settled

**Draft**
The app. A notebook for unorganized scratch notes.

**Page**
One unit of writing. It has no name and no save step. Its title is its first non-empty line. A page is either a note or a real file.

**Notebook**
All the pages a person has, in one place.

**Capture**
Writing something down as it comes, with no filtering, naming or deciding.

**Review**
Looking back at pages later, on purpose, with calm. The habit is part of the idea behind Draft. The app has no review feature. How a person reviews is personal.

**Decision**
What a person does with a page when they review: keep it, polish it, act on it, hand it to someone, or destroy it.

**Pinned page**
A page that stays. It hangs as a ribbon. Opposite of a loose page.

**Loose page**
A page that is not pinned.

**Ribbon**
A pinned page, shown hanging from the top edge on the left.

**Spine**
The column of ticks on the right, one per page, that expands to show titles.

**Real file**
A page backed by a file on disk, such as `app.go` or `.zshrc`. Edits save to that file. It carries a marker in the ribbons, the spine and the strip. Opposite of a note.

**Link**
How a real file page relates to its file: linked when the file matches the text Draft last synced, gone when the file is missing, changed when another program edited it.

**Unsaved**
A real file page whose text differs from its file. Draft keeps the text safe on its own and writes the file only when told to save.

**Note**
A page stored by Draft as a plain text file in `~/.draft/pages`.

**Look**
One appearance of the app: the built-in Paper, Obsidian and Cyber, or a custom theme. There is a default for new pages and an optional override per page.

**Theme**
A custom look, one JSON file in `~/.draft/themes`. It names a built-in look as its base and overrides some colors, and Draft lists it with the built-in looks.

**Save as file**
Turn a note into a real file: Cmd+S on a note asks where to save it, writes the text there and keeps the page, in the same place with the same pin and look, as a real-file page.

**Destroy**
Remove a page. It stays recoverable for 30 days, then is gone.

**Finder**
The contact sheet opened from the palette as Browse pages: a grid of page thumbnails with a search field.

**Palette**
The command list opened with Cmd+K or Cmd+Shift+P. The only way to reach commands.

**Summon**
Make the window appear with the global shortcut. Dismiss makes it leave.
