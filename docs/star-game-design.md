# 星星游戏设计

这是面向孩子的编程入门游戏，目的是教编程及工程理念；选定 XGo 作为实现语言，但只教通用编程概念。玩家用 XGo 控制 Gopher 绘制路径、经过所有星星过关。关卡采用 CodeMonkey 式的短谜题：每关有小场景、障碍和目标星星，玩家补一小段代码解开路线。展示名 Star / 星星，内部目录 `star`。外部参考用绝对路径，项目内路径相对根目录。

## 约束

- 复用现有 turtle：`CmdQueue`、`internal/turtle.Program`、`Draw`、GUI Workspace、Gopher 帧/音效。
- 不用 Ebiten、spx、MyGo `plugins/game`、`onTouch`、实时物理；不新增依赖，不新增用户 API。
- `api/turtle.Step` 接受 `any`，用 `parse.Float` 转换 int / float64 等数字，免去初学关卡里的 `2.0` / `float64(n)`；非数字 `step` 和非法 `color` 通过 `xgoerr` 按行报错，不再静默忽略；qexp 保持默认导出，`Compile` 行为不变。
- 关卡无终点，不提供 `goal()` / `wall()` / `star()` / `count()` / 世界绑定；条件教学用 XGo 自身表达式。
- 只教通用概念：顺序、变量、算术、条件、布尔、循环、函数、数组、字符串、映射、调试与综合谜题；不教 XGo 特有语法（列表推导、类型断言、type switch、接口、复数、分数、方法表达式、结构体嵌入等）。
- 第一版不整合 Hanoi。

## 运行模型

```text
XGo 一次性执行 → CmdQueue → CompileLevel 展开 op、按关卡采样模拟 → GUI 逐帧 Advance/Draw
```

- `CompileLevel(code, level)` 用 `level.Start`（x/y/angle；度，0 向右、90 向上）初始化 `Program`；`home` 回该位置和角度。
- 每条 `step` 按回放像素步长采样（`cell=10`、`stepPixelsPerFrame=4`、`turnDegPerFrame=14`、`maxSubOps=1000`），星星和障碍都按采样点判定。
- 采样插入内部 `collect` / `stop`（非用户 DSL）：经过星星即点亮；首次撞到障碍插入 `stop` 并截断后续命令，GUI 停止动画、不播放成功音效。
- 全部星星点亮且无 `stop` 才过关：播放成功音效并 `Context.Invalidate()` 更新状态。
- 语法错误仍由原编译路径在编译期返回；撞障碍不是编译错误。

## 关卡配置

只参考 spx 的“顶层清单 + 分目录”组织方式，不用 `zorder` / `backdrops` / 精灵名 / 类型对象；绘制层级固定在代码里。JSON 存数据，代码外置 `.xgo` 保持从第 0 列开始。

```text
resources/star/
├── index.json
└── 101-hello-world/
    ├── index.json
    ├── starter.xgo
    └── solution.xgo
```

顶层 `index.json`：

```json
{
  "title": { "en": "Star", "zh-Hans": "星星" },
  "levels": ["101-hello-world", "102-values", "103-constants"]
}
```

单关 `index.json`：

```json
{
  "name": { "en": "First Light", "zh-Hans": "第一束星光" },
  "background": "#0b1020",
  "start": { "x": -20, "y": 0, "angle": 90 },
  "stars": [
    { "x": -20, "y": 20 },
    { "x": 20, "y": 20 }
  ],
  "obstacles": [
    { "x": 40, "y": 0 },
    { "x": -50, "y": 30 },
    { "x": 0, "y": -40 },
    { "x": 50, "y": -30 }
  ],
  "starter": "starter.xgo",
  "solution": "solution.xgo",
  "hint": {
    "en": "Go up twenty steps, turn right, then go forty steps.",
    "zh-Hans": "从起点向上二十格，再右转走四十格。"
  },
  "limits": { "steps": 8, "lines": 3 }
}
```

`starter.xgo`：

```xgo
step 20
right 90
step 40
```

约定：

- `Text` 一律 `{ "en": ..., "zh-Hans": ... }`，按 `c.Locale()` 选择，缺 `zh-Hans` 回退 `en`；标题、关卡名、提示都是 `Text`，代码不翻译。
- `starter` / `solution` 是同目录下的 `.xgo` 文件名，文件必须存在。
- 坐标和 XGo 距离统一放大 10 倍（`step 1` 仍是 `cell=10px`，只是数值 ×10）；+Y 向上，绘制按关卡内容自动居中并缩放；`background` 是 CSS 颜色字符串。
- `obstacles` 只给左下角 `x` / `y`；所有障碍统一为树，大小固定在代码里（宽 5、高 10 用户单位），绘制与碰撞共用该尺寸，都阻挡；外观和绘制层级不进 JSON。
- `cursor` 用 1 基的 `line` / `col` 指定代码区初始光标，指向该关要改的地方；加载关卡时定位并自动 focus 代码编辑器。
- 关卡放在 `cmd/gui/resources/star/`，与图片、wiki 一起由 `cmd/gui/app.go` 的 `//go:embed resources` 嵌入并传入各视图，不再单独 embed：进入视图只读顶层清单，选中关卡才读该关 JSON 与 `.xgo`，不预加载全部关卡；解码用标准库 `encoding/json`。

## 关卡与判定

共 44 关：`101`～`121` 与 `201`～`220`，重复编号（如两个 `113`、三个 `121`、两个 `205`）按主题拆成独立关卡。所有关卡平级；前段依次教顺序、变量、条件与循环，后段教函数、数据与综合谜题。每关的 `starter.xgo` 刻意留一个小错误（少一次循环、错一个数值、少调一次函数等），`solution.xgo` 给出完整解；星星放在答案路径上，障碍放在路线旁制造压力但不封路。

过关条件：全部星星点亮、无 `stop`、`steps <= limits.steps`、`lines <= limits.lines`。一星点亮，二星步数达标，三星行数也达标；失败提示只写原因。

## GUI 与文件

新增星星视图，通过顶部 tab 切换，复用 `cmd/gui/internal/comp/workspace.go` 的 Workspace（换初始代码、关卡列表、运行回调、canvas、状态区）。

```text
cmd/gui/internal/{ndor,turtle,star}/app.go    各视图状态、画布、编译与回放
cmd/gui/internal/playback/playback.go         turtle 与 star 共用的动画计时/音效
cmd/gui/internal/star/{load,hint,result}.go   关卡数据、提示、结果弹窗
cmd/gui/resources/star/**                     JSON 与 .xgo
internal/turtle/program.go                    加 Level / CompileLevel，home 回 start
cmd/gui/app.go, main.go                       GUI 资源 embed.FS、路由与 tab 切换
cmd/gui/internal/locales/*.json               通用文案；关卡文案不进这里
README.md, cmd/gui/resources/wiki/            星星说明；turtle 的 Api.md 不放星星 API
```

## 测试

- 保留：`Compile("step 3")` 不变；`CompileLevel` 只在显式传关卡时模拟。
- 单元：起点与角度、home、障碍前 stop、路径中段 collect、过关判定、JSON 解码 + `Text` 回退 + `.xgo` 按文件名读取（缺失报错）。
- 手动：Gopher 从 start 出发、切换语言生效、障碍外观与背景色、撞障碍提示、过关状态更新。

## 风险

- 模拟与回放必须共用同一几何、采样常量和 `start`，否则判定与画面不符。
- `Text` 至少要有 `en`；`.xgo` 文件名必须和 JSON 一致，读不到直接报错，不静默用空代码。
- XGo 一次性执行，不支持逐帧回调。
