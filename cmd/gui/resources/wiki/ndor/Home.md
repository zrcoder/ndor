2021辛丑牛年，我迎来了第一个孩子，开始编写该项目。将来可以用这个程序引导孩子编程的兴趣。

这是一个实用又有趣的小应用，你可以用编码的形式来画图。

## 使用说明

我们在一个二维坐标系里画图。

`ndor` 使用 [XGo](https://xgo.dev) 编程语言。在右侧编辑区写代码，点击右下角的运行按钮（或按 `Ctrl+R`）执行；左下角的帮助按钮（或按 `Ctrl+H`）打开帮助与示例。

`circle`、`rectangle` 等命令只是把图形加入当前路径，要用 `fill`、`stroke` 或 `clip` 才会画出效果；`fill`/`stroke` 默认会清空路径，加参数 `Preserve` 则保留。

## Hello World

```c
// Set current color to light green
color "lightgreen"

// Add a circle with center and radius to the current path
circle 0, 0, 300

// Fill the current path with the current color
fill
```

> `"//"`开头的行或被`"/*"`与`"*/"`包围的块是注释，会被忽略，并不参与画图。
>
> `x` 坐标从左到右，`y` 坐标从下到上，角度单位是度，逆时针为正。
