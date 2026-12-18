package main

import "embed"

// template/.ai 结构骨架与 hooks/ 钩子分发器直接打进二进制，运行时零外部文件依赖；aiw 不内置任何团队规范。

//go:embed all:template
var templateFS embed.FS

//go:embed all:hooks
var hooksFS embed.FS
