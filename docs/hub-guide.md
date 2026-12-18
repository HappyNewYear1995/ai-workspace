# 产品组知识库与多分支协作指南（Hub / Registry / Branch）

面向「一个产品组 + 多个交付组，各交付组负责若干项目，项目从产品分支拉分支开发交付」的组织场景。

> **边界**：aiw 只提供结构与命令（`.ai/` 骨架、registry 字段结构、适配层、克隆/同步/基线合并），**不内置任何规范**（编码、提交、评审、发布、安全、分支命名/分组、开发测试分支、临时分支、合并回流等全部由使用方定义）。产品组规范统一写入 hub 仓库的 `.ai/rules/<主题>.md`（随 hub 提交，升级保留）；`registry.json` 只记录各主线/项目/组件实际使用的分支名。示例见本文件末尾第九节。

## 一、三层仓库模型

| 层 | 仓库 | 内容 | 维护者 |
|---|---|---|---|
| 工具层 | AI-WORKSPACE（本仓库） | aiw 二进制：`.ai/` 结构骨架（入口/目录/适配层/aiw 运维 Skill 与命令/记忆模板）与 Git 钩子分发器，不含团队规范 | 平台维护者 |
| 产品层 | 产品组知识库仓库（hub，每个产品组一个） | `registry.json`（产品-主线-项目-组件-版本关联）、产品级 `.ai/`（规则/角色/技能/命令/钩子 + 产品记忆）、`docs/` 共享文档 | 产品组指定负责人，变更走 PR |
| 项目层 | 项目代码仓库（各交付组负责） | 业务代码；工作区里由 `aiw init` 克隆到 hub 根目录下（指针 `AGENTS.md` 指向 `../.ai/`）；项目级本地补充放 `.ai-local/`（不入库） | 各交付组 |

**hub 工作区 = 产品组知识库仓库的克隆本身**：

```
<root>/<hub-name>/                 # ← 产品组知识库仓库（git 仓库，可 push/pull）
├── .git/                          # hub 自身版本管理
├── .ai/                           # 产品层 .ai/：aiw 结构骨架 + 产品规则/角色/技能/命令/记忆（随 hub 提交）
├── registry.json                  # 产品/主线/项目/组件/版本/分组 关联表（随 hub 提交）
├── docs/                          # 产品文档（随 hub 提交）
├── AGENTS.md / CLAUDE.md / .claude/ / .cursor/ / .github/   # 由 aiw sync 生成（随 hub 提交）
├── .gitignore                     # 自动追加：.ai-local/、workspace.json、各子仓库目录
├── workspace.json                 # 本工作区的工程快照（机器本地，不入库）
├── .ai-local/                     # 项目层本地补充（不入库）：rules/ + memory/
├── henan-renmin-backend/          # 项目子仓库克隆（被 hub .gitignore 忽略）
├── henan-renmin-frontend/
└── ...
```

- 关联库用 **git 原生 JSON/YAML 文件**（`registry.json`）承载，不引入数据库：改注册表 = 改文件 + PR 评审，天然有版本与审计；
- 项目分支用**同仓库分支**（分支名由 hub 分支规范与 `projects[].branch` 显式给出，不强制任何命名），不用 fork——便于仓库内 `git merge` 与基线同步。

## 二、创建产品组知识库仓库（产品组负责人做一次）

```bash
# 1. 新建空仓库（如 peri-aid-hub），克隆到本地
git clone git@example.com:product/peri-aid-hub.git
cd peri-aid-hub

# 2. 装入 .ai/ 结构骨架 + 适配层（成为产品层 .ai/）
aiw install . --hooks --project-name peri-aid
# 按需编辑 .ai/config.json（aiTools/描述），在 .ai/rules/ 编写产品全部规范（aiw 不内置任何规范）
# 角色/Skill/命令放 .ai/agents/、skills/、commands/，团队 Git 钩子脚本放 .ai/hooks/（可选）；产品记忆放 .ai/memory/

# 3. 放入注册表：从本仓库复制 registry.example.json → registry.json，按实际填写
#    字段见下节

# 4. 同步并提交
aiw sync
git add -A && git commit -m "chore: 初始化产品组知识库与注册表" && git push
```

交付组成员也可以把 hub 仓库放在公司 Git 服务上任意地址，`aiw init` 按配置克隆。

> 注意：`aiw` 发布包解压目录只是工具目录，不是 hub 工作区，里面只有 `registry.example.json` 模板而没有 `registry.json`。`registry.json` 必须放在产品组知识库仓库（hub）根目录并随仓库提交；`aiw project add/remove` 也必须在已有的 hub 工作区/仓库克隆中执行。
>
> 还没有远端 hub 仓库时，可以先在本地目录起步（不要求先 `git clone`）：
> ```bash
> mkdir or-ai-hub && cd or-ai-hub
> ../aiw install . --hooks --project-name <产品名>     # 放入产品层 .ai/
> cp ../registry.example.json registry.json            # 按实际填写产品、主线、项目编码与 components[].url/branch/version/baseline
> ../aiw sync
> cd .. && ./aiw project add <工程编码> or-ai-hub        # 自动生成初始 workspace.json 并按 registry 克隆工程仓库
> ```
> 需要多人共享时再把该目录 `git init` 并推送到公司 Git 服务，或按上面完整流程从远端克隆。`registry.example.json` 里的 `git@example.com` 是示例地址，不修改直接执行会克隆失败。

## 三、registry.json 字段说明（schemaVersion 2）

完整示例见本仓库 [registry.example.json](../registry.example.json)。

**三层版本互相独立**：
- **产品主线版本**：`mainlines[].version`（如 `3.1.3`），对应产品基线分支；`line` 是稳定引用键（如 `3.1`），补丁版本升级时无需修改项目引用；
- **项目交付版本**：`projects[].version`（如 `1.4.0`），由项目组件版本组合而成；
- **组件版本**：`components[].version`（如 `henan-renmin-backend` 2.1.0、`henan-renmin-frontend` 1.8.0），每个组件仓库独立维护自己的版本号，与主线版本、项目版本无关。

| 字段 | 说明 |
|---|---|
| `schemaVersion` | 结构版本，当前为 `2` |
| `product` | 产品对象：`code` 产品编码、`name` 名称、`description` 描述、`hubRepo` 知识库仓库地址 |
| `groups[]` | 交付组：`code` / `name` |
| `mainlines[]` | **产品主线版本线**：`line` 版本线引用键（如 `3.1`）、`version` 当前主线版本（如 `3.1.3`）、`branch` 产品基线分支、`stage` active/maintenance/eol |
| `projects[]` | 项目列表，每项： |
| └ `code` / `name` / `description` | 项目编码 / 名称 / 描述 |
| └ `group` | 归属交付组编码 |
| └ `branch` | 项目主分支（由 hub 按自身分支规范显式填写；aiw 不推断或预设命名） |
| └ `version` | 项目交付版本（独立维护） |
| └ `mainline` | 默认跟踪的主线版本线（引用 `mainlines[].line`），可被组件 `baseline.line` 覆盖 |
| └ `components[]` | 项目组件（代码仓库）：`name`（目录名）、`type`（frontend/backend/mobile/fullstack）、`url`、`branch`（组件分支，留空则跟随工程 `branch`）、`version`（组件独立版本）、`baseline`（产品主线基线对象） |
| └ `components[].baseline` | `line` 可选覆盖工程 `mainline`；`branch` 可选覆盖主线默认分支；`version` 上次合入的主线版本（展示/核对用）；`commit` 该组件产品分支上次下发/合并到的提交（仅本仓库内有效） |
| └ `aiTools` / `preferredModel` | 可选，覆盖工作区默认 |

**结构边界**：aiw 只提供结构与命令，不内置任何规范（编码、提交、评审、发布、安全、分支管理等均无内置）；`registry.json` 只保存各主线、项目、组件实际使用的分支名，分支管理规范与其它规范一样写在 hub 的 `.ai/rules/`（如 `branch.md`）。`branch` 字段没有默认值，缺失时 `aiw branch status/sync` 会提示补齐，不会自动猜测命名。

**有效基线分支解析顺序**：`components[].baseline.branch` > `mainline(components[].baseline.line 或 project.mainline).branch`。`commit` 只在各自组件仓库内有意义：同一工程的多个组件（如 `henan-renmin-backend` 与 `henan-renmin-frontend`）分别记录各自产品分支上次合并的提交，互不通用。`aiw branch status/sync` 按每个组件解析出的有效基线分支的 `origin/<分支>` 判断与合并。

**版本事实源**：组件版本以各组件仓库的 git tag 为准，项目交付版本是组件版本的组合（BOM）；`registry.json` 只保存**当前有效版本与基线指针**，历史版本通过各组件仓库 tag 与 hub 仓库的 git 提交/标签追溯，避免把所有历史版本写入同一文件造成冲突和漂移。

**旧版兼容**：1.1 及更早的旧字段（顶层字符串 `product`/`name`/`description`/`productRepo`、`branches[]`、`projects[].base`、`projects[].repos[].base` 等）仍可按 v2 只读解析（`branches` 归一化为 `mainlines`，`base` 归一化为 `baseline`/`mainline`），但不再写回；新 hub 与新改动请直接使用上面的 v2 结构。旧 registry 未显式填写 `branch` 的工程不再自动推断分支名，需补齐 `branch` 后再使用 branch 命令。

## 四、hub 工作区初始化（交付组成员）

```bash
# 配置驱动：复制 workspace.hub.example.json 为 workspace.json 修改后执行
aiw init workspace.json --hooks

# 交互式：aiw init，在「产品组知识库(hub)仓库地址」处填写 hub 地址，
#         「注册表项目编码」处填 registry.json 里的项目编码（如 henan-renmin-v3.2.0）即可
```

发生的事：

1. 克隆 hub 仓库到 `<root>/<hub-name>`（已存在则跳过）；
2. 读取 `registry.json`，按 `projects[].code` 解析该项目的 `components[]` 地址/分支/版本/基线（本地非空字段覆盖 registry）；
3. 每个组件仓库 `git clone -b <component.branch>` 到 hub 根目录（目录已存在且是 git 仓库则跳过，幂等续跑）；
4. 子仓库写入指针 `AGENTS.md`（指向 `../.ai/`）、按需安装 Git 钩子；
5. hub 根目录自动补齐 `.gitignore`（`.ai-local/`、`workspace.json`、各子仓库目录），`workspace.json` 记录解析后的工程快照（`branch status/sync` 依赖它）；
6. hub 自带 `.ai/` 则直接使用（产品层），否则装入 `.ai/` 结构骨架作为产品层；工作区 `.ai/config.json` 的 `repos` 与根 `AGENTS.md` 的「子工程仓库」随快照自动刷新并执行 `aiw sync`（`aiw project add/remove` 后同样自动同步）。

同一 hub 工作区可多次 `aiw init` 追加不同 `project`，`workspace.json` 按 code 合并。

## 五、多分支基线同步工作流

分支分组/命名、开发与测试分支、临时分支清理、项目改动回流主线等规范由 hub `.ai/rules/` 规则约定（见第六节与第九节示例）；**aiw 不内置这些规范**，只按 `registry.json` 中显式填写的分支字段执行「产品基线 → 项目分支」的下发合并。

示例数据流（具体分支名以 hub 的 `registry.json` 为准）：

```
产品主线分支   ──●──●──●──────────●────────●──▶
                    \              \         \
项目分支 A      ●────●──●──●───merge──●──▶
项目分支 B      ●──────●───merge────●──▶
```

1. **数据源**：`mainlines[].branch`、`projects[].branch`、`components[].branch`、`components[].baseline.branch` 显式维护实际分支名；组件有效基线分支按 `components[].baseline.branch` > `mainline(components[].baseline.line 或 project.mainline).branch` 解析；
2. **项目改动进入产品主线**：按 hub `.ai/rules/` 中的分支规则执行（例如经产品评审/重构形成主线版本后再下发），aiw 不内置项目分支 → 产品主线方向的自动合并；
3. **产品基线下发到项目**：
   ```bash
   # 在 hub 工作区根执行
   aiw branch status            # 列出各项目仓库落后产品基线的提交数（加 --fetch 先拉远端）
   aiw branch sync              # 输出每个落后仓库的建议合并命令
   aiw branch sync --apply      # 自动执行 fetch → checkout 项目分支 → merge 产品分支（冲突时停下提示手工解决）
   # 合并完成后按组件把本次合并的产品分支提交写入 registry.json 对应 projects[].components[].baseline.commit（--apply 会按组件提示）并提 PR
   ```
4. **项目定制隔离**：项目独有代码留在项目分支（`projects[].branch` / `components[].branch`）；若需进入产品主线，按 hub 规范评审/重构后由产品基线统一下发，保证兼容性。

`aiw branch status/sync` 的判断依据：`workspace.json` 中各工程每个组件的有效产品分支（解析顺序 `components[].baseline.branch` > `mainline(components[].baseline.line 或 project.mainline).branch`）与各子仓库当前 `HEAD`，落后数即 `git rev-list --count HEAD..origin/<该组件有效产品分支>`。registry 未填写分支时该项提示无法判定，不会自动猜测分支名。

## 六、知识分层与共享

会话读取顺序：**aiw 结构模板 → 产品层 `.ai/` → 项目层 `.ai-local/`**（见 `.ai/AGENTS.md`「工作区知识分层」）。

- **产品层**（随 hub 提交，全员共享）：产品组全部规范写入 hub 的 `.ai/rules/*.md`（如 `coding.md`、`git-commit.md`、`branch.md`，一个主题一个文件；不要改 aiw 管理的结构模板文件，升级会覆盖），角色/Skill/命令/钩子脚本分别放 `.ai/agents/`、`.ai/skills/`、`.ai/commands/`、`.ai/hooks/`；经验沉淀写入 hub `.ai/memory/`；共享文档放 `docs/`。修改走 PR，评审后 `aiw hub pull` 即对全体成员生效；
- **项目层**（`.ai-local/`，不入库）：本项目/本机特有的补充规范 `rules/` 与本地记忆 `memory/`，结构同 `.ai/`；
- **`/remember` 的 scope**：`product`（默认，写 hub `.ai/memory/`，提 PR）或 `project`（写 `.ai-local/memory/`）；
- **冲突优先级**：用户当前指令 > 产品层 `.ai/rules/` 规则 > 项目层 `.ai-local/rules/` 本地补充 > 历史决策 > AI 默认行为。

## 七、日常命令速查

已初始化的 hub 工作区更新入口：

- 知识库变更 → `aiw hub pull` + `aiw sync`（`branch status/sync` 自动读取最新 `registry.json` 基线）；
- 新增/移除工程 → `aiw project add <code>`（init 后随时按 registry 新增工程；亦用于对账：补克隆缺失仓库、清理 registry 已移除仓库的快照条目）/ `aiw project remove <code> [--delete-dirs]`（清理快照与 `.gitignore`，默认保留克隆目录）/ `aiw project list` 查看现状；也可以用原配置重跑 `aiw init workspace.json`（幂等，仅克隆新仓库并合并快照）；
- 结构模板升级 → 先 `aiw update` 自更新二进制，再对 hub 根执行 `aiw install . --update --hooks`（只覆盖 aiw 管理的结构模板文件，保留 hub 的规则/角色/技能/命令/`.ai/hooks/`、memory 与 config；旧版内置文件首次升级转为项目自有保留）后提交 PR，成员 `aiw hub pull` + `aiw sync` 生效。

| 命令 | 作用 |
|---|---|
| `aiw project list [dir]` | 列出工作区快照中的工程、项目/主线/组件版本、各组件基线提交与克隆状态 |
| `aiw project add [<code>|<dir>] [dir] [--hooks]` | 按 registry 新增工程或对账已有工程（克隆缺失仓库、指针 AGENTS.md、钩子、清理已移除仓库条目）；省略编码进入交互式选择（也与新克隆的仅含 registry.json 的 hub 目录直接搭配起步） |
| `aiw project remove [<code>|<dir>] [dir] [--delete-dirs]` | 从工作区移除工程；默认保留克隆目录，`--delete-dirs` 一并删除；省略编码进入交互式选择（编码或序号）并确认是否删除克隆目录 |
| `aiw hub pull [dir]` | 在 hub 工作区根（或指定目录）拉取知识库更新（`git pull --ff-only`），随后 `aiw sync` 刷新适配层 |
| `aiw branch status [dir] [--fetch]` | 对比产品基线，列出各仓库落后提交数 |
| `aiw branch sync [dir] [--apply]` | 输出/执行产品分支向项目分支的下发合并 |
| `aiw sync [dir]` | 改 `.ai/` 或拉取 hub 后重新生成适配层 |
| `aiw update [--check] [--force]` | 读取 GitHub Release 最新发布自更新 aiw 二进制 |
| `aiw install <repo> --update --hooks` | 结构模板升级（hub 仓库也用它升级产品层 `.ai/` 中 aiw 管理的结构文件；只覆盖结构模板，保留规则/角色/技能/命令/`.ai/hooks/`、memory 与 config；旧版内置文件转为项目自有保留） |

> 交互式 `project add` / `project remove` 若发现当前目录不是 hub 工作区（如直接解压的发布包目录、普通工程目录），会自动列出子目录中可用的 hub 工作区，也可直接输入工作区路径（留空中止）；还没有工作区时请先按第四节 `aiw init` 初始化。
>
> 以上 hub/分支/工程运维操作已内置为 `/aiw` 命令与 `aiw-ops` Skill（`.ai/skills/aiw-ops/SKILL.md`）：可直接让 AI 自动执行（如"拉取产品知识库"、"把 or 工程加进来"、"查看/下发产品基线"）；破坏性操作（`--delete-dirs`、`branch sync --apply`）与远端/提交前 AI 会先确认。

## 八、权限与治理建议

- **hub 仓库**：产品组负责人 + 各交付组代表有合并权（Code Owners），产品规范/注册表变更必须 PR 评审；保护产品主干与各主线分支，禁止直接推送；
- **产品主线分支**（分支名由 hub 规范与 `registry.json` 定义）：只接受经评审的通用修复与需求，必须有测试验证；
- **项目分支**（`projects[].branch` / `components[].branch`）：对应交付组维护，可自主提交，但合并产品基线下发后须按组件更新 `registry.json` 中对应 `components[].baseline.commit`（主线版本有变化时一并更新 `baseline.version`）；
- **分支管理规范**：与全部规范一样不内置于 aiw，放在 hub 的 `.ai/rules/`（如 `branch.md`）；`aiw` 只按 registry 字段计算与执行合并。
- **子仓库**：被 hub `.gitignore` 忽略，各自独立提交推送；hub 里只留指针 `AGENTS.md`、注册表与文档；
- **记忆与文档**：按产品组 `.ai/rules/` 中约定的安全与记忆规则把关（如脱敏、敏感信息与客户数据管理），产品级共享前评审。

## 九、示例：hub 自定义分支管理规范

以下仅作示例，说明分支规范应放在 hub 产品层规则、而不是内置进 aiw；产品组按实际情况维护在 hub 仓库的 `.ai/rules/branch.md`（`aiw install --update` 保留该规则文件）。示例中的分支名仅作命名参考，写入 `registry.json` 时按实际填写。

> Git 引用提示：分支名不能以 `/` 开头（原文 `/main/v3.1.0` 对应分支 `main/v3.1.0` 的分组写法）；同时 Git 不允许 `main` 与 `main/...` 并存，因此若默认分支仍为 `main`，主线分组需改用 `mainline/` 等前缀（或调整默认分支名），本示例使用 `mainline/`。

```markdown
# 分支管理规范

## 分组与命名

- 分支按分组管理：主线 `mainline/`、项目 `project/`、临时 `temp/`；分组名直接作为前缀，不再叠加前后缀。
- 主线分支：从默认主干拉出，命名 `mainline/v<主版本>.<次版本>.0`（如 `mainline/v3.1.0`）；功能分支 `dev-v<主版本>.<次版本>.x`（如 `dev-v3.1.x`，节奏约 1 个月一个稳定版）；发布打 tag。
- 项目主分支：基于对应主线版本（如 tag `tag_v3.2.0`）拉出，命名 `project/<项目代号>`；项目代号 = 地区 + 医院名称全拼（全小写）+ 主版本号，例如 `henan-renmin-v3.2.0` → `project/henan-renmin-v3.2.0`，`shannxi-ge3201-v3.3.0` → `project/shannxi-ge3201-v3.3.0`。
- 项目开发分支：`<项目代号>.x`（如 `henan-renmin-v3.2.x`、`shannxi-ge3201-v3.3.x`）。
- 测试分支：主线只从主线分支拉取（如 `mainline/v3.1.0`）；项目只从项目主分支拉取（如 `project/henan-renmin-v3.2.0`）。
- 临时分支：`temp/` 分组，命名不做要求，超过 30 天清理。
- 项目分支编码表：维护在 `registry.json` 的 `projects[]`（`code` / `branch` / `mainline`）与 `components[]` 中。
- 历史项目不做硬性要求，推荐按本规范实施。

## 合并与兼容

- 产品主线 → 项目分支：统一设计、考虑兼容，确保代码合入项目分支（可用 `aiw branch status/sync` 按 registry 执行）。
- 项目分支 → 产品主线：不要直接合并；经产品重构、统一设计并评审后形成主线版本，再下发合并到项目分支，保证兼容性。
```
