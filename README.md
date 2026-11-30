# Ndor

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/ndor)

`Ndor` is an app with which you can draw by codes, for kids and coders~

![ndor](ndor2.png)
![turtle](turtle1.png)

It contains two drawing modules, one coding game and a JSON viewer, all driven by code in [XGo](https://xgo.dev):

- **ndor** — free drawing with a canvas and a shape/path API (`circle`, `rectangle`, `bezier`, `fill`, `stroke`, colors, text, transforms...).
- **turtle** — turtle graphics on a grid, where a turtle moves with `step`, `left`/`right`, `pen`, `color` and `width`, and the drawing is animated stroke by stroke.
- **star** — a turtle-based level game for kids: guide Gopher through every star to finish a level. XGo is just the teaching language; the goal is to learn programming and engineering ideas.
- **JSON** — paste JSON and explore it as a collapsible tree.

## gui

A native GUI version built with [mygo](https://github.com/egoist/mygo), with all three in one window. Switch between `ndor`, `turtle` and `star` using the tabs.

## cli

The CLI generates SVG drawings for the **ndor** module.

Install with Go:

```shell
go install github.com/zrcoder/ndor/cmd/ndor@latest
```

Run:

```shell
ndor {source file}
```

> The argument is the code source file(xxx.xgo or xxx.md), the cli will generate an SVG as xxx.svg or an HTML as xxx.html.

## develop

`ndor` is implemented with Go.

If you want to run `ndor` on your local machine：

1. Install `git`, `Go` and [`task`](https://taskfile.dev)
2. Clone the repo

   ```shell
   git clone https://github.com/zrcoder/ndor
   ```

3. Run
   - gui app:

     ```shell
     task gui
     ```

   - cli app

     ```shell
     task cli -- internal/examples/ndor/rainbow.xgo
     task cli -- cmd/ndor/examples/hello.md
     ```
