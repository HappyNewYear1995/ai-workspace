#!/usr/bin/env bash
# 打包发布制品到 release/：各平台 zip 内含 aiw 二进制 + 使用文档 + 示例配置。
# 制品不含 Go 源码/模板/钩子文件——template 与 hooks 已经 go:embed 打进二进制。
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

VERSION=$(sed -n 's/^const version = "\(.*\)"/\1/p' main.go)
[ -n "$VERSION" ] || { echo "[package] 无法从 main.go 解析版本号"; exit 1; }

echo "[package] aiw $VERSION，先执行构建..."
bash build.sh > /dev/null

PKG=.pkg
REL=release
rm -rf "$PKG" "$REL"
mkdir -p "$REL"

package_one() {
  local plat="$1" bin="$2" outname="$3"
  local dir="$PKG/aiw-$VERSION-$plat"
  mkdir -p "$dir/docs" "$dir/mcp"
  cp "$bin" "$dir/$outname"
  cp README.md LICENSE workspace.example.json workspace.hub.example.json registry.example.json "$dir/"
  cp docs/getting-started.md docs/hub-guide.md "$dir/docs/"
  cp mcp/mcp.example.json "$dir/mcp/"
  local src dst
  src=$(cygpath -m "$dir")
  dst=$(cygpath -m "$REL/aiw-$VERSION-$plat.zip")
  powershell -NoProfile -Command "Compress-Archive -Path '$src/*' -DestinationPath '$dst' -Force"
  echo "[package] release/aiw-$VERSION-$plat.zip"
}

package_one windows-amd64 dist/aiw.exe aiw.exe
package_one linux-amd64 dist/aiw-linux aiw
package_one darwin-arm64 dist/aiw-darwin-arm64 aiw
package_one darwin-amd64 dist/aiw-darwin aiw

echo "[package] 完成:"
ls -lh "$REL"
rm -rf "$PKG"
