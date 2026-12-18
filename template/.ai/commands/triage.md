---
description: 按团队流程排查一个 bug
---

按 `.ai/skills/bug-triage/SKILL.md` 执行排查：

1. 用户参数即 bug 描述；描述不足时先用结构化选项确认症状与复现路径；
2. 先收集运行时证据、检索 `.ai/memory/lessons/`，再定位根因——禁止无证据改代码；
3. 修复必须带复现测试，完成后运行 `.ai/skills/build-verify/SKILL.md` 三重验证；
4. 非显而易见的坑沉淀到 `.ai/memory/lessons/` 并更新索引。
