# 编写指南（Authoring Guide）

面向本仓库的维护者：如何维护 aiw 的 `.ai/` 结构骨架、适配器、CLI 与文档。

**边界**：aiw 只提供结构与命令，**不内置任何团队规范**。编码、提交、评审、发布、安全、分支管理等规范由各产品组 hub 或项目在 `.ai/rules/` 中维护，不要写进 `template/.ai/`（仅文档中的示例可放 `docs/`）。

## 总原则

1. **只放结构，不放规范**：`template/.ai/` 只保留入口、目录骨架、记忆模板与 aiw 自身运维 Skill/命令；不新增任何编码/提交/评审/发布/安全/分支规范或默认工作流；
2. `.ai/` 结构**工具无关**：正文不引用任何特定工具的功能（如 Claude 特有语法）；工具差异全部由适配层（`sync.go`）处理；
3. 一个文件一个主题，控制在 200 行内；超长说明该拆分了；
4. 修改结构骨架或 CLI 后必须重新构建（结构经 `go:embed` 打进二进制）并本地跑一次安装 + 同步验证（见文末"提交前检查"）。

## 各类内容的写法

### `template/.ai/AGENTS.md`（结构入口）

- 只写结构约定：会话启动流程、工作区知识分层、规范优先级、Agent/Skill/命令的发现方式、记忆管理、`GENERATED` 适配文件约定；
- 不写具体工程规范（如提交格式、分支模型、密钥规则、破坏性操作清单）——这些统一由使用方 `.ai/rules/` 定义；
- 明确「aiw 不内置任何规范」与「aiw 管理的结构模板升级会覆盖、团队文件升级保留」。

### `template/.ai/rules/`（使用方规范目录）

- 模板中只保留空目录（`.gitkeep`），不内置任何规则文件；
- 使用方规则放 `.ai/rules/<主题>.md`，建议首行 `# 标题`（同步器会提取为 Cursor mdc 的 description）；
- `sync.go` 对 `.ai/rules/` 下所有 `.md` 一视同仁（按文件名排序），没有内置/自定义分组或优先级标注；规范优先级由 `.ai/AGENTS.md` 的结构约定表达；
- 新增/修改/删除规则后重新 `aiw sync`：根 `AGENTS.md` 索引、Copilot 聚合文件、Cursor `.cursor/rules/*.mdc` 自动更新并清理已删除规则的生成物。

### `template/.ai/agents/`（团队角色）

- 模板中只保留空目录（`.gitkeep`）；角色提示词由团队按需新增；
- 团队角色 frontmatter 建议含 `name`、`description`、`tools`（与 Claude Code subagent 格式兼容，同步器原样分发）；
- description 写清"做什么 + 什么时候用"，这是主 Agent 决定是否委派的依据。

### `template/.ai/skills/`（工作流）

- aiw 只内置 `aiw-ops`（aiw 运维操作流程）；其他 Skill 由团队按需新增；
- 目录名即 skill 名（kebab-case）；`SKILL.md` frontmatter 含 `name`、`description`；
- description 必须写**触发条件**（用户会说什么话/出现什么场景时命中）；
- 正文是"步骤清单"：每步做什么、用什么命令、失败怎么办。

### `template/.ai/commands/`（斜杠命令）

- aiw 只内置 `remember.md`（记忆沉淀）、`aiw.md`（aiw 运维）、`update.md`（更新 aiw 与结构模板）；其他命令由团队按需新增；
- frontmatter 只需 `description`；正文引用对应的 skill/agent 文件路径，**不复制其内容**（避免两处维护）；
- 命令是入口，不是实现。

### `template/.ai/memory/` 模板

- `decisions/0000-template.md` 是 ADR 骨架，改动它等于改动全团队决策记录格式，须谨慎并公告；
- `lessons/README.md` 定义收录标准与三段式模板；
- 本仓库 `template/.ai/memory/` 下**不放具体记忆内容**——那是各项目运行时产生的，模板只带索引骨架与说明。

### `hooks/`（Git 钩子分发器）

- aiw 只提供分发器，不内置任何校验规则（密钥扫描、提交格式等由团队写在 `.ai/hooks/` 脚本中）；
- 分发器 POSIX sh 兼容（Windows 走 Git Bash）；不使用 bash 数组、`[[ ]]` 等特性；
- 分发器按层查找团队脚本：仓库内 `.ai/hooks/`、`.ai-local/hooks/`，以及上级目录 `.ai/hooks/`、`.ai-local/hooks/`（工作区布局的 hub 产品层）；脚本返回非 0 即拦截提交。

### aiw 管理的结构模板与团队文件

- aiw 升级只覆盖 aiw 管理的结构模板文件（`template/.ai/` 中除 `config.json`、`memory/` 外的内嵌文件，包括 `AGENTS.md`、`.gitkeep`、`skills/aiw-ops/`、`commands/remember.md|aiw.md|update.md`），并在项目 `.ai/.aiw-kernel.json` 记录清单；`memory/` 与 `config.json` 初装后由项目维护，升级保留；
- `.ai/rules/`、团队新增的 agents/skills/commands、`.ai/hooks/` 都不在清单中，升级不覆盖；
- 从旧版本（清单中包含内置规范/角色/技能/命令）升级时，这些旧文件已不属于新 aiw 管理范围，直接转为项目自有并保留（打印迁移提示），不再删除；使用方可自行调整、迁移到 hub 或删除；
- 全新安装不再包含任何规则/角色/工作流预设，`.ai/rules/` 与 `.ai/agents/` 只有 `.gitkeep`。

## 同步器（sync.go）改动

- 规则处理保持单一来源：`.ai/rules/` 下所有 `.md` 按文件名排序输出，不做内置/自定义区分；
- 新增 adapter 时：在 `config.json` 的 `adapters` 加开关（默认值需考虑存量项目）、更新根 README 的适配表、生成文件必须带 `generatedMark` 头；
- 永远保留"无 GENERATED 标记不覆盖"的保护逻辑；
- adapter 关闭时必须实现对应生成物的清理（`removeGeneratedFile` / `removeGeneratedDir` / `removeGeneratedFilesInDir`）。

## 提交前检查

```bash
# 在本仓库根目录
gofmt -l *.go && go vet ./... && bash build.sh   # 构建全平台二进制

# 全新安装：确认只装结构骨架（rules/agents 为空，仅 aiw-ops 与 remember/aiw/update）
rm -rf /tmp/aiw-check && mkdir -p /tmp/aiw-check
./dist/aiw.exe install /tmp/aiw-check
find /tmp/aiw-check/.ai -type f | sort
# 期望仅：AGENTS.md、config.json、.aiw-kernel.json、rules/.gitkeep、agents/.gitkeep、
#        skills/aiw-ops/SKILL.md、commands/{remember,aiw,update}.md、memory/ 模板
cat /tmp/aiw-check/AGENTS.md                        # 规范索引应提示暂无规则
./dist/aiw.exe install /tmp/aiw-check --update      # 升级模式
./dist/aiw.exe sync /tmp/aiw-check                  # 二次同步验证幂等
rm -rf /tmp/aiw-check
```

确认：构建无报错、安装/升级/二次同步输出一致（幂等）。改动 `install.go`/`sync.go` 时另测：

1. 在 `.ai/rules/` 放一个 `sample.md`，执行 `aiw sync` 后确认根 `AGENTS.md` 索引、Copilot 聚合文件、Cursor `.cursor/rules/sample.mdc` 都包含该规则；删除后重跑 sync 确认 `.mdc` 被清理；
2. 修改 `.ai/rules/sample.md` 并在 `.ai/hooks/` 放一个脚本，执行 `aiw install --update --hooks` 后确认结构模板被更新、规则与钩子脚本保留；
3. 模拟旧版清单迁移：在 `.ai/.aiw-kernel.json` 的 `files` 中加入 `rules/old.md` 与一个已存在的旧规则文件，执行 `--update` 后确认旧文件保留为项目自有、新清单不再登记它并输出迁移提示；
4. 钩子分发：在 git 仓库根 `.ai/hooks/commit-msg` 放拒绝脚本，确认 `git commit` 被拦截；删除或改为通过后放行。

改动 `initws.go`/`interactive.go` 时另测：配置文件驱动与管道交互（`printf '...\n' | aiw init`）两条路径。改动 `update.go` 时另测：`./dist/aiw.exe update --check`，并用临时目录里的旧版本副本验证 `aiw update` 下载校验与自替换（不要覆盖仓库 `dist/` 产物）。

## 发版与打包

按以下步骤发版：修改 `main.go` 的 `const version`（唯一事实源）→ `bash package.sh` 重打包并完成校验 → 提交 `dist/` 与 `release/` → 打附注 tag `vX.Y.Z` → `gh release create vX.Y.Z release/aiw-X.Y.Z-*.zip --title "vX.Y.Z" --notes-file <发布说明.md>` 上传四平台发布包；每个 Release 必须附带非空发布说明（变更摘要、下载资产、升级方式与迁移提示）。
