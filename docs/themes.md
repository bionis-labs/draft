# Custom themes

A theme is one JSON file in `~/.draft/themes/`. The file name (without `.json`) is its id: lowercase letters, digits and hyphens, at most 40 characters. `paper`, `obsidian` and `cyber` are taken.

Draft reads the folder at start and each time it is summoned, so a new or edited file shows up without a restart. The theme joins the built-in looks in Cmd+Shift+T, in "Look for this page…" and in "Default look for new pages…". A page that used a theme whose file was deleted shows the default look.

A file that cannot be used is skipped, and the bottom bar names the file and the reason once. Unknown fields and color names are errors.

```json
{
  "name": "Solar Dusk",
  "base": "obsidian",
  "scheme": "dark",
  "font": "Georgia, serif",
  "colors": { "bg": "#1c1814", "accent": "#e0a458" }
}
```

| Field | Meaning |
|---|---|
| `name` | Shown in the bottom bar and the palette. Defaults to the id |
| `base` | The built-in look every missing color comes from. Default `obsidian` |
| `scheme` | `dark` or `light`. Set it when the theme flips its base's polarity |
| `font` | A CSS font-family list for the note text |
| `colors` | Any of the color names below as `#rrggbb` (no alpha) |

Color names: `bg panel ink dim head accent line hover row row-ink sel sel-ink sel-code caret scroll lift mark mark-now s-kw s-str s-num s-com s-fn s-type s-prop s-op s-var`. The full description of each, the readability rules and the built-in values are in the skill.

## The skill

On start Draft writes `~/.draft/skills/draft-themes/SKILL.md` and `example.json` if they are not there. It never overwrites them. The skill is a plain `SKILL.md` with an example, so an agent that reads skills from that folder can write and check a theme without more help. More skills can go in sibling folders.

## How it is built

`domain.Theme` validates a spec. `drivers/themefs` reads and seeds the folder. `usecases/themes` lists them. The frontend keeps the custom looks in `looks.ts` and applies one as its base look plus inline custom properties, so every rule written for the base still applies.
