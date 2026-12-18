---
name: build-verify
description: 构建验证工作流。改动代码后运行完整的构建+静态检查+测试链路，确认三重绿色。触发条件：任何代码改动完成后、提交前、用户说"验证一下/跑一下构建"。
---

# 构建验证 Skill

代码改动后禁止直接宣布完成，必须走完本链路并全部通过（三重验证：构建、静态检查、测试）。

## 步骤

1. **识别项目类型**：读取根目录标志文件确定工具链：
   - `go.mod` → Go；`package.json` → Node/前端；`pom.xml`/`build.gradle` → Java；`Cargo.toml` → Rust；`pyproject.toml`/`requirements.txt` → Python。
2. **构建**：
   - Go: `go build ./...`
   - Node: `npm run build`（无 build 脚本则 `npx tsc --noEmit`）
   - Java: `mvn -q compile` 或 `gradle build -x test`
   - Python: 语法级 `python -m compileall <改动目录>`
3. **静态检查**：
   - Go: `go vet ./...` + `gofmt -l .`（有 golangci-lint 则加跑）
   - Node: `npm run lint`（存在时）
   - Java: 项目配置的 checkstyle/spotbugs
4. **测试**：运行与改动相关的测试包/文件；无法确定范围时跑全量。
5. **失败处理**：任何一步失败 → 修复根因 → 从失败步骤重跑；禁止跳过、禁止 `--no-verify` 类绕过。
6. **汇报**：一句话汇报每步结果（命令 + 通过/失败），失败项列出根因与修复说明。

## 约束

- 三步全绿才算验证完成；
- 构建产物路径、临时文件在结束前清理；
- 长耗时命令（>2 分钟）用后台执行并等待结果，不阻塞不轮询空转。
