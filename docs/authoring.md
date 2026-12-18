# 编写指南（Authoring Guide）

面向本仓库的维护者：如何正确地新增/修改规范、Agent、Skill、命令与记忆模板。

## 总原则

1. `.ai/` 内核**工具无关**：正文不引用任何特定工具的功能（如 Claude 特有语法）；工具差异全部由适配层（`sync.go`）处理；
2. 一个文件一个主题，控制在 200 行内；超长说明该拆分了；
3. 写"可执行的规则"，不写"正确的废话"——每条规则要能判断违反与否；
4. 修改内核后必须重新构建（内核经 `go:embed` 打进二进制）并本地跑一次安装 + 同步验证（见文末"提交前检查"）。

## 各类内容的写法

### rules/（规范）

- 首行 `# 标题`（同步器会提取为 Cursor mdc 的 description，务必准确）；
- 结构建议：总则 → 分条规则 → 语言/场景特定条款；
- 规则用"必须/禁止/优先"等可判定措辞，避免"尽量/最好"；
- 涉及 AI 助手行为的，单列"AI 助手约定"小节（现有文件均如此，保持一致）。

### agents/（角色）

- frontmatter 必须含 `name`、`description`、`tools`（与 Claude Code subagent 格式兼容，同步器原样分发）；
- description 写清"做什么 + 什么时候用"，这是主 Agent 决定是否委派的依据；
- 正文结构：角色定位一句话 → 工作流程（编号步骤）→ 输出格式 → 约束/禁止事项。

### skills/（工作流）

- 目录名即 skill 名（kebab-case）；`SKILL.md` frontmatter 含 `name`、`description`；
- description 必须写**触发条件**（用户会说什么话/出现什么场景时命中）；
- 正文是"步骤清单"而非知识介绍：每步做什么、用什么命令、失败怎么办；
- 与 agent 的区别：skill 是"流程"（谁执行都一样），agent 是"角色"（带判断与产出格式）。

### commands/（斜杠命令）

- frontmatter 只需 `description`；正文引用对应的 skill/agent 文件路径，**不复制其内容**（避免两处维护）；
- 命令是入口，不是实现。

### memory/ 模板

- `decisions/0000-template.md` 是 ADR 骨架，改动它等于改动全团队决策记录格式，须谨慎并公告；
- `lessons/README.md` 定义收录标准与三段式模板；
- 本仓库 `template/.ai/memory/` 下**不放具体记忆内容**——那是各项目运行时产生的，模板只带索引骨架与说明。

### hooks/

- POSIX sh 兼容（Windows 走 Git Bash）；不使用 bash 数组、`[[ ]]` 等特性；
- 拦截类钩子必须给出清晰的原因与下一步指引；
- 控制耗时：pre-commit 只扫暂存 diff，不跑全量。

## 同步器（sync.go）改动

- 新增 adapter 时：在 `config.json` 的 `adapters` 加开关（默认值需考虑存量项目）、更新根 README 的适配表、生成文件必须带 `generatedMark` 头；
- 永远保留"无 GENERATED 标记不覆盖"的保护逻辑；
- adapter 关闭时必须实现对应生成物的清理（`removeGeneratedFile` / `removeGeneratedDir` / `removeGeneratedFilesInDir`）。

## 提交前检查

```bash
# 在本仓库根目录
go vet . && bash build.sh                      # 构建全平台二进制
mkdir -p /tmp/aiw-check
./dist/aiw.exe install /tmp/aiw-check          # 全新安装
./dist/aiw.exe install /tmp/aiw-check --update # 升级模式
./dist/aiw.exe sync /tmp/aiw-check             # 二次同步验证幂等
rm -rf /tmp/aiw-check
```

确认：构建无报错、安装/升级/二次同步输出一致（幂等）。改动 `initws.go`/`interactive.go` 时另测：配置文件驱动与管道交互（`printf '...\n' | aiw init`）两条路径。改动 `update.go` 时另测：`./dist/aiw.exe update --check`，并用临时目录里的旧版本副本验证 `aiw update` 下载校验与自替换（不要覆盖仓库 `dist/` 产物）。

发版与自动打包按 [`.ai/rules/release.md`](../template/.ai/rules/release.md) 执行：修改 `main.go` 的 `const version`（唯一事实源）→ `bash package.sh` 重打包并完成校验 → 提交 `dist/` 与 `release/` → 打附注 tag `vX.Y.Z` → `gh release create vX.Y.Z release/aiw-X.Y.Z-*.zip --title "vX.Y.Z" --notes-file <发布说明.md>` 上传四平台发布包，并为每个 Release 附带非空发布说明（模板与必填结构见该规范）。
