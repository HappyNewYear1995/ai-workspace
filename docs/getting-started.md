# 团队接入指南（Getting Started）

面向第一次接触本工作区的团队成员，10 分钟完成接入。**aiw 只提供 `.ai/` 结构与命令，不内置任何团队规范**；规范由产品组（hub）或项目在 `.ai/rules/` 中自行维护。

## 〇、获取 aiw 二进制

从本仓库 `dist/` 或发布包 zip 取对应平台文件（Windows `aiw.exe`、Linux `aiw-linux`、macOS `aiw-darwin` / `aiw-darwin-arm64`），放入 PATH 或项目工具目录。**无任何运行时依赖**，只需本机装有 git（克隆仓库用）。安装后可用 `aiw update` 直接读取 GitHub Release 自更新到最新版。

## 一、初始化工程工作区（新工程推荐路径）

新工程建议用工作区初始化器一步到位，而不是逐仓库安装：

```bash
# 交互式（逐项输入工程编码/名称/仓库/AI 工具/首选模型）
aiw init

# 或配置文件驱动（复制 workspace.example.json 修改后执行，CI 可用）
aiw init workspace.json --hooks
```

生成结果：

```
<root>/<工程编码>/
├── .ai/                  # .ai/ 结构骨架（多仓库时在工作区根；单仓库时在仓库内；规则由团队维护）
├── AGENTS.md / CLAUDE.md / .claude/ / .cursor/ / .github/   # 按 aiTools 选择生成
├── workspace.json        # 工程注册表快照（多仓库布局）
├── <后端仓库>/           # 克隆完成，含指针 AGENTS.md + 钩子分发器
├── <前端仓库>/
└── <移动端仓库>/
```

要点：

- **安装后做什么**：`.ai/rules/` 初始为空，按团队规范在其中编写 `.md` 规则（使用 hub 时规范由 hub 统一下发）；如需角色/Skill/命令，分别在 `.ai/agents/`、`.ai/skills/`、`.ai/commands/` 新增，再运行 `aiw sync`；
- **AI 工具选择**：`aiTools` 只生成所选工具的适配文件（qoder/claude/cursor/copilot）；后续改选择，编辑 `.ai/config.json` 后重跑 `aiw sync`，关闭的适配文件会被自动清理；
- **首选模型**：`preferredModel` 记录团队选型，展示在生成的 AGENTS.md 项目信息里；
- **子仓库指针**：多仓库布局下各子仓库的 `AGENTS.md` 指向 `../.ai/`，单独克隆某仓库时按其中说明回退到本地安装；
- **幂等续跑**：克隆失败（网络/凭据）修复后重跑同一命令，已完成的步骤自动跳过；
- **配置暂存**：交互式 `aiw init` 采集完成后把配置暂存为当前目录 `workspace.init.json`；失败时只需编辑该文件中的错误项，然后 `aiw init workspace.init.json` 重跑（再次交互式 `aiw init` 也会提示直接复用暂存配置，可先改文件再回车）——不必每次重填全部问答。

> **多交付组 / 多分支协作**（一个产品组下多个交付组、项目从产品分支拉分支开发）：使用产品组知识库仓库（hub）+ `registry.json` 关联表 + `aiw hub pull` / `aiw branch status|sync`。配置见 `workspace.hub.example.json`，完整流程见 [hub-guide.md](hub-guide.md)。

## 二、给已有项目接入（项目负责人做一次）

```bash
# 1. 安装 .ai/ 结构骨架与 Git 钩子分发器
aiw install /path/to/your-project --hooks --project-name your-project

# 2. 编辑项目内 .ai/config.json：填写 project.description，按需调整 aiTools/adapters

# 3. 在 .ai/rules/ 编写项目规范（aiw 不内置规范；如果团队规则由 hub 下发，可跳过或仅写本项目补充）

# 4. 重新同步后提交
cd /path/to/your-project
aiw sync
git add .ai AGENTS.md CLAUDE.md .claude .cursor .github scripts
git commit -m "chore: 接入团队 AI 工作区"
```

接入后各工具即自动生效：Qoder/Codex 读根 `AGENTS.md`，Claude Code 读 `CLAUDE.md` + `.claude/`，Cursor 读 `.cursor/rules/`，Copilot 读 `.github/copilot-instructions.md`。

## 三、日常使用（所有成员）

- **无感生效**：规范与记忆随仓库克隆自动到位，无需本地配置；
- **斜杠命令**：aiw 内置 `/remember`、`/aiw`、`/update`；团队可在 `.ai/commands/` 新增自定义命令；
- **团队规范**：全部规则写在 `.ai/rules/*.md`（hub 工作区由 hub 统一维护，`.ai-local/rules/` 存本机补充）；`aiw sync` 会自动将规则索引进根 `AGENTS.md` 并同步到各工具适配文件；
- **团队角色/技能**：按需在 `.ai/agents/`、`.ai/skills/` 添加，匹配触发条件时 AI 会自动使用；
- **团队 Git 钩子**：`--hooks` 安装的是分发器（`scripts/git-hooks/`），会调用 `.ai/hooks/pre-commit`、`.ai/hooks/commit-msg`（POSIX sh）中的团队脚本，aiw 不内置校验规则；
- **AI 自动运维**：更新 aiw 二进制（读取 GitHub Release）、更新结构模板、同步适配层、拉取产品知识库、工程增删、分支基线查看/下发等 aiw 操作已内置为 `aiw-ops` Skill 与 `/aiw`、`/update` 命令，直接说"更新 aiw/更新工作区/新增工程/拉取产品知识库/下发产品基线"或输入 `/update`、`/aiw <操作>`，AI 会自动执行并汇报；
- **沉淀经验**：解决完棘手问题后跑一次 `/remember`，让全团队不再踩同一个坑。

## 四、更新已初始化的工程/工作区

按要更新的内容选择对应命令（均为幂等，可重复执行）：

| 要更新什么 | 命令（在对应目录执行） | 说明 |
|---|---|---|
| aiw 二进制自身（读取 GitHub Release 最新发布） | `aiw update`（先 `aiw update --check` 可预览） | 读取 GitHub Release latest → 下载当前平台发布包 → 校验 SHA256 与版本输出 → 替换自身；`--force` 同版本/本地更高时强制安装最新发布版；需能访问 GitHub（代理走 `HTTPS_PROXY`）且二进制目录可写 |
| 工作区结构模板（aiw 管理的 `AGENTS.md`、`skills/aiw-ops/`、aiw 命令等升级到新 aiw 版本） | `aiw install <工作区根或仓库路径> --update --hooks` | 新结构模板随新版 aiw 携带，需要时先 `aiw update`；只覆盖 aiw 管理的结构模板文件，**保留**团队规则/角色/技能/命令、`.ai/hooks/`、`memory/` 与 `config.json`，随后自动 `aiw sync`；旧版内置规范/角色/技能/命令首次升级时转为项目自有并保留 |
| 初始化配置（新增工程/仓库、调整 AI 工具、改首选模型） | 改 `workspace.json` 后重跑 `aiw init workspace.json --hooks` | 已克隆仓库跳过；已有 `.ai/` 转升级（团队文件与 memory 保留）；`aiTools` 变更自动清理关闭适配器的生成物；hub 模式仅克隆新项目仓库并合并 `workspace.json` 快照 |
| hub 工作区增删工程 | `aiw project add <code>` / `aiw project remove <code> [--delete-dirs]` / `aiw project list` | init 之后随时新增（按 registry 克隆）或移除工程；`add` 重复执行即对账（补克隆、清理 registry 已移除的仓库条目）；`remove` 默认保留克隆目录 |
| 产品组知识库（hub 模式：产品规范、产品记忆、registry、docs） | 工作区根执行 `aiw hub pull`，再 `aiw sync` | 拉取后 `aiw branch status/sync` 自动采用 registry 最新基线（无需重跑 init）；结构模板升级需先 `aiw update`，再对 hub 根执行 `aiw install . --update --hooks` 并提 PR |
| 单个已有仓库的 `.ai/` | `aiw install <仓库路径> --update --hooks` | in-repo 单仓库布局的升级方式 |
| 项目代码/分支基线 | 子仓库内 `git pull`；基线合入用 `aiw branch sync --apply` | `aiw branch status` 查看落后项 |

注意：重跑 `aiw init` 会按配置重写 `.ai/config.json` 的项目信息/`aiTools`/`adapters`，手工改过这些字段的请同步改到 `workspace.json` 配置里；只升级结构模板则用 `aiw install --update`。

```bash
# 典型：先自更新 aiw 到 GitHub Release 最新版，再更新已有项目结构模板
aiw update
aiw install /path/to/your-project --update --hooks

# 在目标目录内可省略 install 与目录（等价于 aiw install . --update --hooks）
aiw --update --hooks
```

升级后把 `.ai/` 与适配层变更提交到对应仓库（生成的适配层文件带 `GENERATED` 标记，禁止手改）。

> 以上更新与运维操作已内置到 AI（`.ai/skills/aiw-ops/SKILL.md` 及 `/update`、`/aiw` 命令）：直接对 AI 说"更新 aiw"、"更新工作区"、"拉取产品知识库"、"把 or 工程加进来"、"查看/下发产品基线"即可自动执行；表格用于理解各命令含义或手工执行。

## 五、常见问题

**Q：项目已有自己的 AGENTS.md / CLAUDE.md 怎么办？**
同步器不会覆盖无 `GENERATED` 标记的文件（日志中显示 `skip`）。若保留自有根文件，请在其中引用 `.ai/AGENTS.md` 与 `.ai/rules/` 中的团队规则；团队规范建议写入 `.ai/rules/<主题>.md`，不要写进 aiw 管理的结构模板文件（升级会覆盖）。

**Q：规范从哪里来？怎么新增或修改？**
aiw 不内置任何规范。所有规范都由使用方自行维护在 `.ai/rules/*.md`，建议一个主题一个文件（如 `coding.md`、`git-commit.md`、`branch.md`）；hub 工作区里产品层规则随 hub 提交并经 PR 评审，`.ai-local/rules/` 仅放本机补充。修改后运行 `aiw sync`，根 `AGENTS.md` 索引、Copilot 聚合文件与 Cursor `.cursor/rules/*.mdc` 会同步更新；删除规则后重新 sync 会自动清理对应 `.mdc` 生成物。升级 aiw 不会覆盖 `.ai/rules/`。从含内置规范的旧版本升级时，原内置文件会转为项目自有并保留，可按需迁移到 hub 或删除。

**Q：能只用部分规则或工具吗？**
可以。`.ai/config.json` 里关掉不需要的 adapter（或用 `aiTools` 让 init 自动设置），重跑 `aiw sync` 即自动清理关闭的适配文件；不需要的规则直接从 `.ai/rules/` 删除后重跑 sync；团队角色/Skill/命令按需添加即可。

**Q：为什么发布包解压目录里没有 registry.json？**
发布包解压目录只是 aiw 工具目录，不是工作区；里面带的是 `registry.example.json` 模板。`registry.json` 属于产品组知识库仓库（hub）：已有 hub 仓库请克隆后在其根目录使用 `aiw project add` 或 `aiw init workspace.json`；还没有请按 [hub-guide.md](hub-guide.md) 创建 hub 仓库，把 `registry.example.json` 复制为 `registry.json` 填写并提交。没有 hub 时不要用 `project add/remove`（仅用于 hub 工作区）：普通多仓库工作区用 `aiw init` 配置文件初始化（hub 地址留空），单仓库用 `aiw install <项目目录> --hooks` 接入。若想用 hub 但还没有远端仓库，可在本地新建目录：`aiw install . --hooks --project-name <产品名>` + 把 `registry.example.json` 复制为 `registry.json` 按实际填写，再在上一级执行 `aiw project add <工程编码> <该目录>` 起步，详见 [hub-guide.md](hub-guide.md)。

**Q：钩子拦截误报怎么办？**
aiw 只安装分发器，拦截逻辑来自团队 `.ai/hooks/` 中的脚本。误报时按团队规则处理（例如临时跳过并在 PR 说明）；频繁误报请调整团队钩子脚本或 `.ai/rules/` 中的约定。

**Q：memory 会不会泄露敏感信息？**
aiw 不定义安全规范；记忆内容的脱敏与评审要求按团队 `.ai/rules/` 中的规则执行。

**Q：没有 Go 环境能用吗？**
能。使用者只需要 `dist/` 里的二进制；只有维护本仓库、需要重新构建 aiw 的人才需要 Go 1.26+。
