---
description: 执行发布前检查清单
---

按 `.ai/rules/release.md` 与 `.ai/skills/release-check/SKILL.md` 逐项执行发布检查与自动打包流程：

1. 版本号、变更日志、Release 说明 → 代码状态 → 自动构建/打包与校验 → 回滚预案，逐项输出 `[x]/[ ]`；
2. Release 说明必须非空，按 `.ai/rules/release.md` 的模板覆盖变更摘要、下载资产、升级方式与破坏性变更/迁移提示，随发布清单展示；
3. 发布执行环节（打 tag / push / 创建 GitHub Release 并上传发布包、`--notes-file` 写入说明）必须先向用户展示版本、变更摘要与 Release 说明并获得明确确认；
4. 任何一项不满足即暂停并报告，不带病发版。

若用户附带了版本号参数，以该版本号核对。
