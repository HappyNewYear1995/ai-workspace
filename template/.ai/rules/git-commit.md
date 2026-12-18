# Git 提交与分支规范

## 分支模型

- `main`：可随时发布，受保护，禁止直接 push；
- `feature/<issue>-简述`：功能分支，从 main 切出，PR 合回；
- `fix/<issue>-简述`：缺陷修复分支；
- `release/x.y.z`：发布准备分支，只接受修复提交。

## 提交信息格式

Conventional Commits：

```
<type>(<scope>): <subject>

[可选 body：解释为什么改，而不是改了什么]
```

- type：`feat` 新功能 / `fix` 修复 / `refactor` 重构 / `docs` 文档 / `test` 测试 / `chore` 构建杂项 / `perf` 性能；
- subject：祈使句、不超过 72 字符、结尾不加句号；
- 一次提交只做一件事，禁止"顺手"混入无关改动。

## AI 助手提交约定

- **只在用户明确要求时才创建提交**；
- 提交前先 `git status` + `git diff` 审查将要提交的内容，发现疑似密钥立即停止并告知用户；
- 精确 `git add <file>`，禁止 `git add -A` / `git add .`；
- 永远创建**新提交**而不是 `--amend`（hook 失败后尤其注意，amend 会破坏上一次提交）；
- 禁止 `--no-verify` 跳过 hook；hook 失败时排查根因并修复；
- 禁止未经确认的破坏性操作：`push --force`、`reset --hard`、`checkout --`、`branch -D`、`clean -f`；
- push、建 PR 等对外可见操作，首次执行前须用户确认。

## PR 规范

- 标题同提交信息格式；
- 描述包含：改动摘要（1-3 条）、测试计划（checklist）；
- 单个 PR 控制在可评审规模（约 400 行以内），过大时拆分；
- 合并策略：squash merge，保持 main 历史线性。
