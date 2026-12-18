---
description: 用 AI 自动执行 aiw 运维操作（更新/同步/初始化/工程增删/hub/分支基线）
---

按 `.ai/skills/aiw-ops/SKILL.md` 执行用户指定的 aiw 操作：

1. 用户参数即操作意图（如 `update`（读取 GitHub Release 自更新 aiw 并升级内核，可附 `--check`）、`sync`、`project add <code>`、`project list`、`project remove <code>`、`hub pull`、`branch status`、`branch sync`、`init`、`install`、`version`）；未带参数时先列出可执行操作并用结构化选项确认；
2. 先识别工作区形态并定位 aiw，再按 Skill 的操作对照表执行非交互命令、检查退出码与输出；
3. 破坏性操作（`--delete-dirs`、`branch sync --apply`）与远端/提交操作先按规则向用户确认；
4. 完成后汇报执行的命令、结果与下一步。
