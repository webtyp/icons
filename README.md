# icons
<img src="docs/img/badges.svg">

Shared SVG icon set for the WebTyp framework. **One package per glyph.** A
project imports only the glyphs it uses; adding a new glyph is a new folder, it
never touches the ones already here.

## Why a whole package per icon

An icon has two halves that must reach different places:

- the **reference** — the symbol id, a plain string. This is all that may reach
  the browser (the WASM binary). It is `const Ref = svg.Icon("trash")`.
- the **geometry** — the `<path>` data and viewBox. This is build-time only: it is
  pulled out at build time by `sitec`, injected once into the page, and
  referenced by `<use href="#trash">`. Shipping it to the browser would drag
  the SVG-serialization machinery (`webtyp/json`, `webtyp/model`) into the
  bundle for nothing.

So each glyph is two packages: `<glyph>` holds `Ref`, `<glyph>/buildassets` holds
`Def()`. The browser imports the first; only a sprite producer (a
`buildassets/svg.go`) imports the second, and `sitec` refuses a page or edge
build that reaches any `buildassets` package. No build tag is involved.

## Getting started

```go
// 1. In component code (reaches the browser) — render the reference:
import "webtyp.com/icons/trash"

node := trash.Ref.Render("myapp__delete-icon")   // <svg class=...><use href="#trash"/></svg>

// 2. In your component's buildassets/svg.go — hand the geometry to your sprite so
//    sitec can extract it:
package buildassets

import (
    trash "webtyp.com/icons/trash/buildassets"
    "webtyp.com/svg/sprite"
)

func IconSvg() *sprite.Sprite {
    return sprite.NewSprite(trash.Def(), /* pencil.Def(), ... */)
}
```

The `class` you pass to `Ref.Render` is where size and colour come from — the
path itself is `fill="currentColor"`, so the box around it drives the colour
(a white-text button gives a white glyph; a red box, a red glyph).

## Glyphs

| Package | Glyph | Use |
|---|---|---|
| `icons/trash` | trash can | destructive: delete, remove, discard |
| `icons/close` | cross | dismiss: close a message, panel or chip |
| `icons/check` | check | confirm: save, accept |
| `icons/pencil` | pencil | edit: modify, rename, correct |
| `icons/note` | text lines | a remark or observation written about a record (not an edit) |
| `icons/calendar` | calendar | dates: move a booking to another day, pick a day |
| `icons/plus` | plus | additive: new, add, create |
| `icons/undo` | counter-clockwise arrow | reverse: cancel, revert, back out |
| `icons/selectall` | double check | select-all / deselect-all a list |
| `icons/laptop` | laptop | a device or computer: device lists |
| `icons/location` | map pin | a place or zone |
| `icons/network` | wired network | network interfaces, connectivity |
| `icons/terminal` | command prompt | developer tools: a console, the developer tools group |
| `icons/code` | code brackets `</>` | an API, source code: API explorer |
| `icons/database` | stack of disks | a database: tables, schema diagram |
| `icons/circleinfo` | circle with an "i" (outline) | help about a field or a module: the (i) that opens a text |
| `icons/camera` | camera | take a photo |
| `icons/shutter` | shutter | the round button that takes the photo in a live camera |
| `icons/expand` | expand | full screen: what is shown fills the screen |
| `icons/compress` | compress | exit full screen |
| `icons/joystick` | joystick | a gamepad or the endoscope button is connected (status, not a button) |
| `icons/printer` | printer | print a document |
| `icons/paperclip` | paper clip | a record has attachments; the count rides beside it |

## Adding a glyph

Copy an existing folder (`trash/`), rename the package and its files,
swap the `Ref` id, and paste the new viewBox + path into `buildassets/svg.go` via
`icons.Solid(<glyph>.Ref, viewBox, d)` (`icons` is `webtyp.com/icons/buildassets`). Keep the source a solid single-path glyph
(FontAwesome "solid" family or equivalent); anything else is not this family —
call `sprite.Define` directly in that package instead of widening `icons.Solid`.

## Docs

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — the reference/geometry split and how ssr consumes it
- [AGENTS.md](AGENTS.md) — constraints for agents adding or changing glyphs
