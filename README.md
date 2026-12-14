# Ndor

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/ndor)

Ndor lets kids and coders draw with [XGo](https://xgo.dev) code.

![ndor](ndor3.png)
![turtle](turtle2.png)
![flow](flow.png)

## Modules

- **ndor** — canvas drawing (`circle`, `rectangle`, `bezier`, `fill`, `stroke`, color, text, transforms).
- **turtle** — turtle graphics (`step`, `left`/`right`, `pen`, `color`, `width`), animated stroke by stroke.
- **flow** — flow diagrams (`node`, `connect`, shapes, styles, animated edges, SVG export).

Each module has a tutorial mode with levels, hints, and reference solutions.

## Develop

Requires `git`, `Go`, and [`task`](https://taskfile.dev).

```shell
git clone https://github.com/zrcoder/ndor
cd ndor
task dev
```
