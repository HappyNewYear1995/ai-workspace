# AGENTS.md — 团队 AI 协作主指令

> 本文件是所有 AI 编码工具进入本项目的第一入口。`.ai/` 目录是团队共享的规范、角色、技能与记忆库，全部内容工具无关。

## 会话启动流程

每次开始任务前，按顺序执行：

1. 读取 `.ai/config.json` 了解项目元信息；
2. 读取本文件（AGENTS.md）；
3. 根据任务类型读取对应规范：
   - 写代码 → `.ai/rules/coding.md` + `.ai/rules/architecture.md`
   - 提交/分支操作 → `.ai/rules/git-commit.md`
   - 评审代码 → `.ai/rules/code-review.md`
   - 发版/打包 → `.ai/rules/release.md`
   - 涉及依赖、鉴权、外部输入 → `.ai/rules/security.md`（红线，任何时候都生效）
4. 检索 `.ai/memory/MEMORY.md` 索引，读取与当前任务相关的决策记录和经验教训；
   若工作区存在 `.ai-local/`（项目层本地补充，不入库），同样读取其 `memory/MEMORY.md` 与自有规范；
5. 若任务匹配 `.ai/skills/` 中某个 Skill 的触发条件，按该 Skill 的流程执行。

## 三层知识结构（产品组/多团队协作）

工作区知识由三层叠加，会话按「平台内核 → 产品层 → 项目层」顺序读取：

1. **平台内核**：aiw 内置的规范/角色/技能/命令（本 `.ai/` 目录的基线内容，随 `aiw install --update` 升级）；
2. **产品层**：产品组知识库仓库（hub，即工作区根目录）维护的 `.ai/` 补充规范与产品级记忆（`memory/`）、以及 `registry.json` 产品-项目-版本关联表。更新知识库用 `aiw hub pull`；本层内容对其他交付组与项目可见，修改需走 PR；
3. **项目层**：工作区根下 `.ai-local/` 目录（不入库，仅本工作区生效）放项目特有补充规范（`rules/`）与本地记忆（`memory/`）；各子仓库根 `AGENTS.md` 可写本仓库特殊约定。

子仓库与产品分支基线的关系记录在 hub 的 `registry.json`（`base.branch/commit`）：开发在项目分支 `proj/<project>` 上进行，修复/需求先回流产品分支，再由产品分支下发到其他项目；可用 `aiw branch status` 查看落后项、`aiw branch sync` 获取合并步骤。

## 规范优先级

冲突时按此顺序裁决（高 → 低）：

1. `rules/security.md` 安全红线
2. 用户在当前会话中的明确指令
3. 产品层 `.ai/rules/` 团队规范（产品组统一下发）
4. 项目层 `.ai-local/` 本地补充（仅在不违背产品层规范时生效）
5. `memory/decisions/` 中的历史决策
6. AI 工具自身的默认行为

## Agent 角色

`.ai/agents/` 定义了可复用的角色（代码审查员、测试工程师、重构工程师）。当工具支持 subagent 时优先委派；不支持时，由主 Agent 切换到对应角色的指令集执行（角色文件即提示词）。

## Skill 工作流与命令

`.ai/skills/` 下每个目录一个 Skill，含 `SKILL.md`（frontmatter 定义 name/description/触发条件 + 正文流程）。匹配到触发条件时**必须**按 Skill 步骤执行，不要凭默认行为自行发挥。

`.ai/commands/` 是共享斜杠命令（`/review`、`/release`、`/triage`、`/remember`、`/aiw`、`/update`），作为 skill/agent 的入口。用户输入斜杠命令时，读取对应命令文件并按其引用的 skill/agent 执行。

涉及 aiw 自身的操作（读取 GitHub Release 自更新 aiw、更新内核、`aiw sync`、`aiw init`、`aiw hub pull`、`aiw branch status|sync`、`aiw project list|add|remove`）时，按 `.ai/skills/aiw-ops/SKILL.md` 由 AI 自动执行，并在破坏性或远端操作前向用户确认。

## 记忆管理

**读取**：会话启动时读 `memory/MEMORY.md` 索引；涉及架构选型先查 `memory/decisions/`；遇到似曾相识的报错先查 `memory/lessons/`。

**写入**（满足任一条件时主动写入）：

- 做出影响后续开发的技术/架构决策 → 新增 `memory/decisions/NNNN-标题.md`（编号递增，只增不改，废弃用新 ADR 取代）；
- 排查出非显而易见的坑（环境问题、框架缺陷、工具怪异行为）→ 新增 `memory/lessons/YYYY-MM-DD-标题.md`，按"现象 / 根因 / 规避方法"三段写；
- 用户明确说"记住" → 立即写入对应类别。

**写入范围（按适用面二选一）**：

- **产品级**（其他项目/交付组也可能遇到，默认）→ 写入本 `.ai/memory/`，随 hub 仓库提 PR 评审后全员共享；
- **项目级**（仅本工作区/本项目适用，如本机环境、临时联调地址）→ 写入 `.ai-local/memory/`（不入库），目录结构同 `.ai/memory/`。

**写入后**同步更新对应 `memory/MEMORY.md` 索引。记忆内容必须可跨会话独立理解：写清上下文，不要用"如上所述"之类的指代。

**校验**：记忆可能过期。依据记忆行动前，先核实文件/函数/配置是否仍存在，以当前代码为准。

## 硬性约束

- 不提交任何密钥、令牌、内网地址到仓库；
- 不跳过 Git hooks（禁止 `--no-verify`），除非用户明确要求；
- 破坏性操作（force push、reset --hard、删分支、删表）必须先向用户确认；
- 生成的适配层文件（带 `GENERATED` 头部标记）禁止手改，改 `.ai/` 内核后运行 `aiw sync` 重新生成。
