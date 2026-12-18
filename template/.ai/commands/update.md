---
description: 更新 aiw 平台内核与适配层（保留 memory 与 config）
---

按 `.ai/skills/aiw-ops/SKILL.md` 的「更新平台内核与规范」流程自动执行：

1. 识别工作区形态（hub 工作区 / 工程工作区 / 单仓库）并定位 aiw（`aiw version`）；
2. 单仓库或工作区根执行 `aiw install <目录> --update --hooks`（当前目录可用 `aiw --update --hooks`）；hub 根升级产品层内核后再执行 `aiw sync`；
3. 检查输出无失败项、`memory/` 与 `config.json` 未被覆盖，汇报变更文件与后续动作（提交/PR、提醒成员 `aiw hub pull`）；
4. 用户附带目录参数时以参数为准；若用户要求连 aiw 二进制一起升级，提示用新版发布包替换二进制后再执行本流程。
