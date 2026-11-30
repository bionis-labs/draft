# Shortcuts

Two rules. Every shortcut uses Cmd, like Cmd+K, and never Alt, except multiple carets (below). Every shortcut must work the same on a US keyboard and on a Latin American Spanish one, because Draft will be used on both. On Windows and Linux Cmd reads as Ctrl.

## The map

| Action | Chord | Notes |
|---|---|---|
| Summon or hide Draft centered, from anywhere | Option+D | The default view. Pressed again while it is showing centered, it hides. Customizable from the palette (see below). It was Cmd+Shift+Space until the first real test. It takes Option+D from every app while Draft runs, so on a US layout the ∂ character cannot be typed |
| Summon or hide Draft as the side slab | Option+Shift+D | The same window moved to the right edge. From the centered view it switches to the slab without hiding |
| Command palette | Cmd+K or Cmd+Shift+P | The door to everything not listed here. Cmd+Shift+P is the same palette for hands trained on Sublime, VS Code and Zed |
| Browse pages | Cmd+P | The contact sheet with search. Type to filter, Enter to open. Pressed inside the palette it closes the palette and opens the sheet. There is no separate page list |
| New page | Cmd+N | |
| Previous page | Cmd+Shift+Up | |
| Next page | Cmd+Shift+Down | |
| Move this page earlier | Cmd+Shift+Option+Up | Swaps the page with its neighbour in its own group (pinned among pinned, the rest among the rest). At the end of the group nothing happens. The second place Draft uses Option |
| Move this page later | Cmd+Shift+Option+Down | |
| Drag a page to a new place | Mouse drag on a page in the open spine | Press on a page, move past 5 px and the page follows the pointer while the pages it passes step aside. It stays inside its own group, pinned among pinned and the rest among the rest. Release to drop, Esc to cancel. A plain click still opens the page. The two chords above are the keyboard way |
| Destroy this page | Cmd+W or Cmd+Shift+X | Cmd+W on a real-file page closes it and leaves the file alone. Undo with Cmd+Z until you type again. |
| Open files | Cmd+O | The native file picker, with several files at once. Every file opens as a real-file page and the last one becomes current. Cancel does nothing. Dropping files on the window does the same |
| Save file | Cmd+S | Notes save themselves. A real-file page writes to its file only with this chord or by clicking the page ear (the folded corner, which stays grown while the file has unsaved text). On a note it opens the save dialog: the page becomes a real-file page at the place you pick, keeping its position, pin and look, and the note's own copy is removed. Cancel changes nothing. A file that is already open as another page is refused |
| Switch syntax | Cmd+Shift+C | Flips this page between plain text and code. The bottom bar says which for under two seconds |
| Next look | Cmd+Shift+T | Cycles this page through the three looks, each once. The one that equals the default look clears the override, so the cycle ends back on the default. The bottom bar says the look and whether it is the default or this page only ("Look: Cyber, this page only", "Look: Obsidian, default"). Not shown in full focus, where the bottom bar is hidden |
| Dismiss | Esc | Hides the window or closes the palette. With several carets it only returns to one |

Everything else is a palette command, not a chord: pin or unpin (a pinned page moves to the top of the list), duplicate, browse pages, restore a destroyed page, pick a look for this page or the default for new pages, toggle full focus, toggle always on top, every text format. A shortcut is for something frequent, safe and repeatable. Ten chords besides the palette is the budget now, because moving a page earns a pair.

## Multiple carets

This one uses Option (Alt), as in most code editors. Option appears only on the arrows, on the mouse, and (with Cmd+Shift) in the page-moving chords. Selecting by match uses Cmd.

| Action | Gesture |
|---|---|
| Add one caret above the topmost caret | Option+Up |
| Add one caret below the bottommost caret | Option+Down |
| Add a caret where you click | Option+click |
| Replace the carets with one caret per dragged line (column select) | Option+drag over several lines |
| Duplicate the lines of the selection (or the caret line) downward, keeping the caret column, or selecting the copy | Cmd+D |
| Select every match of the word or selection | Cmd+Shift+L |
| Back to one caret | Esc (with one caret Esc still hides the window), or a plain click |

Each Option+Up or Option+Down press adds one caret in the direction pressed, never one per existing caret. The new caret goes to the same horizontal position in pixels as the caret it grows from, measured on the screen, so a line indented with tabs and a line indented with spaces line up, and proportional prose lines up to the closest letter edge. A soft-wrapped line counts as several lines, so Option+Down inside a long paragraph adds a caret on its next visual line. The same rule places the carets of a column drag, and the arrows while several carets are active.

With several carets, typing, Enter, Tab, Backspace, Delete, cut, copy (the selections joined by line breaks), paste (one line per caret when the counts match), the arrow keys and Home and End act at every caret. Cmd+Z and Cmd+Shift+Z undo and redo a whole multi-caret edit in one step and bring the carets back. A text format from the palette runs at every caret and selection as one undo step. Any other key (word-wise movement, Cmd+A, double click, IME composition) returns to one caret instead of guessing. Arrows and the mouse are the same on US and Latin American keyboards, so the layout rule holds.

## Layout audit

The question for each key is whether it sits in the same place and prints the same label on a US keyboard and on a Latin American Spanish one.

| Key used | Same on both? | Why |
|---|---|---|
| Letters K, X, P, Z, J | Yes | Both are QWERTY. The Spanish layout only adds the N with tilde key |
| Enter, Space, Esc | Yes | Not layout dependent |
| Arrow keys | Yes | Not layout dependent |
| Shift, Cmd | Yes | |

Keys rejected, and why:

| Candidate | Problem |
|---|---|
| Cmd+[ and Cmd+] for page turns | On Spanish layouts the physical keys that carry the brackets on a US keyboard type accent marks, and the brackets move behind Option. The label would send a Spanish user to the wrong key, and Option is exactly what we are avoiding |
| Cmd+Shift+Left and Cmd+Shift+Right | The same on both layouts, but in a text field they select to the line start and end, which people use constantly while editing notes |
| Cmd+Up and Cmd+Down | Same on both, but they jump to the start and end of the text, so using them for pages steals a text habit. Up and Down with Shift steal much less |
| Cmd+Comma and Cmd+Period | Same on both, but macOS gives them meaning (Settings and Cancel) |
| Cmd+1 to Cmd+9 for jump to page | Same on both, but browsers reserve them. Jumping to a page is Browse pages, Cmd+P |
| Ctrl+Tab | Not a Cmd chord, and browsers reserve it |
| Cmd+Semicolon, Cmd+Slash | The slash and the semicolon need Shift on a Spanish layout |

Chords that are not browser-reserved and are not used by macOS: none of the chosen ones is. The reserved set is Cmd+N, Cmd+T, Cmd+W, Cmd+Shift+N, Cmd+Shift+T and Cmd+Q, and Cmd+Shift+R reloads a browser page.

Cmd+Backspace is not used for destroy because inside a text field it deletes to the start of the line.

## How to test it

The chords have been tried on a US layout only. Before a release:

1. Add the Spanish, Latin America input source in macOS System Settings, under Keyboard, Input Sources.
2. Switch to it and press every chord in the map in the real app. Each one must work and match its printed label.
3. In the web view, read letters from the event's key and the arrows from its key too, and do not bind anything to a punctuation key.

## Decided so far

Chords are tried on a US layout first. Some users type on a Latin American one, so the map above avoids every key that differs between them.

## Palette order and names

The root list reads in four groups, so the first rows are the ones used most and the dangerous ones are never first:

1. Anything the file on this page needs now (Write file back, Reload from disk, Save file), only when it applies.
2. Ways in: New page, Browse pages, Open file.
3. This page: Pin, Duplicate, Move earlier and later, Switch to code or plain text, Next look, Look for this page, Destroy or Close.
4. The app: Full focus, Always on top, Default look for new pages, Restore destroyed page. Text formats follow.

Toggles keep one label and show On or Off at the right, so the word you type to find them never changes. Rows that open a list show what is set now (the syntax, the look). A row shows its chord when it has one, and its state otherwise.

The groups are drawn with a hairline and a small gap while the query is empty. The selected row carries a small accent bar. The pointer only picks a row when it really moves, so a list that scrolls under a still mouse never takes the selection from the arrow keys.

## Changing the summon shortcuts

Two palette commands, "Summon shortcut, centered…" and "Summon shortcut, side slab…", each show the current chord at the right. Choosing one puts the palette in recording mode: it swallows every key, so nothing is typed, until you press a chord, and then it binds it, closes and says so in the bottom bar. Esc cancels. "Reset summon shortcuts" appears once either was changed.

A chord needs Cmd, Ctrl or Alt together with a letter, a digit, F1 to F12, Space or an arrow. Shift alone is refused, because the shortcut would fire while you type. The key is read from its physical position, so a Spanish layout records the same chord as a US one. The two views cannot share a chord. If the system or another app already owns the chord, Draft keeps the old one and says the new one is taken. The choice lives in `state.json` and is bound again at each start.

## Launch at login

The palette command "Launch at login" toggles it and shows On or Off. On macOS it writes `~/Library/LaunchAgents/com.bionislabs.draft.plist`, which runs the app at login, and turning it off removes the file. If the app is moved, it reads Off until you turn it on again, which rewrites the path. On Linux it writes an autostart entry. Windows says it is not available yet.
