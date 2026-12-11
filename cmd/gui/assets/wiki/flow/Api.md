## 命令

| 命令 | 说明 | 参数 |
| ---- | ---- | ---- |
| `node(label)` | 新建节点，返回该节点 | `label`：节点文字，字符串，可用 `\n` 换行 |
| `connect(a, b, label)` | 新建从 `a` 到 `b` 的连线，返回该连线 | `label`：连线文字，可为空字符串 |

返回值可以直接链式调用：

| 方法 | 说明 |
| ---- | ---- |
| `shape(name)` | 设置形状，返回节点 |
| `style({...})` | 设置样式，返回节点 |
| `animated(bool)` | 设置连线动画，返回连线 |

例如 `node("A").style({ fill: "red" })`、`connect(a, b, "").animated(true)`。链式方法与字段赋值等价，可以混用。

## 节点字段

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| `shape` | 字符串 | 形状，默认 `rectangle` |
| `style` | 对象 | 节点样式，键见下表 |

`shape` 取值：`rectangle`、`diamond`、`circle`、`oval`、`hexagon`，不区分大小写。

## 连线字段

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| `label` | 字符串 | 连线文字，创建时由 `connect` 的第三个参数设置 |
| `animated` | 布尔 | 为 `true` 时显示流动的虚线动画 |

## style 键

| 键 | 类型 | 说明 | 默认值 |
| -- | ---- | ---- | ------ |
| `fill` | 颜色 | 填充色 | `#ffffff` |
| `stroke` | 颜色 | 边框色 | `#646c7c` |
| `font-color` | 颜色 | 文字颜色 | `#181c26` |
| `stroke-width` | 数字 | 边框宽度 | `1.5` |
| `border-radius` | 数字 | 矩形圆角半径，其它形状忽略 | `8` |
| `bold` | 布尔 | 文字加粗 | `false` |
| `italic` | 布尔 | 文字斜体 | `false` |

样式对象可以只写需要的键，其余使用默认值：

```c
n := node("节点")
n.style = {
    fill: "#dbeafe",
    stroke-width: 2,
    bold: true,
}
```

## 颜色

颜色是字符串，支持：

- 十六进制：`#rgb`、`#rrggbb`、`#rgba`、`#rrggbbaa`
- 颜色名：`black`、`white`、`red`、`green`、`blue`、`yellow`、`orange`、`purple`、`gray`、`grey`、`lightgray`、`lightgrey`、`darkgray`、`darkgrey`、`transparent`

无法识别的颜色使用默认色，不会报错。

## 布局

布局自动完成，没有可配置项：

- 按有向边分层，边从上层指向下层
- 同层节点水平排列并居中
- 无边节点位于最上层
- 环形和回边排在已处理节点之后，复杂时可能交叉

不支持手动坐标、布局方向和布局引擎选择。自环没有专门布局。
