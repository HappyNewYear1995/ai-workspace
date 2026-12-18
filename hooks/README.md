# hooks/ — Git 钩子分发器（不含校验规范）

aiw 只提供钩子分发结构，**不内置任何提交信息或安全校验规则**。

`--hooks` 会把内嵌的 `pre-commit`、`commit-msg` 分发器复制到目标仓库 `scripts/git-hooks/` 并设置 `core.hooksPath`。分发器会按层查找并执行团队自有脚本（POSIX sh，返回非 0 即拦截提交）：

1. `<repo>/.ai/hooks/<hook>`
2. `<repo>/.ai-local/hooks/<hook>`
3. `<repo>/../.ai/hooks/<hook>`（工作区布局：hub 产品层）
4. `<repo>/../.ai-local/hooks/<hook>`（工作区布局：项目层本地补充）

`<hook>` 为 `pre-commit` 或 `commit-msg`。团队脚本放在 `.ai/hooks/` 下随仓库提交（hub 产品层或单仓库均可用），`aiw install --update` 不会覆盖该目录。

## 示例：团队自带 Conventional Commits 校验

```sh
mkdir -p .ai/hooks
cat > .ai/hooks/commit-msg <<'EOF'
#!/bin/sh
set -eu
head -n 1 "$1" | grep -Eq '^(feat|fix|chore|docs|refactor|test)(\([a-z0-9_-]+\))?: .+' || {
  echo "[commit-msg] 提交信息不符合团队格式，详见 .ai/rules/git-commit.md"
  exit 1
}
EOF
```

## 安装方式

安装/初始化命令带 `--hooks` 参数时自动完成（推荐）：

```bash
aiw install <target> --hooks     # 已有项目
aiw init workspace.json --hooks  # 新工程工作区（每个子仓库都装）
```

效果：分发器（已内嵌进 aiw 二进制）复制到目标项目 `scripts/git-hooks/`，并执行 `git config core.hooksPath scripts/git-hooks`。
选 `core.hooksPath` 而不是写 `.git/hooks/`，是为了让钩子随仓库提交、全员自动生效。

## 维护约定

- 本目录是 aiw 自带的分发器源码，已通过 `go:embed` 打进二进制：修改后须重新 `bash build.sh` 并分发新二进制，再对项目跑 `aiw install <dir> --update --hooks`；
- 分发器必须 POSIX sh 兼容（Windows 团队用 Git Bash 执行）；
- 具体校验规则（密钥扫描、提交格式等）由团队写在 `.ai/hooks/` 脚本中，不放进本目录。
