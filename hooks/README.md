# hooks/ — 团队共享 Git 钩子

| 钩子 | 作用 | 对应规范 |
|---|---|---|
| `pre-commit` | 扫描暂存内容中的疑似密钥/凭据，命中即拦截 | `.ai/rules/security.md` |
| `commit-msg` | 校验 Conventional Commits 格式 | `.ai/rules/git-commit.md` |

## 安装方式

安装/初始化命令带 `--hooks` 参数时自动完成（推荐）：

```bash
aiw install <target> --hooks     # 已有项目
aiw init workspace.json --hooks  # 新工程工作区（每个子仓库都装）
```

效果：钩子（已内嵌进 aiw 二进制）复制到目标项目 `scripts/git-hooks/`，并执行 `git config core.hooksPath scripts/git-hooks`。
选 `core.hooksPath` 而不是写 `.git/hooks/`，是为了让钩子随仓库提交、全员自动生效。

## 维护约定

- 钩子已通过 `go:embed` 打进 aiw 二进制：修改本目录文件后须重新 `bash build.sh` 并分发新二进制，再对项目跑 `aiw install <dir> --update --hooks` 重新分发；
- 钩子必须 POSIX sh 兼容（Windows 团队用 Git Bash 执行）；
- `pre-commit` 误报时可 `--no-verify` 跳过单次，但须在 PR 描述中说明——禁止把跳过当习惯。
