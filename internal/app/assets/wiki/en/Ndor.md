2021, the Year of the Ox, I welcomed my first child and started writing this project. The goal is to use this program to spark my child's interest in programming.

This is a practical and fun app where you can draw by writing code.

## Usage

We draw in a 2D coordinate system.

`ndor` uses the [XGo](https://xgo.dev) programming language. Write code in the editor on the right, then click the run button at the bottom right (or press `Ctrl+R`). The help button at the bottom left (or `Ctrl+H`) opens the docs and examples.

Commands such as `circle` and `rectangle` only add shapes to the current path; nothing is painted until you call `fill`, `stroke` or `clip`. `fill` and `stroke` clear the path afterwards unless you pass `preserve`.

## Hello World

```go
// Set current color to light green
color lightgreen

// Add a circle with center and radius to the current path
circle 0, 0, 300

// Fill the current path with the current color
fill
```

> Lines starting with `"//"` or blocks wrapped in `"/*"` and `"*/"` are comments and are ignored.
>
> `x` goes left to right, `y` goes bottom to top; angles are in degrees and positive means counter-clockwise.

## API

| Operation | Description | Args | Details |
| --------- | ----------- | ---- | ------- |
| rectangle | Rectangle | 4 or 5 | Bottom-left x, y, width, height; 5th param is corner radius for rounded rect |
| circle | Circle | 3 | Center x, y and radius |
| ellipse | Ellipse | 4 | Center x, y, horizontal radius, vertical radius |
| polygon | Regular polygon | 4 or 5 | Sides, circumcircle center x, y, radius; 5th param rotates the polygon in degrees (positive = counter-clockwise) |
| from | Move pen to point | 2 | x, y coordinates |
| to | Draw line to point | 2 | End point x, y coordinates |
| bezier | Draw bezier curve to point | 4 or 6 | 2 or 3 points (x,y pairs) for quadratic/cubic bezier |
| arc | Arc | 5 | Center x, y, radius, start/end angles in degrees (positive = counter-clockwise) |
| ellipseArc | Ellipse arc | 6 | Center x, y, horizontal radius, vertical radius, start/end angles in degrees |
| dash | Set dash pattern | variable | No args = solid line; otherwise alternating on/off lengths, e.g. `dash 8, 4` |
| text | Text | 3 or 4 | text content, then x, y of the start (left end of the baseline); optional fourth arg is the font size (default 13), which applies only to this call |
| color | Set current color | 1 or 3 or 4 | Color name ("red") or hex (#f00, #ff00ff) or rgba values 0-255, alpha defaults to 255 |
| fill | Fill current path with current color | 0 or 1 | Clears the path afterwards; `preserve` keeps it |
| stroke | Stroke current path with current color | 0 or 1 | Clears the path afterwards; `preserve` keeps it |
| clip | Clip later drawing to current path | 0 | Clears the path; multiple clips intersect |
| clear | Drop what was drawn, use the current color as the picture background | 0 | |
| lineWidth | Set line width | 1 | Line width |
| rotate | Rotate the coordinate system around a point | 3 | Pivot x, y and angle in degrees (positive = counter-clockwise); later drawing only, consecutive calls accumulate |
| translate | Translate the coordinate system | 2 | x, y offset of the new origin; later drawing only |
| scale | Scale the coordinate system | 2 | x and y scale factors; later drawing only |
| push | Save the current drawing state (push) | 0 | Saves the coordinate system, colors, dashes and line width |
| pop | Restore the latest saved state (pop) | 0 | Restores that state; does nothing on an empty stack and leaves existing drawings alone |
