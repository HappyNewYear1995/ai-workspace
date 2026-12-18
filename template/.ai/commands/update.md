---
description: 读取 GitHub Release 更新 aiw 并升级工作区结构模板（保留团队规则、memory 与 config）
---

按 `.ai/skills/aiw-ops/SKILL.md` 的「更新 aiw 与工作区结构模板」流程自动执行：

1. 识别工作区形态（hub 工作区 / 工程工作区 / 单仓库）并定位 aiw（`aiw version`）；
2. 先自更新 aiw 二进制：`aiw update`（可先 `aiw update --check` 预览）；成功或已是最新后，用更新后的二进制继续；若因网络/平台/权限失败，保留旧版并报告原因；
3. 单仓库或工作区根执行 `aiw install <目录> --update --hooks`（当前目录可用 `aiw --update --hooks`）；hub 根升级产品层结构后再执行 `aiw sync`；
4. 检查输出无失败项、团队规则（`.ai/rules/*.md`）、自定义角色/技能/命令、`.ai/hooks/`、`memory/` 与 `config.json` 未被覆盖，汇报 aiw 版本、变更文件与后续动作（提交/PR、提醒成员 `aiw hub pull`）；
5. 用户附带目录参数时以参数为准；若用户明确只要更新结构模板，可跳过第 2 步直接用当前 aiw 执行。
