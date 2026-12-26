# Ndor

[English](README.md) | 中文

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/ndor)

用代码画画，面向孩子和程序员。

![ndor](images/ndor.png?v=2)
![turtle](images/turtle.png?v=2)
![flow](images/flow.png?v=2)

## 模块

- **ndor** — 画布绘图（`circle`、`rectangle`、`bezier`、`fill`、`stroke`、颜色、文本、变换）。
- **turtle** — 海龟画图（`step`、`left`/`right`、`pen`、`color`、`width`），按笔画动画展示。
- **flow** — 流程图（`node`、`connect`、形状、样式、连线动画、时序图）。

每个模块都有教程模式，包含关卡、提示和参考解答。

## XGo 用法

Ndor 是一个 [XGo](https://github.com/goplus/xgo) classfile 框架：在 `.gox` 文件中绘图（`*_ndor.gox` 画布、`*_flow.gox` 流程图），即可得到 SVG。示例见 [examples](examples/)。

## 下载

安装包可从 [Gitee Releases](https://gitee.com/rdor/ndor/releases) 下载。

更多平台/架构的安装包见 [GitHub Releases](https://github.com/zrcoder/ndor/releases)。

## 参与贡献

开发流程与代码规范见 [CONTRIBUTING.md](CONTRIBUTING.md)。
