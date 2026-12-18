#!/usr/bin/env bash
# 把本仓库同步到内网镜像仓库（双仓库：外网 GitHub + 内网 Git 服务）。
# 地址读取顺序：命令行参数 > 环境变量 INTRANET_REMOTE > 同目录 mirror.conf（模板见 mirror.conf.example）
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

CFG_URL=""
if [ -f mirror.conf ]; then
  CFG_URL=$(sed -n 's/^[[:space:]]*INTRANET_REMOTE[[:space:]]*=[[:space:]]*//p' mirror.conf | tail -n 1 | tr -d '\r' | sed 's/[[:space:]]*$//')
fi
URL="${1:-${INTRANET_REMOTE:-$CFG_URL}}"
[ -n "$URL" ] || { echo "[mirror] 未配置内网仓库地址：请复制 mirror.conf.example 为 mirror.conf 并填写 INTRANET_REMOTE，或执行 bash mirror.sh <内网仓库地址>"; exit 1; }

if git remote get-url intranet >/dev/null 2>&1; then
  git remote set-url intranet "$URL"
else
  git remote add intranet "$URL"
fi

git push intranet --all
git push intranet --tags
echo "[mirror] 已同步全部分支与标签到内网仓库: $URL"
