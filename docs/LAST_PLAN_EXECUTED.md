# Plan F1: Íconos `camera`, `joystick`, `printer`, `paperclip`

## Ecosystem search
- `webtyp/icons` ya agrupa los glifos compartidos (un paquete por glifo, `Ref` sin etiqueta WASM y `Def()` en `svg.go` bajo `//go:build !wasm`).
- Ninguno de los 4 glifos existe aún como paquete en `webtyp/icons`, aunque ya están listados en `README.md`.
- **Decisión:** extender `webtyp/icons` con 4 subpaquetes nuevos.

## Puerta de diseño (`api-design`)
1. **Prior art:** Heroicons, Lucide, FontAwesome (un glifo por símbolo con `currentColor`).
2. **Novice-name test:** `camera.Ref`, `joystick.Ref`, `printer.Ref`, `paperclip.Ref` + `Def()`.
3. **Complexity ledger:** +0 conceptos, +0 caminos paralelos, 4 paquetes siguiendo la convención exacta de `trash/`.
4. **Where:** `webtyp/icons/{camera,joystick,printer,paperclip}`.
5. **What it deletes:** nada (capacidad nueva; elimina la necesidad de incrustar SVG a mano en `components/mediaviewer`, `components/photocapture` y `clinical_encounter`).

## Archivos
- `camera/{camera.go,svg.go,svg_test.go}` (fuente: `~/Dev/Pkg/Archive/module_photo/icon-camera.svg`, `icons.Solid`).
- `joystick/{joystick.go,svg.go,svg_test.go}` (fuente: `~/Dev/Resources/iconos/iconosSVG/icon-joystick.svg` `path11`, `icons.Solid`).
- `printer/{printer.go,svg.go,svg_test.go}` (fuente: `~/Dev/Resources/iconos/iconosSVG/085-printer-opt.svg`, `sprite.Define` con 2 paths).
- `paperclip/{paperclip.go,svg.go,svg_test.go}` (fuente: `~/Dev/Resources/iconos/iconosSVG/206-attachment.svg`, `icons.Solid`).
- `icons_test.go`: agregar los 4 glifos al test de consumidor.

## Verificación
- `gotest` en `webtyp/icons`.
