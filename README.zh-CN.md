# Ndor

[English](README.md) | 中文

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/ndor)

用代码画画，面向孩子和程序员。

![ndor](images/ndor.png?v=4)
![turtle](images/turtle.png?v=4)
![flow](images/flow.png?v=4)

## 模块

- **ndor** — 画布绘图（`circle`、`rectangle`、`bezier`、`fill`、`stroke`、颜色、文本、变换）。
- **turtle** — 海龟画图（`step`、`left`/`right`、`pen`、`color`、`width`），按笔画动画展示。
- **flow** — 流程图（`node`、`connect`、形状、样式、连线动画、时序图）。

每个模块都有教程模式，包含关卡、提示和参考解答。

## 下载

从发布页下载应用：[Gitee](https://gitee.com/rdor/ndor/releases) | [GitHub](https://github.com/zrcoder/ndor/releases)

## 作为库

- Go：`flow.Compile(code).SVG()`，见 [examples/go](examples/go)。
- XGo classfile：在 `*_ndor.gox`、`*_turtle.gox`、`*_flow.gox` 中绘图，见 [examples/classfile](examples/classfile/)。

## 参与贡献

开发流程与代码规范见 [CONTRIBUTING.md](CONTRIBUTING.md)。
