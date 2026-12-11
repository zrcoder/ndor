Flow describes flowcharts in XGo: nodes, shapes, styles and connections. The preview on the left updates as you run, and the top-right button exports an SVG. It sits beside `ndor` and `turtle` and suits diagrams, processes and dependency graphs.

## Usage

Write XGo code in the editor on the right, then click the run button at the bottom right (or press `Ctrl+R`). The help button at the bottom left (or `Ctrl+H`) opens these docs.

Flow computes node positions and edge routes for you: describe which nodes exist and which one connects to which. The download button above the preview saves the current diagram as `flow.svg`.

## Hello Flow

```c
a := node("Start")
a.shape = "diamond"
b := node("Process")
b.style = {
    fill: "red"
}
con := connect(a, b, "OK")
con.animated = true
```

`node("...")` creates a node and returns it; `connect(a, b, "label")` creates an edge from `a` to `b`. Use the returned values to set shapes, styles and animation.

## Chaining

The returned values can also set their properties in a chain, equivalent to assigning line by line:

```c
node("Start").shape("circle")
node("Check").shape("diamond").style({
    fill: "#fef3c7",
})
a := node("A")
b := node("B")
connect(a, b, "Next").animated(true)
```

The chainable methods are `shape(...)`, `style({...})` and `animated(...)` on an edge. Chaining and line-by-line assignment can be mixed.

## Nodes and shapes

The argument of `node` is the node's text. Use `\n` to break it into lines:

```c
start := node("Prepare\ndata")
start.shape = "oval"
```

`shape` accepts the values below (case-insensitive). The default is a rectangle:

| Shape | Description |
| ----- | ----------- |
| `rectangle` | Rectangle (default); `border-radius` rounds its corners |
| `diamond` | Diamond, often used for decisions |
| `circle` | Circle |
| `oval` | Oval |
| `hexagon` | Hexagon |

```c
check := node("Passed?")
check.shape = "diamond"
db := node("Database")
db.shape = "hexagon"
end := node("Done")
end.shape = "circle"
```

## Styles

Assign an object to a node's `style` to set fill, stroke, text and corners:

```c
b := node("Success")
b.style = {
    fill: "#dcfce7",
    stroke: "green",
    font-color: "#14532d",
    stroke-width: 2,
    border-radius: 12,
    bold: true,
}
```

Common keys are `fill`, `stroke`, `font-color`, `stroke-width`, `border-radius`, `bold` and `italic`. Colors may be `#rgb`, `#rrggbb`, `#rgba`, `#rrggbbaa` with alpha, or a name such as `red`, `green`, `blue` or `orange`. The API tab lists every key, default and color name.

## Connections and labels

`connect(a, b, "label")` draws an arrowed curve from `a` to `b`. The label may be empty:

```c
a := node("A")
b := node("B")
c := node("C")
connect(a, b, "")
connect(b, c, "Next")
```

The argument order sets the direction: the arrow points at the second node. A node may have many edges, and many nodes may feed into one.

## Animated edges

Set an edge's `animated` to `true` to make it a moving dashed line:

```c
a := node("Request")
b := node("Response")
con := connect(a, b, "HTTP")
con.animated = true
```

The dashes keep moving in the preview, and the exported SVG keeps the same animation. Animation is visual only; it does not affect layout.

## Layout

Flow lays the diagram out automatically:

- Directed edges create layers: an edge starts one layer above where it ends
- Nodes in a layer are placed side by side and centered as a row
- Nodes with no edges sit in the top layer
- Cycles and back edges are placed after the nodes already processed, so they may cross

There are no manual coordinates, direction options (such as left to right) or layout engine choices. To express order, draw an edge.

## SVG export

The download button above the preview produces a standalone `flow.svg`:

- Every node, text, arrow and edge label is included
- Animated edges use CSS `@keyframes`
- The system's reduced-motion preference (`prefers-reduced-motion`) is respected

Preview and export share the same layout data. Text width is estimated while laying out, so a particular font may wrap slightly differently between the preview and the SVG.

## Relationship to D2

Flow aims to cover the most common D2 flowchart features, not to be fully compatible with D2. The [D2 Tour](https://d2lang.com/tour) is useful background, but Flow does not support:

- Containers, groups and nested diagrams
- Icons, images, Markdown / LaTeX / HTML labels
- `direction`, layout engines (dagre, ELK, TALA) and other layout controls
- Themes, dark mode and Sketch mode
- Custom edge styles, arrow shapes and label positions
- Variables, imports, templates, links and tooltips
- PNG / PDF / PPT and other export formats
- Panning, zooming or drag editing in the preview

If you need nodes, shapes, styles, connections, labels and animated edges, Flow covers it.
