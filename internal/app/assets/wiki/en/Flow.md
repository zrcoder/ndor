Flow describes flowcharts in XGo: nodes, shapes, styles and connections. The preview on the left updates as you run, and the top-right button exports an SVG. It sits beside `ndor` and `turtle` and suits diagrams, processes and dependency graphs.

## Usage

Write XGo code in the editor on the right, then click the run button at the bottom right (or press `Ctrl+R`). The help button at the bottom left (or `Ctrl+H`) opens these docs.

Flow computes node positions and edge routes for you: describe which nodes exist and which one connects to which. The download button above the preview saves the current diagram as `flow.svg`.

## Hello Flow

```go
a := node("Start").shape("diamond")
b := node("Process").fill("red")
link link
```

`node("...")` creates a node and returns it; `link link` creates an edge from `a` to `b` (label is optional). Use the returned value for further setup.

## Chaining

The returned values can also set their properties in a chain, equivalent to assigning line by line:

```go
node("Start").shape("circle")
node("Check").shape("diamond").fill("#fef3c7").stroke("#f59e0b")
a := node("A")
b := node("B")
link link
```

`style()` creates a reusable style object. `shape(...)`, `style(...)`, and `body(...)` can be chained.

## Nodes and shapes

The argument of `node` is the node's text. Use `\n` to break it into lines:

```go
start := node("Prepare\ndata").shape("oval")
```

`shape` accepts the values below (case-insensitive). The default is a rectangle:

| Shape | Description |
| ----- | ----------- |
| `rectangle` | Rectangle (default) |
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
node("Passed?").shape("diamond")
node("Database").shape("hexagon")
node("Done").shape("circle")
```

Use `icon(name)` to add an icon. When an icon is set, `label` can be empty (icon only).

Supported icons: `database`, `server`, `disk`, `internet`, `cloud`, `user`, `users`, `api`, `browser`, `mobile`, `mail`, `lock`, `settings`, `folder`, `file`, `queue`, `function`, `search`, `shield`, `key`, `bug`, `terminal`, `package`.

```go
node("User").icon("user")
node("").icon("server")
node("DB").icon("database")
```

## Styles

Set styles directly on a node/edge:

```go
node("Success").fill("#dcfce7").stroke("green").color("#14532d").strokeWidth(2)
```

For reuse, create a style with `style()` and apply with `.style(s)`; `copy()` clones it. Node and edge styles are independent.

## Connections and labels

`link link` draws an arrowed curve from `a` to `b`. The label may be omitted:

```go
a := node("A")
b := node("B")
c := node("C")
link link
link link
```

The argument order sets the direction: the arrow points at the second node. A node may have many edges, and many nodes may feed into one.

## Containers

`body(func(){ ... })` turns a node into a container. Nodes created inside the function become its children:

```go
var x, y, z *Node
node("A").body(func() {
    x = node("x")
    y = node("y")
    link link
})

b := node("B").body(func() {
    z = node("z")
})

link link
link link
```

Nodes can link across containers. Containers/nodes have a transparent background by default; set `fill` in `style` when needed. Calling `direction direction` inside a container `body` sets that container's direction.

## Layout

Flow lays the diagram out automatically:

- Directed edges create layers: an edge starts one layer above where it ends
- Nodes in a layer are placed side by side and centered as a row
- Nodes with no edges sit in the top layer
- Cycles and back edges are placed after the nodes already processed, so they may cross

`direction direction` sets the overall flow: `down` (default), `up`, `left` or `right`. With `right`, layers become columns and the first node sits on the left:

```go
direction direction
a := node("Request")
b := node("Handler")
link link
```

There are no manual coordinates or layout engine choices. To express order, draw an edge.

## SVG export

The download button above the preview produces a standalone `flow.svg`:

- Every node, text, arrow and edge label is included
- The system's reduced-motion preference (`prefers-reduced-motion`) is respected

Preview and export share the same layout data. Text width is estimated while laying out, so a particular font may wrap slightly differently between the preview and the SVG.

## Sequence diagram

Call `sequence()` to switch to a sequence diagram. `node` creates a participant (`.shape("actor")` renders a person icon), and `link` creates a message.

```go
sequence
autonumber

a := node("Alice").shape("actor")
b := node("Bob")

link a, b, "Hello"
link(a, b, "Work").activate()
link(b, a, "Done").dotted().deactivate()
```

`autonumber()` shows message numbers; `activate()` / `deactivate()` on a message activate/deactivate the target participant; `deactivate pay` deactivates a participant explicitly. Blocks: `alt/else_/end`, `opt/end`, `loop/end`, `par/and/end`, `critical/option/end`, `break_/end`.

```go
sequence
shop := node("Checkout service")
pay := node("Payment provider")

link(shop, pay, "Authorize").activate()
alt "Approved"
	link(pay, shop, "OK").dotted()
else_ "Declined"
	link(pay, shop, "No").dotted()
end
deactivate pay
opt "Customer opted in"
	link shop, pay, "Save token"
end
```

Also: `box "name" ... end` groups participants; `note "right"/"left"/"over", node, "text"` (`over` can take two nodes); `node(...).type("boundary")` sets participant type; `create node` / `destroy node`; message `.async()`.

## Commands

| Command | Description | Arguments |
| ------- | ----------- | --------- |
| `node(label)` | Create a node and return it | `label`: node text, a string; `\n` starts a new line |
| `link link` | Create an edge from `a` to `b` and return it | `label`: optional edge text; omit for no label |
| `direction direction` | Set overall direction; inside a container `body` it sets that container's direction | `name`: `down` (default), `up`, `left` or `right` |
| `sequence()` | Switch to a sequence diagram | none |
| `autonumber()` | Show message numbers in sequence diagrams | none |

Returned values support chaining:

| Method | Description |
| ------ | ----------- |
| `shape(name)` | Set the shape; returns the node |
| `icon(name)` | Set the icon; returns the node |
| `style(s)` | Apply a style; returns the node/edge |
| `body(func(){...})` | Turn the node into a container and create children inside the function; returns the node |

Edge methods: `thick()`, `dotted()`, `bi()` (bidirectional), `noArrow()` (no arrowheads), `head("circle"|"cross"|"arrow"|"none")`, `tail(...)`; in sequence diagrams also `activate()` / `deactivate()`.

## Node fields

| Field | Type | Description |
| ----- | ---- | ----------- |
| `shape` | string | Shape, `rectangle` by default |

`shape` values are listed above (case-insensitive); unknown values fall back to a rectangle.

## Edge fields

| Field | Type | Description |
| ----- | ---- | ----------- |
| `label` | string | Edge text, set by the third argument of `link` |

## style properties

`style()` creates a reusable style. Node and edge share the same type; each side reads only the properties it knows. Use `copy()` to clone and modify.

| Method | Applies to | Description |
| -- | ---- | ---- |
| `fill(v)` | node | Fill color |
| `stroke(v)` | node/edge | Stroke/border color |
| `strokeWidth(v)` | node/edge | Stroke width |
| `color(v)` | node | Text color |
| `opacity(v)` | edge | Opacity |
| `arrowThick()` | edge | Thick line |
| `arrowDotted()` | edge | Dotted line |
| `arrowBi()` | edge | Bidirectional arrow |
| `arrowHead(v)` | edge | End marker: `arrow`/`circle`/`cross`/`none` |
| `arrowTail(v)` | edge | Start marker: `arrow`/`circle`/`cross`/`none` |

```go
n := node("Node").fill("#dbeafe").stroke("#3b82f6").strokeWidth(2).color("#1e3a8a")
link(n, node("B")).stroke("transparent")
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
