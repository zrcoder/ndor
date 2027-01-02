# Examples

Standalone XGo projects using ndor as a classfile framework (`require github.com/zrcoder/ndor vX.Y.Z //xgo:class`, `replace => ../..` for local dev). Drawings come from `internal/app/assets/practice/`.

| Example | Run | Result |
|---|---|---|
| `helloworld/` | `cd helloworld && xgo run .` | `*_ndor.gox` / `*_flow.gox` / `*_turtle.gox` → `<stem>.svg` (default export) |
| `app/` | `cd app && xgo run .` | `main_app.gox` sets `sketch true` and `outDir "svg"`; default export writes hand-drawn `<work>.svg` into `svg/` |
| `custom/` | `cd custom && xgo run .` | `main.xgo` calls `new(<work>).svg()` (normal output) and `new(<work>).svg(true)` (hand-drawn/sketch output) |

An optional `<name>_app.gox` project file sets default-export options: `sketch true` renders the hand-drawn style, and `outDir "svg"` writes all SVG files into that directory (default: current directory). It is a classfile config, not a Go program: no `package main` and no `func main()`.

`main.xgo` is an ordinary XGo program with `package main` and `func main()`. It replaces the default export and writes files itself with `new(<work>).svg()` or `new(<work>).svg(true)`.

`*_app.gox` can coexist with `main.xgo`, but `main.xgo` wins: `xgo run .` runs `main.xgo` and the `*_app.gox` settings do not apply.

Refresh dependencies with `xgo mod tidy` (not `go mod tidy`, which drops `//xgo:class`).
