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
| fill | Fill current path with current color | 0 or 1 | Clears the path afterwards; "Preserve" keeps it |
| stroke | Stroke current path with current color | 0 or 1 | Clears the path afterwards; "Preserve" keeps it |
| clip | Clip later drawing to current path | 0 | Clears the path; multiple clips intersect |
| clear | Drop what was drawn, use the current color as the picture background | 0 | |
| lineWidth | Set line width | 1 | Line width |
| rotate | Rotate the coordinate system around a point | 3 | Pivot x, y and angle in degrees (positive = counter-clockwise); later drawing only, consecutive calls accumulate |
| translate | Translate the coordinate system | 2 | x, y offset of the new origin; later drawing only |
| scale | Scale the coordinate system | 2 | x and y scale factors; later drawing only |
| push | Save the current drawing state (push) | 0 | Saves the coordinate system, colors, dashes and line width |
| pop | Restore the latest saved state (pop) | 0 | Restores that state; does nothing on an empty stack and leaves existing drawings alone |

