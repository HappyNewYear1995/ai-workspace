package main

import "embed"

// template/.ai 规范内核与 hooks/ 共享钩子直接打进二进制，运行时零外部文件依赖。

//go:embed all:template
var templateFS embed.FS

//go:embed all:hooks
var hooksFS embed.FS
