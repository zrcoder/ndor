星星游戏没有新增用户 API。关卡代码只使用 turtle 已有的命令：`step`、`left`、`right`、`pen`、`color`、`width`、`clear`、`home`。

`step` 只接受数字；传字符串等非数字会在编辑区标出该行错误。`color` 同理，颜色名或数值无效也会报错。

`home` 在关卡中会回到该关的起点和初始方向，而不是画布原点。
