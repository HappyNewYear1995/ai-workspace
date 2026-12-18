#!/usr/bin/env bash
# 构建 aiw 多平台二进制到 dist/（需要 Go 1.26+）
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

mkdir -p dist
BUILD_FLAGS=(-trimpath -ldflags "-s -w")

echo "[build] windows/amd64 → dist/aiw.exe"
go build "${BUILD_FLAGS[@]}" -o dist/aiw.exe .

echo "[build] linux/amd64 → dist/aiw-linux"
GOOS=linux GOARCH=amd64 go build "${BUILD_FLAGS[@]}" -o dist/aiw-linux .

echo "[build] darwin/arm64 → dist/aiw-darwin-arm64"
GOOS=darwin GOARCH=arm64 go build "${BUILD_FLAGS[@]}" -o dist/aiw-darwin-arm64 .

echo "[build] darwin/amd64 → dist/aiw-darwin"
GOOS=darwin GOARCH=amd64 go build "${BUILD_FLAGS[@]}" -o dist/aiw-darwin .

echo "[build] 完成:"
ls -lh dist/
