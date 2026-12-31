# Ndor

English | [中文](README.zh-CN.md)

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/ndor)

Draw with code, for kids and coders~

![ndor](images/ndor.png?v=4)
![turtle](images/turtle.png?v=4)
![flow](images/flow.png?v=4)

## Modules

- **ndor** — canvas drawing (`circle`, `rectangle`, `bezier`, `fill`, `stroke`, color, text, transforms).
- **turtle** — turtle graphics (`step`, `left`/`right`, `pen`, `color`, `width`), animated stroke by stroke.
- **flow** — flow diagrams (`node`, `connect`, shapes, styles, sequence).

Each module has a tutorial mode with levels, hints, and reference solutions.

## Download

Download the app from the release page: [GitHub](https://github.com/zrcoder/ndor/releases) | [Gitee](https://gitee.com/rdor/ndor/releases)

## As a library

- Go: `flow.Compile(code).SVG()` — see [examples/go](examples/go).
- XGo classfile: draw in `*_ndor.gox`, `*_turtle.gox`, `*_flow.gox` — see [examples/classfile](examples/classfile/).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the development workflow and code conventions.
