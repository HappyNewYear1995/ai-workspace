# AI-WORKSPACE

团队级 AI 编码工作区模板。类似 `.github/` 之于 GitHub，本项目定义了一套放在 **`.ai/`** 目录下的工具无关规范，供团队所有项目复用：规范定义、Agent 角色、Skill 工作流、共享记忆。

通过**适配层**自动生成各家 AI 工具约定格式的文件，一份内容、多工具生效。

全部工具链为一个 **Go 单二进制 `aiw`**（模板与钩子经 `go:embed` 打进二进制），使用者**零运行时依赖**——不需要 Node/Python，拿到二进制即用；只有克隆仓库用到本机 git。

## 目录结构

```
AI-WORKSPACE/
├── README.md
├── go.mod                     # Go 模块（构建 aiw 用）
├── main.go                    # CLI 入口：init / install / sync / hub / branch / version
├── initws.go                  # 工作区初始化（配置驱动 + 交互式 + hub/registry 解析）
├── branch.go                  # hub 拉取与产品基线分支状态/下发（registry 驱动）
├── install.go                 # 安装器（含钩子安装）
├── sync.go                    # 适配器：从 .ai/ 生成各工具约定文件
├── interactive.go             # 交互式问答采集
├── embed.go / util.go         # 内嵌资源与工具函数
├── build.sh                   # 多平台构建脚本 → dist/
├── package.sh                 # 打包发布制品 → release/（Windows 主机执行）
├── mirror.sh                  # 同步全部分支与标签到内网镜像仓库（读取 mirror.conf）
├── mirror.conf.example        # 内网镜像仓库配置模板（复制为 mirror.conf；不入库）
├── dist/                      # 构建产物（分发给团队）
│   ├── aiw.exe                # Windows
│   ├── aiw-linux              # Linux
│   ├── aiw-darwin-arm64       # macOS Apple Silicon
│   └── aiw-darwin             # macOS Intel
├── docs/                      # 使用文档
│   ├── getting-started.md     # 团队接入指南（10 分钟上手）
│   ├── hub-guide.md           # 产品组知识库 / 注册表 / 多分支协作指南
│   └── authoring.md           # 编写指南（维护者如何改内核）
├── hooks/                     # 团队共享 Git 钩子（--hooks 安装，已内嵌进二进制）
│   ├── pre-commit             # 暂存区密钥扫描
│   ├── commit-msg             # Conventional Commits 校验
│   └── README.md
├── mcp/                       # MCP 服务器配置模板
│   └── mcp.example.json
├── workspace.example.json     # 工程工作区配置示例（aiw init 输入）
├── workspace.hub.example.json # hub 工作区配置示例（产品组知识库模式）
├── registry.example.json      # 产品组注册表模板（产品/交付组/项目/版本基线条目）
└── template/
    └── .ai/                   # ★ 工具无关内核（已内嵌进二进制）
        ├── AGENTS.md          # 主入口指令，所有 AI 工具首先阅读
        ├── config.json        # 适配开关与项目元信息
        ├── rules/             # 编码 / Git / 评审 / 架构 / 安全红线 五份规范
        ├── agents/            # 代码审查员 / 测试工程师 / 重构工程师
        ├── skills/            # 构建验证 / 发布检查 / Bug 排查 / aiw 运维（aiw-ops）
        ├── commands/          # /review /release /triage /remember /aiw /update
        └── memory/            # MEMORY.md 索引 + decisions/(ADR) + lessons/(踩坑)
```

## 获取 aiw

团队成员（使用者）：
- **发布包（推荐）**：`release/aiw-<版本>-<平台>.zip`，内含对应平台二进制 + 使用文档 + 示例配置，解压即用；
- 或裸二进制：`dist/` 下对应平台文件。

维护者（需要 Go 1.26+）：
- `bash build.sh` 构建四平台二进制到 `dist/`；
- `bash package.sh` 构建并打包发布制品到 `release/`（Windows 主机执行，打包用 PowerShell Compress-Archive）。

制品不含 Go 源码——`template/.ai` 规范内核与 `hooks/` 钩子已经 `go:embed` 打进二进制，解压出的单个文件即可完成全部安装/同步/初始化功能。

## 快速开始

完整接入流程与常见问题见 [docs/getting-started.md](docs/getting-started.md)；内核维护规范见 [docs/authoring.md](docs/authoring.md)。

### 0. 初始化工程工作区（新工程推荐）

一条命令完成：建工作目录 → 克隆各代码仓库（前端/后端/移动端，或单工程）→ 安装 `.ai/` 规范 → 生成所选 AI 工具的适配层 → 安装 Git 钩子。

```bash
# 交互式：逐项输入工程编码、名称、仓库、AI 工具与首选模型
aiw init

# 配置文件驱动（非交互，CI 可用）：复制示例改好后执行
aiw init workspace.json [--root <目录>] [--hooks]
```

- **AI 工具选择**（`aiTools`）：`qoder`（通用 AGENTS.md）、`claude`、`cursor`、`copilot`，只生成所选工具的适配文件；关闭的 adapter 在重新同步时自动清理其生成物；
- **首选模型**（`preferredModel`）：写入配置并展示在生成的 AGENTS.md 项目信息中；
- **布局**：单仓库工程 `.ai/` 直接装入仓库（随仓库提交）；多仓库工程 `.ai/` 放工作区根，各子仓库装一个指向 `../.ai/` 的指针 `AGENTS.md`；
- **幂等**：仓库已存在跳过克隆、`.ai/` 已存在转升级（保留 memory 与 config），失败后重跑同一命令即可续做。

配置示例见 [workspace.example.json](workspace.example.json)。

### 0.1 产品组协作：知识库仓库（hub）+ 注册表 + 多分支

一个产品组分多个交付组、各负责若干项目（从产品分支拉 `proj/<code>` 分支开发交付）时，用**产品组知识库仓库**统一共享知识、用**注册表**维护产品-项目-版本关联：

```
<root>/<hub-name>/            # 工作区根 = 产品组知识库仓库克隆
├── .ai/                      # 产品层 .ai/（平台内核基线 + 产品补充规范/记忆），随 hub 提交
├── registry.json             # 产品/交付组/项目/版本基线关联表（git 管理，PR 评审）
├── docs/                     # 产品组共享文档
├── .ai-local/                # 项目层本地补充（不入库）
├── .gitignore                # 子仓库目录被 hub 忽略，各自独立提交
└── <项目子仓库>/ ...          # aiw init 按 registry 克隆并写入指针 AGENTS.md
```

```bash
aiw init workspace.json --hooks      # 配置含 hub：克隆知识库、按 registry 的 project 解析仓库/分支/基线
aiw hub pull                         # 拉取产品组知识库更新（产品规范、记忆、注册表）
aiw branch status [--fetch]          # 对比 registry 基线，列出各项目仓库落后产品分支的提交
aiw branch sync [--apply]            # 输出/执行产品分支 → 项目分支的下发合并（merge）
aiw project list|add|remove          # init 后增删工程（add 按 registry 克隆并写入快照/指针/钩子；remove 清理快照，--delete-dirs 删目录）
```

- **三层知识**：平台内核 → 产品层 `.ai/`（hub）→ 项目层 `.ai-local/`，优先级「安全红线 > 用户指令 > 产品规范 > 项目补充」写入 `.ai/AGENTS.md`；
- **经验沉淀**：`/remember` 支持 `product`（写 hub `.ai/memory/`，提 PR 共享）与 `project`（写 `.ai-local/memory/`）；
- **双向同步**：通用修复先 cherry-pick 回流产品分支，再 `aiw branch sync` 下发各项目分支；项目定制隔离在 `proj/<code>`；合并后更新 `registry.json` 的 `base.commit`；
- 完整流程、字段说明与治理建议见 [docs/hub-guide.md](docs/hub-guide.md)，配置示例见 [workspace.hub.example.json](workspace.hub.example.json) 与 [registry.example.json](registry.example.json)。

### 1. 安装到已有项目（单仓库场景）

```bash
aiw install /path/to/your-project --hooks            # 全新安装 + Git 钩子
aiw install /path/to/your-project --update --hooks   # 升级（保留 memory 与 config）
```

### 2. 修改规范后重新同步

在目标项目中：

```bash
aiw sync
```

## 内网使用与双仓库同步

本仓库**不依赖任何外网资源**：aiw 是零运行时依赖的单二进制，Go 模块无第三方依赖（离线可 `bash build.sh` 重构建），`dist/` 与 `release/` 制品已随仓库提交；aiw 运行期只访问你在 `workspace.json` 与 `registry.json` 中填写的 git 地址，内网把产品组知识库与代码仓库地址填成内网 Git 服务即可。

源码可同时对应外网与内网两个仓库（外网 GitHub `origin` + 内网 Git 服务 `intranet`）。内网仓库地址放在本地配置文件 `mirror.conf`（**不入库**，避免内网地址进入仓库；模板见 `mirror.conf.example`）：

```bash
# 首次：复制模板并填写内网仓库地址
cp mirror.conf.example mirror.conf
# 编辑 mirror.conf:  INTRANET_REMOTE=http://<内网Git地址>/<组>/<仓库>

# 同步到 mirror.conf 配置的内网仓库（自动添加/更新名为 intranet 的 remote，推全部分支与标签）
bash mirror.sh

# 也可临时覆盖配置（优先级：命令行参数 > 环境变量 INTRANET_REMOTE > mirror.conf）
bash mirror.sh <内网仓库地址>

# 之后日常双推二选一：
git push intranet --all && git push intranet --tags   # 单独推内网
# 或让一次 git push origin 同时推两处（origin 配多个 pushurl）：
# git remote set-url --add --push origin <GitHub 地址>
# git remote set-url --add --push origin <内网仓库地址>
```

内网成员：`git clone <内网仓库地址>` 后直接使用 `release/` 下对应平台 zip（或 `dist/` 二进制），无需访问外网；内网仓库更新即从 `origin` 拉取后重跑 `bash mirror.sh`（或直接 `git push intranet`）。若内网仓库有单体大小限制，可只同步源码并内网自建 `bash build.sh`。测试时可把 `mirror.conf` 改为本机能访问的 Gitea 仓库地址，验证整条镜像链路。

## 适配层

`aiw sync` 根据 `.ai/config.json` 中的开关，从 `.ai/` 内核生成：

| 目标工具 | 生成的文件 | 说明 |
|---|---|---|
| 通用（Qoder / Codex / Amp 等） | 根目录 `AGENTS.md` | 新兴通用标准，多数工具直接读取 |
| Claude Code | `CLAUDE.md`、`.claude/agents/`、`.claude/skills/`、`.claude/commands/` | CLAUDE.md 用 `@` import 引用内核 |
| Cursor | `.cursor/rules/*.mdc`、`.cursor/commands/` | rules 转 mdc 格式，alwaysApply |
| GitHub Copilot | `.github/copilot-instructions.md` | 聚合 AGENTS.md + rules |

另有 Git 钩子（`--hooks` 安装到 `scripts/git-hooks/` 并设置 `core.hooksPath`）与 MCP 配置模板（`mcp/`，手动接入）。

**原则：`.ai/` 是唯一可编辑的事实源，所有生成文件头部带 `GENERATED` 标记，禁止手改；关闭 adapter 后重新 `aiw sync` 会自动清理对应生成物。**

## AI 自动化运维（内置命令）

`.ai/` 内置 `/aiw`、`/update` 斜杠命令与 `aiw-ops` Skill（`.ai/skills/aiw-ops/SKILL.md`），把 aiw 的更新与运维操作交给 AI 自动执行：更新平台内核与适配层、`aiw sync`、`aiw init`、`aiw hub pull`、`aiw branch status|sync`、`aiw project list|add|remove` 等。

用户直接说"更新工作区/更新规范"、"新增 or 工程"、"拉取产品知识库"、"查看/下发产品基线"，或输入 `/update`、`/aiw <操作>` 即可命中：AI 会先识别工作区形态、定位 aiw、执行非交互命令并检查结果，破坏性操作（`--delete-dirs`、`branch sync --apply`）与远端/提交操作前先向用户确认。

## 共享记忆机制

- `memory/MEMORY.md`：索引文件，AI 会话开始时读取；
- `memory/decisions/`：ADR 决策记录，编号递增，只增不改；
- `memory/lessons/`：踩坑经验，一条一文件，含"现象/根因/规避方法"三段；
- 记忆写入约定见 `.ai/AGENTS.md` 中的"记忆管理"章节；
- 跨项目共享：把 `memory/` 单独作为 git submodule，或由团队中心仓库定期回收合并。

## 团队工作流建议

1. **中心化维护**：本仓库由团队专人维护，规范变更走 PR 评审；改内核后跑 `bash build.sh` 更新 `dist/`；
2. **项目接入**：新工程 `aiw init` 一步到位，存量项目 `aiw install`；成员从 `dist/` 取对应平台二进制，无需安装任何运行时；
3. **升级**：本仓库更新后，项目中重跑 `aiw install <dir> --update`（只覆盖 rules/agents/skills/commands，保留 memory 与本地 config）；
4. **经验回流**：项目里的 `memory/lessons/` 定期提 PR 回本仓库 `template/.ai/memory/lessons/`，让全团队受益。
