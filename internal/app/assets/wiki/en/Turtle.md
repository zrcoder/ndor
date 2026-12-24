Turtle is a small drawing app: use code to move a turtle across a grid, turn it and lower the pen to draw shapes.

## Usage

Type XGo code in the editor on the right, then click the run button at the bottom right (or press `Ctrl+R`). The help button at the bottom left (or `Ctrl+H`) opens help and examples.

The origin is at the center of the canvas, the `x` axis points right and `y` axis points up, and the turtle starts at the origin facing up; `step 1` covers one grid cell.

## Hello Turtle

```go
color red
step 5
right 90
step 5
```
> Lines starting with `"//"`, and blocks wrapped in `"/*"` and `"*/"`, are comments and are ignored.

## API

| Command | Description             | Args   | Notes                                                     |
| ------- | ----------------------- | ------ | --------------------------------------------------------- |
| step    | Move forward by n steps | 1      | Fractional steps allowed; 1 step = 1 grid cell; negative moves backward (`step -3`) |
| left    | Turn left               | 1      | Degrees, counter-clockwise                                |
| right   | Turn right              | 1      | Degrees, clockwise                                        |
| color | Set pen color          | 1/3/4  | Color name ("red"), hex ("#f00"), or r, g, b[, a] (0–255, a defaults to 255; alpha supported) |
| width | Set pen width          | 1      | Line width in pixels, default 2; applies to later strokes |
| pen     | Lift or lower the pen   | 0 or 1 | `up` moves without drawing; `down` or no args lowers it (default) |
| clear   | Clear canvas and reset  | 0      | Turtle returns to the origin facing up; color and width reset |
| home    | Return to origin        | 0      | Also restores the initial heading; keeps the drawing and pen style |

`step` count must be a number, and `color` arguments must be valid colors; mistakes are marked on the corresponding line in the editor.
