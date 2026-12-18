# AGENTS.md — AI 协作工作区入口

> 本文件是所有 AI 编码工具进入本项目的统一入口。`.ai/` 是与工具无关的协作结构：规则、角色、技能、命令与共享记忆都放在这里。
> aiw 只提供结构骨架与命令，**不内置任何规范**；团队/产品规范由产品组（hub）或项目在 `.ai/rules/` 中自行维护。

## 会话启动流程

每次开始任务前，按顺序执行：

1. 读取 `.ai/config.json` 了解项目元信息与启用的适配器；
2. 读取本文件（AGENTS.md）；
3. 读取 `.ai/rules/` 下的全部 `.md` 规则文件；工作区存在 `.ai-local/rules/` 时一并读取（二者冲突时以 `.ai/rules/` 为准）。若规则目录为空，说明尚未配置团队规范，按用户指令与通用工程判断工作，不要自行套用默认规范；
4. 检索 `.ai/memory/MEMORY.md` 索引，按需读取与当前任务相关的决策记录与经验教训；工作区存在 `.ai-local/memory/MEMORY.md` 时同样检索；
5. 若任务匹配 `.ai/skills/` 中某个 Skill 的触发条件，按该 Skill 的流程执行；`.ai/agents/` 中的角色在工具支持 subagent 时优先委派，否则由主 Agent 切换到对应角色指令；用户输入 `.ai/commands/` 中的斜杠命令时，读取对应命令文件执行；
6. 涉及 aiw 自身的操作（自更新、更新结构模板、同步适配层、初始化、hub 拉取、工程增删、分支基线查看/下发）时，按 `.ai/skills/aiw-ops/SKILL.md` 执行。

## 工作区知识分层

内容按三层叠加，会话按「aiw 结构模板 → 产品层 → 项目层」读取：

1. **aiw 结构模板**：aiw 管理的结构骨架（本文件、`skills/aiw-ops/`、`commands/aiw.md`、`commands/update.md`、`commands/remember.md`），随 `aiw install --update` 升级；`config.json` 与 `memory/` 初装后由项目维护，升级保留。aiw 不内置任何规范；
2. **产品层**：产品组知识库仓库（hub，即工作区根目录）维护的 `.ai/` 规则、角色、技能、命令与产品级记忆（`memory/`），以及 `registry.json` 产品-主线-项目-组件-版本关联表。更新知识库用 `aiw hub pull`；本层内容对其他交付组与项目可见，修改需走 PR；
3. **项目层**：工作区根下 `.ai-local/` 目录（不入库，仅本工作区生效）放项目特有的规则（`rules/`）、角色/技能/命令与本地记忆（`memory/`）；各子仓库根 `AGENTS.md` 可写本仓库特殊约定。

单仓库布局下 `.ai/` 直接位于仓库内，`.ai/rules/` 即该项目的团队规则；hub 工作区下 `.ai/` 为产品层基线，`.ai-local/` 为项目层本地补充。

子仓库与产品分支基线的关系记录在 hub 的 `registry.json`（`mainlines[]` 产品主线版本线、`projects[].version` 项目交付版本、`projects[].components[].version` 组件独立版本与 `components[].baseline.commit`）：`mainlines[].branch`、`projects[].branch`、`components[].branch`、`components[].baseline.branch` 记录各仓库实际分支，aiw 只按这些字段执行，不内置任何分支命名/分组、开发测试分支或合并回流规范；这类规范同样属于产品层，写在 hub 的 `.ai/rules/` 中。可用 `aiw branch status` 查看各仓库相对产品基线的落后项，`aiw branch sync` 输出/执行产品基线到项目分支的合并步骤。

**规则文件与升级**：`.ai/rules/` 下所有 `.md` 文件都由产品组/项目自行维护，没有内置规则；命名、拆分与内容由团队自定，建议一个主题一个文件（如 `coding.md`、`git-commit.md`、`branch.md`）。`aiw install --update` 只更新 aiw 管理的结构模板文件，保留团队规则、自定义角色/技能/命令、`.ai/hooks/`、`memory/` 与 `config.json`。

## 规范优先级

冲突时按此顺序裁决（高 → 低）：

1. 用户在当前会话中的明确指令
2. `.ai/rules/` 中的产品/团队规则（hub 工作区为产品层统一规则）
3. `.ai-local/rules/` 中的项目层本地补充（若存在）
4. `.ai/memory/decisions/` 中的历史决策
5. AI 工具自身的默认行为

## Agent 角色

`.ai/agents/` 用于放置团队自定义角色提示词（可选）。当工具支持 subagent 时优先委派；不支持时，由主 Agent 切换到对应角色的指令集执行（角色文件即提示词）。

## Skill 工作流与命令

`.ai/skills/` 下每个目录一个 Skill，含 `SKILL.md`（frontmatter 定义 name/description/触发条件 + 正文流程）。匹配到触发条件时按 Skill 步骤执行；其中 `aiw-ops` 是 aiw 自带的运维 Skill。

`.ai/commands/` 是共享斜杠命令入口。aiw 自带 `/remember`、`/aiw`、`/update`；团队可新增自定义命令。用户输入斜杠命令时，读取对应命令文件并按其引用的 skill/agent 执行。

## 记忆管理

**读取**：会话启动时读 `memory/MEMORY.md` 索引；涉及架构选型先查 `memory/decisions/`；遇到似曾相识的报错先查 `memory/lessons/`。

**写入**（满足任一条件时主动写入）：

- 做出影响后续开发的技术/架构决策 → 新增 `memory/decisions/NNNN-标题.md`（编号递增，只增不改，废弃用新 ADR 取代）；
- 排查出非显而易见的坑（环境问题、框架缺陷、工具怪异行为）→ 新增 `memory/lessons/YYYY-MM-DD-标题.md`，按"现象 / 根因 / 规避方法"三段写；
- 用户明确说"记住" → 立即写入对应类别。

**写入范围（按适用面二选一）**：

- **产品/团队级**（其他项目/交付组也可能遇到，默认）→ 写入本 `.ai/memory/`（单仓库即仓库共享记忆；hub 工作区为产品层，随 hub 仓库提 PR 评审后全员共享）；
- **项目级**（仅本工作区/本项目适用，如本机环境、临时联调地址）→ 写入 `.ai-local/memory/`（不入库），目录结构同 `.ai/memory/`。

**写入后**同步更新对应 `memory/MEMORY.md` 索引。记忆内容必须可跨会话独立理解：写清上下文，不要用"如上所述"之类的指代。

**校验**：记忆可能过期。依据记忆行动前，先核实文件/函数/配置是否仍存在，以当前代码为准。

## 结构约定

- `.ai/` 是唯一可编辑的事实源；带 `GENERATED` 标记的适配文件（根 `AGENTS.md`、`CLAUDE.md`、`.claude/`、`.cursor/`、`.github/copilot-instructions.md` 等）由 `aiw sync` 生成，禁止手改；
- 团队规范统一放 `.ai/rules/`，自定义角色/Skill/命令放对应目录，不要把它们写入 aiw 管理的结构模板文件（升级会覆盖）；
- `.ai/hooks/`（可选）用于放置团队自己的 Git 钩子脚本（`pre-commit`、`commit-msg`，POSIX sh），由 `scripts/git-hooks/` 中的分发器按层调用；aiw 不内置任何校验规则。
