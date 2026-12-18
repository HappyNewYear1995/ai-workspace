---
name: aiw-ops
description: aiw 工作区自动化运维工作流。AI 自动执行 aiw CLI：读取 GitHub Release 自更新 aiw 二进制、更新工作区结构模板与适配层、同步、初始化/接入、hub 拉取、工程增删与对账、分支基线查看与下发。触发条件：用户说"更新/升级工作区或结构模板/更新 aiw"、"aiw sync"、"拉取产品知识库"、"新增/删除工程"、"查看/下发产品基线"，或输入 /update、/aiw。
---

# aiw 运维自动化 Skill

把 `aiw` 的更新与运维操作交给 AI 直接完成：识别工作区形态 → 定位 aiw → 按意图执行命令 → 验证并汇报。不要只把命令丢给用户照抄；需要交互凭据时再交给用户输入。

## 1. 前置识别

1. **定位 aiw**：先运行 `aiw version`（Windows 为 `aiw.exe`）；不在 PATH 时依次查找当前目录、上级目录、团队仓库/发布包内的 `dist/` 或解压目录。仍找不到：提示用户从团队仓库 `dist/`（或发布包 zip）取对应平台二进制（离线可用、零运行时依赖），放入 PATH 或项目工具目录后继续。
2. **判断工作区形态**（读文件确认，禁止猜测）：
   - **hub 工作区**：根目录有 `registry.json`（通常还有 `workspace.json`、`.git/`、产品层 `.ai/`）；
   - **工程工作区**：根目录有 `workspace.json` + `.ai/`，无 `registry.json`；
   - **单仓库**：仓库根有 `.ai/config.json`，无 `workspace.json`。
3. **先读现状**：`.ai/config.json`（aiTools/adapters）、`workspace.json` 或 `registry.json`、`git status`；保留用户未提交改动。
4. 需要字段或流程细节时，读 aiw 同目录的 `README.md`、`docs/getting-started.md`、`docs/hub-guide.md`（发布包自带）。
5. 用户意图映射到下方操作；关键参数缺失（如目录、工程编码）先结构化确认，禁止猜测硬跑。

## 2. 操作对照表

| 用户意图 | AI 执行命令 | 要点 |
|---|---|---|
| 查看版本/环境 | `aiw version` | 汇报版本；顺便确认 git 可用 |
| 更新 aiw 二进制（自更新） | `aiw update`（可先 `aiw update --check` 预览；`--force` 强制重装最新版） | 直接读取 GitHub Release 最新发布，下载当前平台发布包，校验 SHA256 与版本输出后替换自身；需能访问 GitHub（代理走 `HTTPS_PROXY`）且二进制目录可写；失败保留旧版并汇报原因 |
| 更新 aiw 与工作区结构模板（推荐） | `aiw update` → `aiw install <工作区根或仓库路径> --update --hooks` | `/update` 默认走此流程；`aiw update` 已是最新会自动跳过；自更新失败时保留旧版，报告原因并按用户意愿决定是否仅用当前版本更新结构模板 |
| 更新工作区结构模板 | 单仓库/工作区根：`aiw install <工作区根或仓库路径> --update --hooks`；当前目录：`aiw --update --hooks` | 新结构模板随新版 aiw 携带，需要时先执行 `aiw update`；只覆盖 aiw 管理的结构模板文件（`AGENTS.md`、`skills/aiw-ops/`、`commands/aiw.md`、`update.md`、`remember.md`），**保留**团队规则/角色/技能/命令、`.ai/hooks/`、`memory/` 与 `config.json`，并自动 `aiw sync`；旧版内置文件首次升级时转为项目自有并保留 |
| 更新 hub 产品层结构模板 | hub 根：`aiw install . --update --hooks` → `aiw sync` | 只覆盖 aiw 管理的结构模板文件，保留 hub 的规则/角色/技能/命令等团队文件、`memory/` 与 config；变更提交走 PR，不直接 push 受保护分支；提醒成员 `aiw hub pull` + `aiw sync` |
| 改 `.ai/` 或 aiTools 后刷新适配层 | `aiw sync [dir]` | `.ai/` 是唯一事实源；带 `GENERATED` 标记的适配文件禁止手改 |
| 初始化新工作区/按配置新增工程 | 编辑或生成 `workspace.json`（字段参考 `workspace.example.json` / `workspace.hub.example.json`）后 `aiw init workspace.json --hooks` | 幂等续跑；失败时改 `workspace.init.json` 再 `aiw init workspace.init.json`；AI 优先配置驱动，只有缺交互输入时才用 `aiw init` 交互式 |
| 已有项目接入 | `aiw install <dir> --hooks --project-name <name>` → 编辑 `.ai/config.json` → 在 `.ai/rules/` 编写团队规则（aiw 不内置规范）→ `aiw sync` | 不覆盖无 `GENERATED` 标记的自有文件（输出 skip 时汇报） |
| 拉取产品组知识库 | hub 根：`aiw hub pull` → `aiw sync` | `git pull --ff-only`；分叉或未提交改动导致失败时停下报告，禁止 reset/强推 |
| 新增工程/对账补克隆 | `aiw project add <code> [工作区目录] [--hooks]` | 按 registry 解析并克隆仓库、写指针 AGENTS.md、装钩子、更新快照；重复执行即对账（补克隆、清理已移除仓库条目） |
| 移除工程 | `aiw project remove <code> [工作区目录] [--delete-dirs]` | 默认保留克隆目录；`--delete-dirs` 属破坏性操作，必须先向用户确认；永久下架还需改 registry 提 PR |
| 查看工程/仓库状态 | `aiw project list [dir]` | 汇报工程、基线、仓库克隆状态 |
| 查看分支基线落后 | `aiw branch status [dir] --fetch` | 列出落后产品基线的提交数；对"无法判定"项说明原因 |
| 下发产品基线到项目分支 | 先 `aiw branch sync [dir]` 预演 → 向用户说明 → `aiw branch sync [dir] --apply` | fetch → checkout 项目分支 → merge；冲突即停，提示人工解决，禁止 reset --hard/强推；合并后按组件把本次合并的产品分支提交写入 `registry.json` 对应 `projects[].components[].baseline.commit`（主线版本有变化时同步更新 `baseline.version`，每个组件各自有效）并提 PR |

> `[dir]` 省略即当前目录。交互式 `project add/remove` 仅在 AI 无法以非交互方式确定编码/目录时使用（交互模式不适合 AI 管道执行）。

## 3. 自动化执行规则

- **能自动做的直接做**：读配置、定位、参数明确时直接执行命令并检查退出码与输出；幂等命令失败后先修正配置/参数再重跑，不要原样死循环。
- **失败要定位**：把 aiw 输出的修复提示当作下一步依据（缺 `registry.json` → 当前目录不是 hub 工作区；缺 `workspace.json` → 先 `aiw init`；克隆失败 → 网络/凭据/地址）；无法自动解决时给出明确下一步。
- **缺 registry.json 不要循环重试**：`aiw` 发布包解压目录只是工具目录，不是 hub 工作区；`registry.json` 属于产品组知识库仓库（hub），不随发布包生成。已有 hub 仓库时先克隆或在命令中指定 hub 目录；没有时按 `docs/hub-guide.md` 创建 hub（本地目录先 `aiw install . --hooks --project-name <产品名>`，把 `registry.example.json` 复制为 `registry.json` 填写后即可用 `aiw project add` 起步，再按需 git 初始化/推送）后 `aiw init` 接入；不需要 hub 时改用非 hub 的 `aiw init` 普通工作区（`project add/remove` 仅用于 hub 工作区），禁止对同一目录反复填入同一路径重试。
- **自更新**：`aiw update` 读取 GitHub Release 最新发布（`releases/latest`）并自动替换二进制；网络/代理失败、当前平台无发布包、目录无写权限时不得手工覆盖，保留旧版并汇报原因；`GITHUB_TOKEN` 环境变量可用于提高 API 限额，不索要、不记录令牌。
- **破坏性操作先确认**：`project remove --delete-dirs`、`branch sync --apply`、删除分支/目录、强制推送等，执行前说明影响并获得用户确认。
- **远端与提交**：push、PR、打 tag 未经用户明确要求不执行；提交信息与流程遵循工作区 `.ai/rules/` 中的团队规则（如团队有约定）；hub 仓库的规范/registry 变更提示走 PR 评审。
- **凭据**：git 克隆/推送需要账号密码或 SSH 时，给出命令并让用户自行完成凭据交互，不索要、不记录、不写入密钥。
- **分支规范以 hub 团队规则为准**：aiw 不内置分支命名/分组、开发测试分支或回流流程，只按 `registry.json` 的 `mainlines[].branch`、`projects[].branch`、`components[].branch`、`components[].baseline.branch` 计算并执行产品基线 → 项目分支的合并；分支字段缺失时提示补齐 registry，不要自行推断命名。
- **不碰生成物**：禁止手改带 `GENERATED` 的文件；改 `.ai/` 后执行 `aiw sync`。
- **团队文件与结构模板**：`.ai/rules/` 等目录中的规则、角色、技能、命令以及 `.ai/hooks/` 由团队维护，升级保留；不要修改 aiw 管理的结构模板文件（升级会覆盖）。

## 4. 汇报

一句话说明执行的命令与结果（通过/失败）、改动的目录或文件、下一步动作（提交/PR、通知成员 `aiw hub pull`、手工解决冲突等）。简洁中文，不罗列构建产物清单。
