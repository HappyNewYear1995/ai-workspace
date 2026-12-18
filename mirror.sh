#!/usr/bin/env bash
# 把本仓库同步到内网镜像仓库（双仓库：外网 GitHub + 内网 Git 服务）。
# 用法: bash mirror.sh <内网仓库地址>
#   或: INTRANET_REMOTE=<内网仓库地址> bash mirror.sh
# 首次会在本仓库添加名为 intranet 的 remote；之后可只执行 bash mirror.sh <内网仓库地址>
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

URL="${1:-${INTRANET_REMOTE:-}}"
[ -n "$URL" ] || { echo "[mirror] 用法: bash mirror.sh <内网仓库地址>（或设置 INTRANET_REMOTE）"; exit 1; }

if git remote get-url intranet >/dev/null 2>&1; then
  git remote set-url intranet "$URL"
else
  git remote add intranet "$URL"
fi

git push intranet --all
git push intranet --tags
echo "[mirror] 已同步全部分支与标签到内网仓库: $URL"
