Flow describes flowcharts in XGo: nodes, shapes, styles and connections. The preview on the left updates as you run, and the top-right button exports an SVG. It sits beside `ndor` and `turtle` and suits diagrams, processes and dependency graphs.

## Usage

Write XGo code in the editor on the right, then click the run button at the bottom right (or press `Ctrl+R`). The help button at the bottom left (or `Ctrl+H`) opens these docs.

Flow computes node positions and edge routes for you: describe which nodes exist and which one connects to which. The download button above the preview saves the current diagram as `flow.svg`.

## Hello Flow

```go
a := node("Start")
a.shape = "diamond"
b := node("Process")
b.style = {
    fill: "red"
}
con := connect(a, b, "OK")
```

`node("...")` creates a node and returns it; `connect(a, b, "label")` creates an edge from `a` to `b`. Use the returned values to set shapes, styles and animation.

## Chaining

The returned values can also set their properties in a chain, equivalent to assigning line by line:

```go
node("Start").shape("circle")
node("Check").shape("diamond").style({
    fill: "#fef3c7",
})
a := node("A")
b := node("B")
connect(a, b, "Next")
```

The chainable methods are `shape(...)`, `style({...})` and `body(func(){...})`. Chaining and line-by-line assignment can be mixed.

## Nodes and shapes

The argument of `node` is the node's text. Use `\n` to break it into lines:

```go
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
| `square` | Square |
| `page` | Page with a folded corner |
| `parallelogram` | Parallelogram |
| `document` | Document with a wavy bottom |
| `cylinder` | Cylinder, often a database |
| `queue` | Queue, open at one end |
| `package` | Package |
| `step` | Process step with pointed ends |
| `callout` | Callout bubble |
| `stored_data` | Stored data, an open pipe |
| `person` | Person |
| `cloud` | Cloud |

```go
check := node("Passed?")
check.shape = "diamond"
db := node("Database")
db.shape = "hexagon"
end := node("Done")
end.shape = "circle"
```

## Styles

Assign an object to a node's `style` to set fill, stroke, text and corners:

```go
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

```go
a := node("A")
b := node("B")
c := node("C")
connect(a, b, "")
connect(b, c, "Next")
```

The argument order sets the direction: the arrow points at the second node. A node may have many edges, and many nodes may feed into one.

## Containers

`body(func(){ ... })` turns a node into a container. Nodes created inside the function become its children:

```go
var x, y, z *Node
node("A").body(func() {
    x = node("x")
    y = node("y")
    connect(x, y, "inner")
})

b := node("B").body(func() {
    z = node("z")
})

connect(x, b, "xb")
connect(y, z, "yz")
```

Nodes can connect across containers. Containers/nodes have a transparent background by default; set `fill` in `style` when needed.

## Layout

Flow lays the diagram out automatically:

- Directed edges create layers: an edge starts one layer above where it ends
- Nodes in a layer are placed side by side and centered as a row
- Nodes with no edges sit in the top layer
- Cycles and back edges are placed after the nodes already processed, so they may cross

`direction(name)` sets the overall flow: `down` (default), `up`, `left` or `right`. With `right`, layers become columns and the first node sits on the left:

```go
direction("right")
a := node("Request")
b := node("Handler")
connect(a, b, "")
```

There are no manual coordinates or layout engine choices. To express order, draw an edge.

## SVG export

The download button above the preview produces a standalone `flow.svg`:

- Every node, text, arrow and edge label is included
- The system's reduced-motion preference (`prefers-reduced-motion`) is respected

Preview and export share the same layout data. Text width is estimated while laying out, so a particular font may wrap slightly differently between the preview and the SVG.

## Relationship to D2

Flow aims to cover the most common D2 flowchart features, not to be fully compatible with D2. The [D2 Tour](https://d2lang.com/tour) is useful background, but Flow does not support:

- Groups and nested diagrams (basic containers are supported)
- Icons, images, Markdown / LaTeX / HTML labels
- Layout engines (dagre, ELK, TALA) and other layout controls
- Themes, dark mode and Sketch mode
- Custom edge styles, arrow shapes and label positions
- Variables, imports, templates, links and tooltips
- PNG / PDF / PPT and other export formats
- Panning, zooming or drag editing in the preview

If you need nodes, shapes, styles, connections and labels, Flow covers it.

## Commands

| Command | Description | Arguments |
| ------- | ----------- | --------- |
| `node(label)` | Create a node and return it | `label`: node text, a string; `\n` starts a new line |
| `connect(a, b, label)` | Create an edge from `a` to `b` and return it | `label`: edge text, may be an empty string |
| `direction(name)` | Set the overall flow direction; call it once at the top | `name`: `down` (default), `up`, `left` or `right` |

Returned values support chaining:

| Method | Description |
| ------ | ----------- |
| `shape(name)` | Set the shape; returns the node |
| `style({...})` | Set the style; returns the node |
| `body(func(){...})` | Turn the node into a container and create children inside the function; returns the node |

For example `node("A").style({ fill: "red" })`. Chaining is equivalent to field assignment, and the two can be mixed.

## Node fields

| Field | Type | Description |
| ----- | ---- | ----------- |
| `shape` | string | Shape, `rectangle` by default |
| `style` | object | Node style; keys below |

`shape` values are listed above (case-insensitive); unknown values fall back to a rectangle.

## Edge fields

| Field | Type | Description |
| ----- | ---- | ----------- |
| `label` | string | Edge text, set by the third argument of `connect` |

## style keys

| Key | Type | Description | Default |
| --- | ---- | ----------- | ------- |
| `fill` | color | Fill color | transparent (when unset) |
| `stroke` | color | Border color | `#646c7c` |
| `font-color` | color | Text color | `#181c26` |
| `stroke-width` | number | Border width | `1.5` |
| `border-radius` | number | Rectangle corner radius; ignored by other shapes | `8` |
| `bold` | bool | Bold text | `false` |
| `italic` | bool | Italic text | `false` |

A style object may set only the keys it needs; the rest keep their defaults:

```go
n := node("Node")
n.style = {
    fill: "#dbeafe",
    stroke-width: 2,
    bold: true,
}
```

## Colors

A color is a string and may be:

- Hex: `#rgb`, `#rrggbb`, `#rgba`, `#rrggbbaa`
- A name: `black`, `white`, `red`, `green`, `blue`, `yellow`, `orange`, `purple`, `gray`, `grey`, `lightgray`, `lightgrey`, `darkgray`, `darkgrey`, `transparent`

An unknown color uses the default and raises no error.

## Layout

Layout is automatic and has no options:

- Directed edges create layers; an edge starts above where it ends
- Nodes in a layer are placed side by side and centered as a row
- Nodes with no edges sit in the top layer
- Cycles and back edges are placed after the nodes already processed, so they may cross

There are no manual coordinates or layout engines. Self-loops have no dedicated layout.
