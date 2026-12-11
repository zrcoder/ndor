## Commands

| Command | Description | Arguments |
| ------- | ----------- | --------- |
| `node(label)` | Create a node and return it | `label`: node text, a string; `\n` starts a new line |
| `connect(a, b, label)` | Create an edge from `a` to `b` and return it | `label`: edge text, may be an empty string |

Returned values support chaining:

| Method | Description |
| ------ | ----------- |
| `shape(name)` | Set the shape; returns the node |
| `style({...})` | Set the style; returns the node |
| `animated(bool)` | Set edge animation; returns the edge |

For example `node("A").style({ fill: "red" })` and `connect(a, b, "").animated(true)`. Chaining is equivalent to field assignment, and the two can be mixed.

## Node fields

| Field | Type | Description |
| ----- | ---- | ----------- |
| `shape` | string | Shape, `rectangle` by default |
| `style` | object | Node style; keys below |

`shape` values: `rectangle`, `diamond`, `circle`, `oval`, `hexagon` (case-insensitive).

## Edge fields

| Field | Type | Description |
| ----- | ---- | ----------- |
| `label` | string | Edge text, set by the third argument of `connect` |
| `animated` | bool | `true` draws a moving dashed line |

## style keys

| Key | Type | Description | Default |
| --- | ---- | ----------- | ------- |
| `fill` | color | Fill color | `#ffffff` |
| `stroke` | color | Border color | `#646c7c` |
| `font-color` | color | Text color | `#181c26` |
| `stroke-width` | number | Border width | `1.5` |
| `border-radius` | number | Rectangle corner radius; ignored by other shapes | `8` |
| `bold` | bool | Bold text | `false` |
| `italic` | bool | Italic text | `false` |

A style object may set only the keys it needs; the rest keep their defaults:

```c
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

There are no manual coordinates, direction options or layout engines. Self-loops have no dedicated layout.
