# Examples

Standalone XGo projects using ndor as a classfile framework (`require github.com/zrcoder/ndor vX.Y.Z //xgo:class`, `replace => ../..` for local dev). Drawings come from `internal/app/assets/practice/`.

| Example | Run | Result |
|---|---|---|
| `helloworld/` | `cd helloworld && xgo run .` | `*_ndor.gox` / `*_flow.gox` / `*_turtle.gox` → `<stem>.svg` (default export) |
| `custom/` | `cd custom && xgo run .` | `main.xgo` calls `new(<work>).svg()` (normal output) and `new(<work>).svg(true)` (hand-drawn/sketch output) |

Refresh dependencies with `xgo mod tidy` (not `go mod tidy`, which drops `//xgo:class`).
