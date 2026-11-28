---
name: draft-themes
description: Create, edit and check custom color themes (looks) for the Draft notes app. Use when the user asks for a new Draft theme, look, color scheme or palette, or wants to tweak one that already exists in ~/.draft/themes.
---

# Draft themes

Draft is a small scratch-notes app. A theme is one JSON file in `~/.draft/themes/`. Draft finds it on its own: no restart, no registration. Press Cmd+Shift+T in Draft to cycle through the looks, and the new one is in the cycle and in the palette ("Look for this page…", "Default look for new pages…").

## Make a theme

1. Pick an id: lowercase letters, digits and hyphens, at most 40 characters, for example `solar-dusk`. `paper`, `obsidian` and `cyber` are the built-in looks and cannot be used.
2. Write `~/.draft/themes/<id>.json` (copy `example.json` from this folder to start).
3. Summon Draft (Option+D) and press Cmd+Shift+T until the bottom bar says the new name. A theme that has a problem is skipped, and Draft says which file and why in the bottom bar when it is summoned.

The file name is the id. Editing a file takes effect the next time Draft is summoned. Deleting a file removes the look; pages that used it fall back to the default look.

## File format

```json
{
  "name": "Solar Dusk",
  "base": "obsidian",
  "scheme": "dark",
  "font": "\"Avenir Next\", ui-sans-serif, system-ui, sans-serif",
  "colors": {
    "bg": "#1d1a16",
    "accent": "#e0a458"
  }
}
```

All fields are optional except that a theme with no `colors` looks exactly like its base.

| Field | Meaning |
|---|---|
| `name` | Shown in the bottom bar and the palette. Defaults to the id. At most 40 characters |
| `base` | `paper`, `obsidian` (default) or `cyber`. Every color you leave out is taken from the base, so a theme can be three lines long |
| `scheme` | `dark` or `light`. Set it when the theme flips the base's polarity, so scrollbars and form controls match |
| `font` | A CSS font-family list for the note text. No `;`, braces or angle brackets |
| `colors` | Color names below, each a `#rrggbb` value. No alpha, no names, no `rgb()` |

Unknown fields or color names are errors, so typos do not pass silently.

## Color names

Surfaces and text:

| Name | Used for |
|---|---|
| `bg` | The page behind the text |
| `panel` | The palette, the finder and the bottom bar |
| `ink` | Normal text |
| `dim` | Quiet text: placeholders, hints, the strip |
| `head` | Strong text: the title, the input |
| `accent` | The one signature color: the caret mark, the focus line, the palette prompt, the selected-row bar |
| `line` | Hairlines and borders |
| `hover` | Hovered and quiet-pill backgrounds |
| `row` | The selected row in the palette |
| `row-ink` | Text on the selected row |
| `sel` | Text selection background in prose |
| `sel-ink` | Text selection foreground in prose |
| `sel-code` | Text selection background in code pages |
| `caret` | The text caret |
| `scroll` | Scrollbar thumb |
| `lift` | The shadow under the palette. Darker than `bg` on dark themes, a mid grey on light ones |
| `mark`, `mark-now` | The page marks on the ribbons and the spine, and the current page's mark. Default to `accent` and `head` |

Syntax colors for code pages: `s-kw` keyword, `s-str` string, `s-num` number, `s-com` comment, `s-fn` function, `s-type` type, `s-prop` property, `s-op` operator, `s-var` variable.

## Readability rules

A theme that cannot be read is worse than no theme. Check these contrast ratios (WCAG, computed on the final colors, including the ones inherited from the base):

- `head`, `ink` and `dim` on `bg`: at least 4.5.
- `head`, `ink` and `dim` on `panel`: at least 4.5.
- `ink` and `dim` on `hover`: at least 4.5.
- `row-ink` on `row`: at least 4.5.
- `sel-ink` on `sel`: at least 4.5.
- `accent` on `bg` and on `panel`: at least 3.
- `row-ink` on `panel`: at least 3.
- Every `s-*` color on `bg`: at least 4.5 for code to stay readable.

Relative luminance: for each channel c in 0..1, linearize with `c / 12.92` when c <= 0.03928, else `((c + 0.055) / 1.055) ^ 2.4`; `L = 0.2126 R + 0.7152 G + 0.0722 B`; ratio is `(L1 + 0.05) / (L2 + 0.05)` with L1 the lighter.

When you change `bg`, change `panel`, `hover`, `row` and `line` with it so the surfaces keep their order (panel a step away from bg, hover and row a step further).

## Built-in values to start from

Obsidian: bg `#0b0c0e`, panel `#131518`, ink `#a0a6ae`, dim `#9ba1a9`, head `#f3f4f6`, accent `#ffb224`, line `#2a2e34`, hover `#1b1e22`, row `#262a30`.
Paper (light): bg `#fbfbf9`, panel `#f0f1ef`, ink `#25282c`, dim `#5d646b`, head `#25282c`, accent `#a62f2a`, line `#b7bcc0`, hover `#e6e8e5`, row `#d6e6ae`.
Cyber: bg `#130a25`, panel `#20103d`, ink `#f9cdf6`, dim `#d8b4d7`, head `#ffffff`, accent `#ff40b9`, line `#80205d`, hover `#54368e`, row `#54368e`. Cyber also gives the caret a glow.

## Checklist before telling the user it is done

1. The file is valid JSON and sits at `~/.draft/themes/<id>.json`.
2. Every color is `#rrggbb` and every name is in the table above.
3. The contrast ratios above hold.
4. You asked the user to press Cmd+Shift+T in Draft and say whether the look reads well. You cannot see Draft's window from here unless you have a screenshot tool.
