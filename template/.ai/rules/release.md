# 版本发布与自动打包规范

> 发布是对外可见、难以回退的操作。先按本规范自动打包与校验，再经用户确认后执行 tag 与 GitHub Release。

## 版本号规则

- 采用语义化版本 `MAJOR.MINOR.PATCH`；Git tag 带 `v` 前缀（如 `v1.0.0`），二进制与发布包文件名不带 `v`；
- **唯一事实源**：`main.go` 的 `const version`。发布前必须核对以下四处完全一致：
  - `aiw version` 输出、`release/aiw-<version>-<平台>.zip` 文件名、Git tag `v<version>`、GitHub Release 标题；
- 版本递增：不兼容变更 → MAJOR；向后兼容的新功能 → MINOR；缺陷修复/文档/杂项 → PATCH；预发布可加 `-rc.N`；
- 已发布的 tag / Release 禁止移动、覆盖或复用；发现问题时发布新的 PATCH 版本，并在 Release 说明中标注。

## 自动构建与打包

- 构建唯一入口：`bash build.sh`
  - 产物：`dist/aiw.exe`（windows/amd64）、`dist/aiw-linux`（linux/amd64）、`dist/aiw-darwin-arm64`（darwin/arm64）、`dist/aiw-darwin`（darwin/amd64）；
  - 构建参数固定 `-trimpath -ldflags "-s -w"`；Go 模块零第三方依赖，离线可构建（需 Go 1.26+）；
- 打包唯一入口：`bash package.sh`（先执行 `build.sh`，再打包到 `release/aiw-<version>-<平台>.zip`；Windows 主机执行，使用 PowerShell Compress-Archive）
  - 每个 zip 必须包含：对应平台可执行文件、`README.md`、`LICENSE`、`docs/getting-started.md`、`docs/hub-guide.md`、`workspace.example.json`、`workspace.hub.example.json`、`registry.example.json`、`mcp/mcp.example.json`；
  - 发布包不得包含 Go 源码；模板与钩子已通过 `go:embed` 打入二进制；
- `dist/` 与 `release/` 制品随仓库提交，且与源码在同一提交内；版本号变化后由 `package.sh` 重建 `release/`，旧版本 zip 不保留在仓库；
- 禁止手工修改生成物或绕过脚本产出；改动 `template/.ai/`、`hooks/`、`package.sh` 后必须重新执行打包；
- 打包后必须校验：
  1. `go vet ./...` 通过、`gofmt -l *.go` 无输出；
  2. 二进制 `version` 输出与发布包文件名版本一致；
  3. 四个平台 zip 齐全，解压检查二进制、LICENSE、README、docs 均在；
  4. 新增/修改的文本文件为 LF（无 CRLF）；临时文件已清理。

## 发布流程（GitHub Release）

1. **准备**：确认在 `main` 分支、工作区干净且与 `origin` 同步；把 `main.go` 的 `const version` 改为目标版本；
2. **自动构建打包与校验**：执行 `bash package.sh`（内含 `build.sh`），并逐项完成上节校验；
3. **提交**：将版本号、规范/文档、`dist/`、`release/` 一并提交（提交信息如 `chore(release): v1.0.0`）；
4. **打 tag 并推送**：
   ```bash
   git tag -a v1.0.0 -m "v1.0.0"
   git push origin main
   git push origin v1.0.0
   ```
5. **创建 GitHub Release**（附四平台发布包资产；**必须**先按"Release 说明（每次必填）"准备非空发布说明并通过 `--notes-file` 传入）：
   ```bash
   gh release create v1.0.0 release/aiw-1.0.0-*.zip --title "v1.0.0" --notes-file <发布说明.md>
   ```
6. **验收**：`gh release view v1.0.0` 核对 tag 指向提交、Release 标题、4 个 zip 资产齐全可下载，且 Release 说明非空、包含变更摘要与下载/升级方式（可用 `gh release view v1.0.0 --json body --jq '.body | length'` 确认非 0）；
7. **通知升级**：提醒成员先执行 `aiw update` 自更新二进制（读取 GitHub Release 最新发布），再执行 `aiw install <工作区或仓库> --update --hooks` 升级内核。

## Release 说明（每次必填）

每次创建 GitHub Release（含补丁版本与预发布版本）都必须通过 `--notes-file` 附带非空 Release 说明，禁止空描述、只写版本号或使用默认占位文案。说明面向使用者，至少包含：

1. **变更摘要**：新增（feat）/ 修复（fix）/ 破坏性变更（无则明确写"无"）；
2. **下载资产**：本次上传的四个平台包列表；
3. **升级方式**：已有工作区/项目的升级命令（如 `aiw update` 更新二进制，再 `aiw install <工作区或仓库> --update --hooks` 更新内核）与注意事项；
4. **破坏性变更与迁移提示**：影响范围及处理步骤（无则写"无"）。

推荐模板：

```markdown
# vX.Y.Z

<一句话版本定位>

## 变更摘要
- feat: ...
- fix: ...

## 下载
| 平台 | 资产 |
|---|---|
| Windows | aiw-X.Y.Z-windows-amd64.zip |
| Linux | aiw-X.Y.Z-linux-amd64.zip |
| macOS Apple Silicon | aiw-X.Y.Z-darwin-arm64.zip |
| macOS Intel | aiw-X.Y.Z-darwin-amd64.zip |

## 升级方式
先更新 aiw 二进制：`aiw update`
再更新工作区内核：`aiw install <工作区或仓库> --update --hooks`

## 破坏性变更 / 迁移
- 无
```

## 硬性约束（AI 助手约定）

- 发布前必须向用户展示：版本号、变更摘要、构建/校验结果、待上传资产清单，获得明确确认后才执行 push / tag / Release；
- 未经用户要求不得发版、打 tag 或创建 Release；不得跳过脚本校验直接手工打包；
- 推送、打 tag 或创建 Release 失败时保留现状并报告原因，禁止强推或移动已有 tag；
- 每次创建 GitHub Release 必须附带非空 Release 说明，禁止空描述或仅标题发布；说明至少覆盖变更摘要、下载资产、升级方式与迁移提示；
- 发布说明与资产中不得出现密钥、令牌、内网地址；上传资产只取 `release/` 下的发布包；
- 执行 `/release` 时按 `.ai/skills/release-check/SKILL.md` 与本规范逐项检查。
