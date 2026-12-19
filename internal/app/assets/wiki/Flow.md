Flow 用 XGo 代码描述流程图：节点、形状、样式和连线。左侧实时预览，右上角可导出 SVG。它和 `ndor`、`turtle` 并列，适合画框图、流程、依赖关系这类结构图。

## 使用说明

在右侧编辑区写 XGo 代码，点击右下角的运行按钮（或按 `Ctrl+R`）执行；左下角的帮助按钮（或按 `Ctrl+H`）打开文档。

节点的位置和连线走向由 Flow 自动计算，你只需要描述“有哪些节点”和“谁连到谁”。预览右上角的下载按钮把当前图表保存为 `flow.svg`。

## Hello Flow

```go
a := node("开始")
a.shape = "diamond"
b := node("处理")
b.style = {
    fill: "red"
}
con := connect(a, b, "确认")
```

`node("...")` 新建一个节点并返回它，`connect(a, b, "标签")` 新建一条从 `a` 指向 `b` 的连线。返回值用来设置形状、样式和动画。

## 链式调用

返回值也可以直接链式设置，效果和逐行赋值相同：

```go
node("开始").shape("circle")
node("判断").shape("diamond").style({
    fill: "#fef3c7",
})
a := node("A")
b := node("B")
connect(a, b, "下一步")
```

可链式调用的方法有 `shape(...)`、`style({...})`、`body(func(){...})`。链式调用和逐行赋值可以混用。

## 节点与形状

`node` 的参数是节点文字。文字里可以用 `\n` 换行：

```go
start := node("第一步\n准备数据")
start.shape = "oval"
```

`shape` 支持以下值（不区分大小写），默认是矩形：

| 形状 | 说明 |
| ---- | ---- |
| `rectangle` | 矩形（默认），可用 `border-radius` 调圆角 |
| `diamond` | 菱形，常用于判断 |
| `circle` | 圆 |
| `oval` | 椭圆 |
| `hexagon` | 六边形 |
| `square` | 正方形 |
| `page` | 折角纸页 |
| `parallelogram` | 平行四边形 |
| `document` | 底边波浪的文档 |
| `cylinder` | 圆柱，常用于数据库 |
| `queue` | 队列，一端开口 |
| `package` | 包裹 |
| `step` | 流程步骤，两端带箭头 |
| `callout` | 标注气泡 |
| `stored_data` | 存储数据，开口管道 |
| `person` | 人物 |
| `cloud` | 云 |

```go
check := node("通过？")
check.shape = "diamond"
db := node("数据库")
db.shape = "hexagon"
end := node("结束")
end.shape = "circle"
```

## 样式

给节点的 `style` 赋一个对象，可以设置填充、描边、文字和圆角：

```go
b := node("成功")
b.style = {
    fill: "#dcfce7",
    stroke: "green",
    font-color: "#14532d",
    stroke-width: 2,
    border-radius: 12,
    bold: true,
}
```

常用键有 `fill`、`stroke`、`font-color`、`stroke-width`、`border-radius`、`bold`、`italic`。颜色可写 `#rgb`、`#rrggbb`、带透明度的 `#rgba`、`#rrggbbaa`，或 `red`、`green`、`blue`、`orange` 等颜色名。完整键、默认值和颜色列表见 API 页。

## 连线与标签

`connect(a, b, "标签")` 画一条从 `a` 到 `b` 的带箭头曲线。标签可以为空：

```go
a := node("A")
b := node("B")
c := node("C")
connect(a, b, "")
connect(b, c, "下一步")
```

连线方向由参数顺序决定，箭头指向第二个节点。节点可以连多条线，也可以从多个节点汇聚到同一个节点。

## 容器

`body(func(){ ... })` 可以把一个节点变成容器，在函数里创建的节点会放进这个容器：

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

容器内外的节点都可以正常连线。容器/节点默认背景透明；需要时可用 `style` 设置 `fill`。

## 布局

Flow 根据连线自动做分层布局：

- 有向边决定层级，边的起点在上一层，终点在下一层
- 同一层的节点水平排列并整体居中
- 没有连线的节点放在最上层
- 环形和回边会排在已处理节点的后面，复杂时可能交叉

`direction(name)` 指定整体方向：`down`（默认）、`up`、`left`、`right`。设为 `right` 时层级变成列，第一个节点在最左边：

```go
direction("right")
a := node("请求")
b := node("处理")
connect(a, b, "")
```

目前不提供手动坐标或布局引擎选择。想表达先后关系，就连一条边。

## 导出 SVG

预览右上角的下载按钮会生成独立的 `flow.svg`：

- 包含所有节点、文字、箭头和连线标签
- 尊重系统的“减少动态效果”设置（`prefers-reduced-motion`）

预览和导出使用同一套布局数据。文字宽度在布局时是估算的，个别字体下预览和 SVG 的换行宽度可能略有差异。

## 和 D2 的关系

Flow 的目标是覆盖 D2 里最常用的流程图能力，而不是完整兼容 D2。你可以参考 [D2 Tour](https://d2lang.com/tour) 了解这些概念的背景，但下面这些 D2 特性 Flow 暂不支持：

- 分组和嵌套图（容器已支持基础用法）
- 图标、图片、Markdown / LaTeX / HTML 标签
- 布局引擎（dagre、ELK、TALA）等布局控制
- 主题、暗色模式、Sketch 手绘模式
- 自定义边样式、箭头形状、标签位置
- 变量、导入、模板、链接和提示
- PNG / PDF / PPT 等其它导出格式
- 预览中的平移、缩放和拖拽编辑

如果只需要节点、形状、样式、连线、标签和容器，Flow 就够用了。

## 命令

| 命令 | 说明 | 参数 |
| ---- | ---- | ---- |
| `node(label)` | 新建节点，返回该节点 | `label`：节点文字，字符串，可用 `\n` 换行 |
| `connect(a, b, label)` | 新建从 `a` 到 `b` 的连线，返回该连线 | `label`：连线文字，可为空字符串 |
| `direction(name)` | 设置整体布局方向，在代码开头调用一次 | `name`：`down`（默认）、`up`、`left`、`right` |

返回值可以直接链式调用：

| 方法 | 说明 |
| ---- | ---- |
| `shape(name)` | 设置形状，返回节点 |
| `style({...})` | 设置样式，返回节点 |
| `body(func(){...})` | 把节点变成容器，在函数里创建子节点；返回节点 |

例如 `node("A").style({ fill: "red" })`。链式方法与字段赋值等价，可以混用。

## 节点字段

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| `shape` | 字符串 | 形状，默认 `rectangle` |
| `style` | 对象 | 节点样式，键见下表 |

`shape` 取值为上表所列，不区分大小写；未知值按矩形处理。

## 连线字段

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| `label` | 字符串 | 连线文字，创建时由 `connect` 的第三个参数设置 |

## style 键

| 键 | 类型 | 说明 | 默认值 |
| -- | ---- | ---- | ------ |
| `fill` | 颜色 | 填充色 | 透明（未设置时） |
| `stroke` | 颜色 | 边框色 | `#646c7c` |
| `font-color` | 颜色 | 文字颜色 | `#181c26` |
| `stroke-width` | 数字 | 边框宽度 | `1.5` |
| `border-radius` | 数字 | 矩形圆角半径，其它形状忽略 | `8` |
| `bold` | 布尔 | 文字加粗 | `false` |
| `italic` | 布尔 | 文字斜体 | `false` |

样式对象可以只写需要的键，其余使用默认值：

```go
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

不支持手动坐标和布局引擎选择。自环没有专门布局。
