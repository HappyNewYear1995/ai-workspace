---
description: 对当前分支改动执行团队代码评审
---

按 `.ai/agents/code-reviewer.md` 角色定义执行评审：

1. 取当前分支相对主干的全部改动（`git diff main...HEAD`，主干名按项目实际调整）；
2. 严格按角色文件中的工作流程与输出格式产出评审报告；
3. 评审依据：`.ai/rules/code-review.md` + `.ai/rules/security.md`。

若用户附带了参数（如分支名、文件路径），则评审范围以参数为准。
