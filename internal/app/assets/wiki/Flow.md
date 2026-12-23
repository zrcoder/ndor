Flow 用 XGo 代码描述流程图：节点、形状、样式和连线。左侧实时预览，右上角可导出 SVG。它和 `ndor`、`turtle` 并列，适合画框图、流程、依赖关系这类结构图。

## 使用说明

在右侧编辑区写 XGo 代码，点击右下角的运行按钮（或按 `Ctrl+R`）执行；左下角的帮助按钮（或按 `Ctrl+H`）打开文档。

节点的位置和连线走向由 Flow 自动计算，你只需要描述“有哪些节点”和“谁连到谁”。预览右上角的下载按钮把当前图表保存为 `flow.svg`。

## Hello Flow

```go
a := node("开始").shape("diamond")
b := node("处理").fill("red")
link link
```

`node("...")` 新建一个节点并返回它，`link link` 新建一条从 `a` 指向 `b` 的连线（标签可省略）。返回值可用来继续设置。

## 链式调用

返回值也可以直接链式设置，效果和逐行赋值相同：

```go
node("开始").shape("circle")
node("判断").shape("diamond").fill("#fef3c7").stroke("#f59e0b")
a := node("A")
b := node("B")
link link
```

`style()` 创建可复用样式对象，`shape(...)` / `style(...)` / `body(...)` 可链式调用。

## 节点与形状

`node` 的参数是节点文字。文字里可以用 `\n` 换行：

```go
start := node("第一步\n准备数据").shape("oval")
```

`shape` 支持以下值（不区分大小写），默认是矩形：

| 形状 | 说明 |
| ---- | ---- |
| `rectangle` | 矩形（默认） |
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
node("通过？").shape("diamond")
node("数据库").shape("hexagon")
node("结束").shape("circle")
```

用 `icon(name)` 给节点加图标。有 icon 时 `label` 可以为空（只显示图标）。

当前支持的 icon：`database`、`server`、`disk`、`internet`、`cloud`、`user`、`users`、`api`、`browser`、`mobile`、`mail`、`lock`、`settings`、`folder`、`file`、`queue`、`function`、`search`、`shield`、`key`、`bug`、`terminal`、`package`。

```go
node("用户").icon("user")
node("").icon("server")
node("DB").icon("database")
```

## 样式

可以直接在节点/连线上设置样式：

```go
node("成功").fill("#dcfce7").stroke("green").color("#14532d").strokeWidth(2)
```

需要复用时，用 `style()` 创建样式对象再 `.style(s)` 应用；`copy()` 可复制后修改。节点和连线样式独立，各取自己认识的属性。

## 连线与标签

`link link` 画一条从 `a` 到 `b` 的带箭头曲线。标签可以省略：

```go
a := node("A")
b := node("B")
c := node("C")
link link
link link
```

连线方向由参数顺序决定，箭头指向第二个节点。节点可以连多条线，也可以从多个节点汇聚到同一个节点。

## 容器

`body(func(){ ... })` 可以把一个节点变成容器，在函数里创建的节点会放进这个容器：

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

容器内外的节点都可以正常连线。容器/节点默认背景透明；需要时可用 `style` 设置 `fill`。在容器 `body` 内调用 `direction direction` 可单独设置该容器方向。

## 布局

Flow 根据连线自动做分层布局：

- 有向边决定层级，边的起点在上一层，终点在下一层
- 同一层的节点水平排列并整体居中
- 没有连线的节点放在最上层
- 环形和回边会排在已处理节点的后面，复杂时可能交叉

`direction direction` 指定整体方向：`down`（默认）、`up`、`left`、`right`。设为 `right` 时层级变成列，第一个节点在最左边：

```go
direction direction
a := node("请求")
b := node("处理")
link link
```

目前不提供手动坐标或布局引擎选择。想表达先后关系，就连一条边。

## 导出 SVG

预览右上角的下载按钮会生成独立的 `flow.svg`：

- 包含所有节点、文字、箭头和连线标签
- 尊重系统的“减少动态效果”设置（`prefers-reduced-motion`）

预览和导出使用同一套布局数据。文字宽度在布局时是估算的，个别字体下预览和 SVG 的换行宽度可能略有差异。

## 时序图

调用 `sequence()` 切换为时序图。`node` 表示参与者（`.shape("actor")` 可显示为小人），`link` 表示消息。

```go
sequence
autonumber

a := node("Alice").shape("actor")
b := node("Bob")

link a, b, "Hello"
link(a, b, "Work").activate()
link(b, a, "Done").dotted().deactivate()
```

`autonumber()` 显示消息序号；消息上的 `activate()` / `deactivate()` 用于激活/取消激活目标参与者；`deactivate pay` 可单独取消激活。块结构用 `alt/else_/end`、`opt/end`、`loop/end`、`par/and/end`、`critical/option/end`、`break_/end`。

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

其他：`box "name" ... end` 分组参与者；`note "right"/"left"/"over", node, "text"`（`over` 可传两个节点）；`node(...).type("boundary")` 设置参与者类型；`create node` / `destroy node`；消息 `.async()`。

## 命令

| 命令 | 说明 | 参数 |
| ---- | ---- | ---- |
| `node(label)` | 新建节点，返回该节点 | `label`：节点文字，字符串，可用 `\n` 换行 |
| `link link` | 新建从 `a` 到 `b` 的连线，返回该连线 | `label`：可选连线文字，不传则无标签 |
| `direction direction` | 设置整体布局方向；在容器 `body` 内调用可设置该容器方向 | `name`：`down`（默认）、`up`、`left`、`right` |
| `sequence()` | 切换为时序图 | 无 |
| `autonumber()` | 时序图显示消息序号 | 无 |

返回值可以直接链式调用：

| 方法 | 说明 |
| ---- | ---- |
| `shape(name)` | 设置形状，返回节点 |
| `icon(name)` | 设置图标，返回节点 |
| `style(s)` | 应用样式，返回节点/连线 |
| `body(func(){...})` | 把节点变成容器，在函数里创建子节点；返回节点 |

连线还支持：`thick()`、`dotted()`、`bi()`（双向）、`noArrow()`（无箭头）、`head("circle"|"cross"|"arrow"|"none")`、`tail(...)`；时序图里还支持 `activate()` / `deactivate()`。

## 节点字段

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| `shape` | 字符串 | 形状，默认 `rectangle` |

`shape` 取值为上表所列，不区分大小写；未知值按矩形处理。

## 连线字段

| 字段 | 类型 | 说明 |
| ---- | ---- | ---- |
| `label` | 字符串 | 连线文字，创建时由 `link` 的第三个参数设置 |

## style 属性

`style()` 创建样式，节点和连线共用同一类型；各自只取自己认识的属性。`copy()` 可复制一份再修改。

| 方法 | 适用 | 说明 |
| -- | ---- | ---- |
| `fill(v)` | 节点 | 填充色 |
| `stroke(v)` | 节点/边 | 线条/边框色 |
| `strokeWidth(v)` | 节点/边 | 线宽 |
| `color(v)` | 节点 | 文字颜色 |
| `opacity(v)` | 边 | 透明度 |
| `arrowThick()` | 边 | 粗线 |
| `arrowDotted()` | 边 | 虚线 |
| `arrowBi()` | 边 | 双向箭头 |
| `arrowHead(v)` | 边 | 终点：`arrow`/`circle`/`cross`/`none` |
| `arrowTail(v)` | 边 | 起点：`arrow`/`circle`/`cross`/`none` |

```go
n := node("节点").fill("#dbeafe").stroke("#3b82f6").strokeWidth(2).color("#1e3a8a")
link(n, node("B")).stroke("transparent")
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
