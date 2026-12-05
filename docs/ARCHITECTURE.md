# Architecture

## The split

Every glyph is two packages, separated by folder, never by a build tag:

| File | Package | Exports | Reaches |
|---|---|---|---|
| `<glyph>/<glyph>.go` | `<glyph>` | `const Ref = svg.Icon("<id>")` | browser **and** server |
| `<glyph>/buildassets/svg.go` | `buildassets` | `func Def() sprite.Definition` | build time only (`sitec`) |

`Ref` is a `webtyp.com/svg.Icon`, which is just a `string`. Rendering it
(`Ref.Render(class)`) produces `<svg class=...><use href="#<id>"/></svg>` — no
geometry, just a pointer to a symbol that `sitec` will have injected.

`Def()` returns a `webtyp.com/svg/sprite.Definition` (id + viewBox +
`<path>` body). `sprite` serializes SVG through `webtyp/json` +
`webtyp/model`, so it must never reach the browser. The folder guarantees it:
only a sprite producer (a component's `buildassets/svg.go`) imports
`<glyph>/buildassets`, and `sitec` refuses a page or edge build that reaches
any `buildassets` package, naming the import chain (vanilla-extract's
`.css.ts`: it runs at build time and nothing of it ships).

## The shared builder

`webtyp.com/icons/buildassets` holds one function:

```go
func Solid(ref svg.Icon, viewBox, d string) sprite.Definition
```

It is `sprite.Define(ref, viewBox, sprite.Path(d))` — the call every glyph's
`Def()` would otherwise repeat verbatim. It keeps the glyph-family convention
(one closed path, `fill="currentColor"`, FontAwesome-style viewBox) in one
place. Consumers never import it; only the glyphs' `buildassets/svg.go` files do.

## How a consumer wires it

```mermaid
flowchart TD
    REF["glyph.Ref"] --> RENDER["component Render() → &lt;use href='#id'&gt;"]
    DEF["glyph/buildassets.Def()"] --> ICONSVG["component buildassets.IconSvg() → *sprite.Sprite"]
    ICONSVG --> SITEC["sitec extracts the sprite at build time"]
    SITEC --> PAGE["&lt;symbol&gt; injected once into &lt;body&gt;"]
    RENDER --> PAGE
```

1. The component's render code imports `<glyph>` and renders `Ref`.
2. The component's `buildassets/svg.go` imports `<glyph>/buildassets` and lists the `Def()` of every glyph it renders.
3. `sitec` collects every `Definition`, dedups by id (first occurrence wins) and injects one `<symbol>` per id: two components referencing `trash` yield one symbol in the page.

## The pre-publish check

```bash
GOOS=js GOARCH=wasm go list -deps $(go list ./... | grep -v /buildassets) | grep webtyp/svg/sprite   # MUST be empty
```

It fails only if a glyph's root package imports geometry.
