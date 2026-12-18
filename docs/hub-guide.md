# 产品组知识库与多分支协作指南（Hub / Registry / Branch）

面向「一个产品组 + 多个交付组，各交付组负责若干项目，项目从产品分支拉分支开发交付」的组织场景。

## 一、三层仓库模型

| 层 | 仓库 | 内容 | 维护者 |
|---|---|---|---|
| 工具层 | AI-WORKSPACE（本仓库） | aiw 二进制：平台内核模板（规范/角色/技能/命令/钩子） | 平台维护者 |
| 产品层 | 产品组知识库仓库（hub，每个产品组一个） | `registry.json`（产品-项目-版本关联）、产品级 `.ai/`（补充规范 + 产品记忆）、`docs/` 共享文档 | 产品组指定负责人，变更走 PR |
| 项目层 | 项目代码仓库（各交付组负责） | 业务代码；工作区里由 `aiw init` 克隆到 hub 根目录下（指针 `AGENTS.md` 指向 `../.ai/`）；项目级本地补充放 `.ai-local/`（不入库） | 各交付组 |

**hub 工作区 = 产品组知识库仓库的克隆本身**：

```
<root>/<hub-name>/                 # ← 产品组知识库仓库（git 仓库，可 push/pull）
├── .git/                          # hub 自身版本管理
├── .ai/                           # 产品层 .ai/：平台内核 + 产品补充规范/产品记忆（随 hub 提交）
├── registry.json                  # 产品/项目/版本/分组 关联表（随 hub 提交）
├── docs/                          # 产品文档（随 hub 提交）
├── AGENTS.md / CLAUDE.md / .claude/ / .cursor/ / .github/   # 由 aiw sync 生成（随 hub 提交）
├── .gitignore                     # 自动追加：.ai-local/、workspace.json、各子仓库目录
├── workspace.json                 # 本工作区的工程快照（机器本地，不入库）
├── .ai-local/                     # 项目层本地补充（不入库）：rules/ + memory/
├── or-backend/                    # 项目子仓库克隆（被 hub .gitignore 忽略）
├── or-frontend/
└── ...
```

- 关联库用 **git 原生 JSON/YAML 文件**（`registry.json`）承载，不引入数据库：改注册表 = 改文件 + PR 评审，天然有版本与审计；
- 项目分支用**同仓库分支** `proj/<project-code>`，不用 fork——便于 `git merge` / `cherry-pick` 双向同步。

## 二、创建产品组知识库仓库（产品组负责人做一次）

```bash
# 1. 新建空仓库（如 peri-aid-hub），克隆到本地
git clone git@example.com:product/peri-aid-hub.git
cd peri-aid-hub

# 2. 装入平台内核 + 适配层（成为产品层 .ai/）
aiw install . --hooks --project-name peri-aid
# 按需编辑 .ai/config.json（aiTools/描述），扩充 .ai/rules/ 产品补充规范、.ai/memory/ 产品记忆

# 3. 放入注册表：从本仓库复制 registry.example.json → registry.json，按实际填写
#    字段见下节

# 4. 同步并提交
aiw sync
git add -A && git commit -m "chore: 初始化产品组知识库与注册表" && git push
```

交付组成员也可以把 hub 仓库放在公司 Git 服务上任意地址，`aiw init` 按配置克隆。

## 三、registry.json 字段说明

完整示例见本仓库 [registry.example.json](../registry.example.json)。

| 字段 | 说明 |
|---|---|
| `product` / `name` / `description` | 产品编码 / 名称 / 描述 |
| `productRepo` | 产品主仓库地址（参考信息，可填 hub 地址） |
| `branchConvention` | 分支命名约定，如 `proj/<project-code>` |
| `branches[]` | **产品版本列表**：`version` 产品版本号（如 1.2，不等于交付版本）、`branch` 产品分支、`stage` active/maintenance |
| `groups[]` | 交付组：`code` / `name` |
| `projects[]` | 项目列表，每项： |
| └ `code` / `name` / `description` | 项目编码 / 名称 / 描述 |
| └ `group` | 归属交付组编码 |
| └ `base` | 产品基线：`version`（产品版本）、`branch`（产品分支）、`commit`（上次下发/合并到的产品提交） |
| └ `branch` | 项目分支（默认 `proj/<code>`） |
| └ `repos[]` | 项目代码仓库：`name`（目录名）、`type`（frontend/backend/mobile/fullstack）、`url`、`branch`（克隆与开发所用项目分支） |
| └ `aiTools` / `preferredModel` | 可选，覆盖工作区默认 |

**产品版本 vs 交付版本**：`branches[].version` 是产品线版本（决定基线分支）；项目的交付版本由各交付组在自己分支打 tag 管理，填入项目侧发布记录，不写进 registry 的产品版本字段——两者解耦，避免把客户交付节奏耦合进产品基线。

## 四、hub 工作区初始化（交付组成员）

```bash
# 配置驱动：复制 workspace.hub.example.json 为 workspace.json 修改后执行
aiw init workspace.json --hooks

# 交互式：aiw init，在「产品组知识库(hub)仓库地址」处填写 hub 地址，
#         「注册表项目编码」处填 registry.json 里的 project code（如 or）即可
```

发生的事：

1. 克隆 hub 仓库到 `<root>/<hub-name>`（已存在则跳过）；
2. 读取 `registry.json`，按 `projects[].project` 解析该项目的仓库地址/分支/基线（本地非空字段覆盖 registry）；
3. 每个子仓库 `git clone -b <repo.branch>` 到 hub 根目录（目录已存在且是 git 仓库则跳过，幂等续跑）；
4. 子仓库写入指针 `AGENTS.md`（指向 `../.ai/`）、按需安装 Git 钩子；
5. hub 根目录自动补齐 `.gitignore`（`.ai-local/`、`workspace.json`、各子仓库目录），`workspace.json` 记录解析后的工程快照（`branch status/sync` 依赖它）；
6. hub 自带 `.ai/` 则直接使用（产品层），否则装入平台内核作为产品层并 `aiw sync`。

同一 hub 工作区可多次 `aiw init` 追加不同 `project`，`workspace.json` 按 code 合并。

## 五、多分支同步工作流

```
产品分支 release/1.2 ──●──●──●──────────●────────●──▶
                         \              \         \
                          proj/or:  ●────●──●──●───merge──●──▶
                          proj/icu: ●──────●───merge────●──▶
```

1. **分支角色**：`release/<version>` 产品分支只接收经评审的通用修复/需求；`proj/<code>` 项目分支承载交付定制，定制代码尽量隔离在独立模块/开关，减少回流合并冲突；
2. **修复/需求回流产品分支**（任一交付组发现通用 bug 或做通用需求）：
   ```bash
   git checkout proj/or && git log --oneline release/1.2..HEAD   # 找到提交
   git checkout release/1.2 && git cherry-pick <sha>             # 提 PR 合入产品分支
   ```
   产品分支合并后在 hub 更新对应评审结论/文档，推动下发；
3. **产品分支下发到各项目**：
   ```bash
   # 在 hub 工作区根执行
   aiw branch status            # 列出各项目仓库落后产品基线的提交数（加 --fetch 先拉远端）
   aiw branch sync              # 输出每个落后仓库的建议合并命令
   aiw branch sync --apply      # 自动执行 fetch → checkout 项目分支 → merge 产品分支（冲突时停下提示手工解决）
   # 合并完成后把 registry.json 中该项目的 base.commit 更新为新 HEAD 并提 PR
   ```
4. **项目定制隔离**：仅在 `proj/<code>` 上的定制不要回流产品分支；若某定制成为通用能力，先抽象为开关再回流。

`aiw branch status/sync` 的判断依据：`workspace.json` 中各工程的 `base.branch`（产品分支）与各子仓库当前 `HEAD`，落后数即 `git rev-list --count HEAD..origin/<base.branch>`。

## 六、知识分层与共享

会话读取顺序：**平台内核 → 产品层 `.ai/` → 项目层 `.ai-local/`**（见 `.ai/AGENTS.md`「三层知识结构」）。

- **产品层**（随 hub 提交，全员共享）：补充规范写入 hub 的 `.ai/rules/`（如产品线接口约定、术语表）；经验沉淀写入 hub `.ai/memory/`；共享文档放 `docs/`。修改走 PR，评审后 `aiw hub pull` 即对全体成员生效；
- **项目层**（`.ai-local/`，不入库）：本项目/本机特有的补充规范 `rules/` 与本地记忆 `memory/`，结构同 `.ai/`；
- **`/remember` 的 scope**：`product`（默认，写 hub `.ai/memory/`，提 PR）或 `project`（写 `.ai-local/memory/`）；
- **冲突优先级**：安全红线 > 用户当前指令 > 产品层规范 > 项目层补充 > 历史决策 > AI 默认行为。

## 七、日常命令速查

已初始化的 hub 工作区更新入口：

- 知识库变更 → `aiw hub pull` + `aiw sync`（`branch status/sync` 自动读取最新 `registry.json` 基线）；
- 新增/移除工程 → `aiw project add <code>`（init 后随时按 registry 新增工程；亦用于对账：补克隆缺失仓库、清理 registry 已移除仓库的快照条目）/ `aiw project remove <code> [--delete-dirs]`（清理快照与 `.gitignore`，默认保留克隆目录）/ `aiw project list` 查看现状；也可以用原配置重跑 `aiw init workspace.json`（幂等，仅克隆新仓库并合并快照）；
- 平台内核升级 → 先 `aiw update` 自更新二进制，再对 hub 根执行 `aiw install . --update --hooks`（保留 hub 的 memory 与 config）后提交 PR，成员 `aiw hub pull` + `aiw sync` 生效。

| 命令 | 作用 |
|---|---|
| `aiw project list [dir]` | 列出工作区快照中的工程、基线与仓库克隆状态 |
| `aiw project add [<code>|<dir>] [dir] [--hooks]` | 按 registry 新增工程或对账已有工程（克隆缺失仓库、指针 AGENTS.md、钩子、清理已移除仓库条目）；省略编码进入交互式选择（也与新克隆的仅含 registry.json 的 hub 目录直接搭配起步） |
| `aiw project remove [<code>|<dir>] [dir] [--delete-dirs]` | 从工作区移除工程；默认保留克隆目录，`--delete-dirs` 一并删除；省略编码进入交互式选择（编码或序号）并确认是否删除克隆目录 |
| `aiw hub pull [dir]` | 在 hub 工作区根（或指定目录）拉取知识库更新（`git pull --ff-only`），随后 `aiw sync` 刷新适配层 |
| `aiw branch status [dir] [--fetch]` | 对比产品基线，列出各仓库落后提交数 |
| `aiw branch sync [dir] [--apply]` | 输出/执行产品分支向项目分支的下发合并 |
| `aiw sync [dir]` | 改 `.ai/` 或拉取 hub 后重新生成适配层 |
| `aiw update [--check] [--force]` | 读取 GitHub Release 最新发布自更新 aiw 二进制 |
| `aiw install <repo> --update --hooks` | 平台内核升级（hub 仓库也用它升级产品层 `.ai/` 的基线规范，保留 memory 与 config） |

> 交互式 `project add` / `project remove` 若发现当前目录不是 hub 工作区（如直接解压的发布包目录、普通工程目录），会自动列出子目录中可用的 hub 工作区，也可直接输入工作区路径（留空中止）；还没有工作区时请先按第四节 `aiw init` 初始化。
>
> 以上 hub/分支/工程运维操作已内置为 `/aiw` 命令与 `aiw-ops` Skill（`.ai/skills/aiw-ops/SKILL.md`）：可直接让 AI 自动执行（如"拉取产品知识库"、"把 or 工程加进来"、"查看/下发产品基线"）；破坏性操作（`--delete-dirs`、`branch sync --apply`）与远端/提交前 AI 会先确认。

## 八、权限与治理建议

- **hub 仓库**：产品组负责人 + 各交付组代表有合并权（Code Owners），产品规范/注册表变更必须 PR 评审；保护 `main`（产品分支名可按团队，如 `release/x`），禁止直接推送；
- **产品分支 `release/*`**：只接受 cherry-pick/PR 合入的通用修复与需求，必须有测试验证；
- **项目分支 `proj/*`**：对应交付组维护，可自主提交，但合并产品基线下发后须更新 `registry.json` 的 `base.commit`；
- **子仓库**：被 hub `.gitignore` 忽略，各自独立提交推送；hub 里只留指针 `AGENTS.md`、注册表与文档；
- **记忆与文档**：禁止写入密钥、内网地址、客户真实数据（遵守 `.ai/rules/security.md`），产品级共享前按此把关。
