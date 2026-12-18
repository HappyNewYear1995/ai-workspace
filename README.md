# AI-WORKSPACE

团队级 AI 编码工作区结构与工具。类似 `.github/` 之于 GitHub，本项目提供一套放在 **`.ai/`** 目录下的工具无关结构与工具链，供团队所有项目复用，并通过**适配层**自动生成各家 AI 工具约定格式的文件——一份结构，多工具生效。

> **边界：aiw 只提供结构与命令，不内置任何规范。** 编码、提交、评审、发布、安全、分支管理等全部规范由产品组（hub）或项目在 `.ai/rules/` 中自行维护；aiw 负责 `.ai/` 骨架、registry 字段结构、适配层生成、克隆/同步/基线合并、自更新等结构能力。

全部工具链为一个 **Go 单二进制 `aiw`**（结构骨架与钩子分发器经 `go:embed` 打进二进制），使用者**零运行时依赖**——不需要 Node/Python，拿到二进制即用；只有克隆仓库用到本机 git。

## 目录结构

```
AI-WORKSPACE/
├── README.md
├── LICENSE                    # MIT 开源授权
├── go.mod                     # Go 模块（构建 aiw 用）
├── main.go                    # CLI 入口：init / install / sync / update / hub / branch / project / version
├── initws.go                  # 工作区初始化（配置驱动 + 交互式 + hub/registry 解析）
├── branch.go                  # hub 拉取与产品基线分支状态/下发（registry 驱动）
├── install.go                 # 安装器（含钩子分发器安装）
├── sync.go                    # 适配器：从 .ai/ 生成各工具约定文件
├── update.go                  # 读取 GitHub Release 自更新 aiw 二进制
├── interactive.go             # 交互式问答采集
├── embed.go / util.go         # 内嵌资源与工具函数
├── build.sh                   # 多平台构建脚本 → dist/
├── package.sh                 # 打包发布制品 → release/（Windows 主机执行）
├── dist/                      # 构建产物（分发给团队）
│   ├── aiw.exe                # Windows
│   ├── aiw-linux              # Linux
│   ├── aiw-darwin-arm64       # macOS Apple Silicon
│   └── aiw-darwin             # macOS Intel
├── docs/                      # 使用文档
│   ├── getting-started.md     # 团队接入指南（10 分钟上手）
│   ├── hub-guide.md           # 产品组知识库 / 注册表 / 多分支协作指南
│   └── authoring.md           # 编写指南（维护者如何改结构骨架与 CLI）
├── hooks/                     # Git 钩子分发器（--hooks 安装，已内嵌进二进制）
│   ├── pre-commit             # 调用 .ai/hooks/pre-commit 团队脚本
│   ├── commit-msg             # 调用 .ai/hooks/commit-msg 团队脚本
│   └── README.md
├── mcp/                       # MCP 服务器配置模板
│   └── mcp.example.json
├── workspace.example.json     # 工程工作区配置示例（aiw init 输入）
├── workspace.hub.example.json # hub 工作区配置示例（产品组知识库模式）
├── registry.example.json      # 产品组注册表模板（产品/主线/交付组/项目/组件/版本基线条目）
└── template/
    └── .ai/                   # ★ 工具无关结构骨架（已内嵌进二进制）
        ├── AGENTS.md          # 结构入口：启动流程/知识分层/记忆管理/aiw 运维，不含团队规范
        ├── config.json        # 适配开关与项目元信息
        ├── rules/             # 空目录：产品组/项目规范统一放这里（aiw 不内置）
        ├── agents/            # 空目录：团队自定义角色
        ├── skills/            # aiw-ops（aiw 运维）+ 团队自定义 Skill
        ├── commands/          # /remember /aiw /update + 团队自定义命令
        └── memory/            # MEMORY.md 索引 + decisions/(ADR) + lessons/(踩坑) 模板
```

## 获取 aiw

团队成员（使用者）：
- **发布包（推荐）**：`release/aiw-<版本>-<平台>.zip`，内含对应平台二进制 + 使用文档 + 示例配置，解压即用；
- 或裸二进制：`dist/` 下对应平台文件。

> 发布包解压目录只是 aiw 工具目录，不是工作区：其中 `registry.example.json` 是模板；`registry.json` 属于产品组知识库仓库（hub），需放在 hub 仓库根目录（见下文「产品组协作」与 [docs/hub-guide.md](docs/hub-guide.md)）。

维护者（需要 Go 1.26+）：
- `bash build.sh` 构建四平台二进制到 `dist/`；
- `bash package.sh` 构建并打包发布制品到 `release/`（Windows 主机执行，打包用 PowerShell Compress-Archive）；
- 发布流程：改 `main.go` 的 `const version`（唯一事实源）→ `bash package.sh` 自动打包并校验 → 提交 `dist/` 与 `release/` → 打 `vX.Y.Z` tag → `gh release create vX.Y.Z release/aiw-X.Y.Z-*.zip --title "vX.Y.Z" --notes-file <发布说明.md>` 发布 GitHub Release（Release 说明每次必填，写清变更摘要、下载资产与升级方式）。

制品不含 Go 源码——`template/.ai` 结构骨架与 `hooks/` 分发器已经 `go:embed` 打进二进制，解压出的单个文件即可完成全部安装/同步/初始化/自更新功能。

## 快速开始

完整接入流程与常见问题见 [docs/getting-started.md](docs/getting-started.md)；结构骨架与维护规范见 [docs/authoring.md](docs/authoring.md)。

### 0. 初始化工程工作区（新工程推荐）

一条命令完成：建工作目录 → 克隆各代码仓库（前端/后端/移动端，或单工程）→ 安装 `.ai/` 结构骨架 → 生成所选 AI 工具的适配层 → 安装 Git 钩子分发器。安装后按团队规范在 `.ai/rules/` 中编写规则（使用 hub 时规范由 hub 统一下发）。

```bash
# 交互式：逐项输入工程编码、名称、仓库、AI 工具与首选模型
aiw init

# 配置文件驱动（非交互，CI 可用）：复制示例改好后执行
aiw init workspace.json [--root <目录>] [--hooks]
```

- **AI 工具选择**（`aiTools`）：`qoder`（通用 AGENTS.md）、`claude`、`cursor`、`copilot`，只生成所选工具的适配文件；关闭的 adapter 在重新同步时自动清理其生成物；
- **首选模型**（`preferredModel`）：写入配置并展示在生成的 AGENTS.md 项目信息中；
- **布局**：单仓库工程 `.ai/` 直接装入仓库（随仓库提交）；多仓库工程 `.ai/` 放工作区根，各子仓库装一个指向 `../.ai/` 的指针 `AGENTS.md`；
- **幂等**：仓库已存在跳过克隆、`.ai/` 已存在转升级（保留团队文件、memory 与 config），失败后重跑同一命令即可续做。

配置示例见 [workspace.example.json](workspace.example.json)。

### 0.1 产品组协作：知识库仓库（hub）+ 注册表 + 多分支

一个产品组分多个交付组、各负责若干项目（项目从产品主线拉项目分支开发交付；分支命名、分组与合并流程等规范由 hub 团队规则约定，不内置于 aiw）时，用**产品组知识库仓库**统一共享规范与知识、用**注册表**维护产品-主线-项目-组件-版本关联：

```
<root>/<hub-name>/            # 工作区根 = 产品组知识库仓库克隆
├── .ai/                      # 产品层 .ai/：aiw 结构骨架 + 产品规则/角色/技能/命令/记忆，随 hub 提交
├── registry.json             # 产品/主线/交付组/项目/组件/版本关联表（git 管理，PR 评审）
├── docs/                     # 产品组共享文档
├── .ai-local/                # 项目层本地补充（不入库）
├── .gitignore                # 子仓库目录被 hub 忽略，各自独立提交
└── <项目子仓库>/ ...          # aiw init 按 registry 克隆并写入指针 AGENTS.md
```

```bash
aiw init workspace.json --hooks      # 配置含 hub：克隆知识库、按 registry 的组件解析仓库/分支/版本/基线
aiw hub pull                         # 拉取产品组知识库更新（产品规范、记忆、注册表）
aiw branch status [--fetch]          # 对比 registry 基线，列出各项目仓库落后产品分支的提交
aiw branch sync [--apply]            # 输出/执行产品分支 → 项目分支的下发合并（merge）
aiw project list|add|remove          # init 后增删工程（add 按 registry 克隆并写入快照/指针/钩子；remove 清理快照，--delete-dirs 删目录）
```

- **三层结构与优先级**：aiw 结构模板 → 产品层 `.ai/`（hub）→ 项目层 `.ai-local/`；冲突优先级「用户当前指令 > `.ai/rules/` 产品/团队规则 > `.ai-local/rules/` 项目补充 > 历史决策 > AI 默认行为」写入 `.ai/AGENTS.md`；
- **全部规范归使用方**：aiw 不内置任何规范（包括分支规范）。产品组规范统一写在 hub 的 `.ai/rules/<主题>.md`（如 `branch.md`），升级保留、随 hub PR 评审；
- **经验沉淀**：`/remember` 支持 `product`（写 hub `.ai/memory/`，提 PR 共享）与 `project`（写 `.ai-local/memory/`）；
- **双向同步与分支规范**：`aiw` 只按 `registry.json` 显式分支字段（`mainlines[].branch`、`projects[].branch`、`components[].branch`、`components[].baseline.branch`）执行产品基线 → 项目分支的下发合并（`aiw branch sync`），不内置任何分支命名/分组、开发测试分支或回流流程规范；分支字段缺失时提示补齐 registry，不推断命名。合并后按组件更新 `registry.json` 中对应 `projects[].components[].baseline.commit`（主线版本有变化时同步更新 `baseline.version`）；
- **钩子**：`--hooks` 只安装分发器（`scripts/git-hooks/`），执行团队写在 `.ai/hooks/` 中的 `pre-commit` / `commit-msg` 脚本，不内置校验规则；
- 完整流程、字段说明与治理建议见 [docs/hub-guide.md](docs/hub-guide.md)，配置示例见 [workspace.hub.example.json](workspace.hub.example.json) 与 [registry.example.json](registry.example.json)。

### 1. 安装到已有项目（单仓库场景）

```bash
aiw install /path/to/your-project --hooks            # 全新安装结构骨架 + 钩子分发器
aiw install /path/to/your-project --update --hooks   # 升级（只覆盖 aiw 管理的结构模板，保留团队规则/角色/技能/命令、memory 与 config）
```

安装后在 `.ai/rules/` 编写团队规范（aiw 不提供内置规范），再执行 `aiw sync`。

### 2. 修改规范或结构后重新同步

在目标项目中：

```bash
aiw sync
```

### 3. 更新 aiw 与工作区结构模板

已安装的 aiw 直接读取 GitHub Release 最新发布自更新，无需手工下载发布包：

```bash
aiw update --check                 # 查看当前版本与最新发布（不下载）
aiw update                         # 下载当前平台发布包 → 校验 → 替换 aiw 二进制
aiw install . --update --hooks     # 用新版结构模板更新工作区（保留团队文件、memory 与 config）
```

网络需能访问 GitHub Release（代理通过 `HTTPS_PROXY`）；`--force` 可强制重装最新发布版。用 `/update` 或让 AI"更新 aiw/更新工作区"时会自动按此流程执行。

## 适配层

`aiw sync` 根据 `.ai/config.json` 中的开关，从 `.ai/` 生成：

| 目标工具 | 生成的文件 | 说明 |
|---|---|---|
| 通用（Qoder / Codex / Amp 等） | 根目录 `AGENTS.md` | 新兴通用标准，多数工具直接读取；含 `.ai/AGENTS.md` 与 `.ai/rules/*.md` 索引 |
| Claude Code | `CLAUDE.md`、`.claude/agents/`、`.claude/skills/`、`.claude/commands/` | CLAUDE.md 用 `@` import 引用 `.ai/AGENTS.md` |
| Cursor | `.cursor/rules/*.mdc`、`.cursor/commands/` | `.ai/rules/*.md` 转 mdc 格式，alwaysApply |
| GitHub Copilot | `.github/copilot-instructions.md` | 聚合 AGENTS.md + `.ai/rules/*.md` |

另有 Git 钩子分发器（`--hooks` 安装到 `scripts/git-hooks/` 并设置 `core.hooksPath`，调用 `.ai/hooks/` 中的团队脚本）与 MCP 配置模板（`mcp/`，手动接入）。

**原则：`.ai/` 是唯一可编辑的事实源，所有生成文件头部带 `GENERATED` 标记，禁止手改；关闭 adapter 后重新 `aiw sync` 会自动清理对应生成物。**

### 团队规范（全部由产品组/项目维护）

- **aiw 不内置任何规范**：`.ai/rules/` 初始为空，编码、提交、评审、发布、安全、分支管理等规则全部由使用方编写，建议一个主题一个文件（如 `coding.md`、`git-commit.md`、`branch.md`），随仓库提交共享；
- **aiw 管理的结构模板**：`.ai/AGENTS.md`、`.ai/skills/aiw-ops/`、`.ai/commands/aiw.md`、`update.md`、`remember.md` 在 `aiw install --update` 时会被新版覆盖，不要在这些文件中写团队规范；
- **升级保留**：`.ai/rules/`、`.ai/agents/`、团队自定义 Skill/命令、`.ai/hooks/`、`memory/`、`config.json` 全部保留；从含内置规范的旧版本升级时，原内置文件转为项目自有并保留，可按需迁移到 hub 或删除；
- **适配输出**：`aiw sync` 会把 `.ai/rules/` 下全部 `.md` 按文件名顺序索引进根 `AGENTS.md`，并同步为 Cursor `.cursor/rules/*.mdc` 与 Copilot 聚合内容；删除规则后重新 sync 会自动清理对应生成物；
- **本机补充**：不入库的本地补充仍放 `.ai-local/`（hub 工作区），其 `rules/` 与 `memory/` 由 `.ai/AGENTS.md` 指示 AI 一并读取。

## AI 自动化运维（内置命令）

`.ai/` 内置 `/remember`、`/aiw`、`/update` 斜杠命令与 `aiw-ops` Skill（`.ai/skills/aiw-ops/SKILL.md`），把 aiw 的更新与运维操作交给 AI 自动执行：读取 GitHub Release 自更新 aiw 二进制、更新工作区结构模板与适配层、`aiw sync`、`aiw init`、`aiw hub pull`、`aiw branch status|sync`、`aiw project list|add|remove` 等。

用户直接说"更新 aiw"、"更新工作区/结构模板"、"新增 or 工程"、"拉取产品知识库"、"查看/下发产品基线"，或输入 `/update`、`/aiw <操作>`、`/remember` 即可命中：AI 会先识别工作区形态、定位 aiw、执行非交互命令并检查结果，破坏性操作（`--delete-dirs`、`branch sync --apply`）与远端/提交操作前先向用户确认。规范、角色、技能、命令由团队在 `.ai/` 中自行扩展。

## 共享记忆机制

- `memory/MEMORY.md`：索引文件，AI 会话开始时读取；
- `memory/decisions/`：ADR 决策记录，编号递增，只增不改；
- `memory/lessons/`：踩坑经验，一条一文件，含"现象/根因/规避方法"三段；
- 记忆写入约定见 `.ai/AGENTS.md` 中的"记忆管理"章节；
- 跨项目共享：把 `memory/` 单独作为 git submodule，或由团队中心仓库定期回收合并。

## 团队工作流建议

1. **中心化维护**：本仓库由团队专人维护，结构骨架/CLI 变更走 PR 评审；改结构或代码后跑 `bash build.sh` 更新 `dist/`；团队规范维护在产品组 hub 仓库的 `.ai/rules/`，同样走 PR；
2. **项目接入**：新工程 `aiw init` 一步到位（结构骨架 + 适配层），存量项目 `aiw install`；成员从 `dist/` 取对应平台二进制，无需安装任何运行时；规范由 hub 统一下发或在项目 `.ai/rules/` 编写；
3. **升级**：执行 `aiw update` 自更新 aiw 二进制（读取 GitHub Release 最新发布），再 `aiw install <dir> --update --hooks`（只覆盖 aiw 管理的结构模板，保留团队规则/角色/技能/命令、`.ai/hooks/`、memory 与本地 config）；工作区内也可直接让 AI 执行 `/update`；
4. **经验回流**：项目里的 `memory/lessons/` 定期提 PR 回 hub `.ai/memory/lessons/`，让全产品组受益。

## 开源授权

本项目基于 [MIT License](LICENSE) 开源。
