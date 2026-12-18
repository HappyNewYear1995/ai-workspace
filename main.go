package main

import (
	"fmt"
	"os"
	"strings"
)

const version = "1.2.0"

const usage = `aiw — AI-WORKSPACE 团队 AI 编码工作区 CLI（零运行时依赖）

用法:
  aiw init [config.json] [--root <目录>] [--hooks]
      初始化工程工作区：建目录 → 克隆仓库 → 安装 .ai/ 结构骨架 → 生成适配层 → 装钩子。
      不带 config.json 时进入交互式问答（工程编码/名称/仓库/hub/AI 工具/首选模型）。
      配置含 hub 时：工作区根 = 产品组知识库仓库克隆（含 registry.json 与产品层 .ai/），
      工程可按 registry 的 project 编码解析仓库与分支。
  aiw install <dir> [--update] [--hooks] [--project-name <name>]
      把 .ai/ 结构骨架装入已有项目（aiw 不内置规范）；--update 升级：只覆盖 aiw
      管理的结构模板文件，旧版内置规范转为项目自有保留，团队规则/角色/技能/命令、
      memory 与 config.json 保留。
      省略 <dir> 默认当前目录；也可直接用 aiw --update --hooks（等价于 aiw install . --update --hooks）。
  aiw sync [dir]
      从 .ai/ 重新生成适配层文件（默认当前目录）。
  aiw hub pull [dir]
      hub 工作区根拉取产品组知识库更新（git pull --ff-only）。
  aiw branch status [dir] [--fetch]
      对比 registry 中的产品基线分支，列出各工程仓库落后提交数。
  aiw branch sync [dir] [--apply]
      输出/执行产品基线下发合并步骤（fetch → checkout 项目分支 → merge）。
  aiw project list [dir]
      列出工作区快照中的工程（项目/主线/组件版本、基线、仓库克隆状态）。
  aiw project add [<project-code>|<dir>] [dir] [--hooks]
      init 后新增工程：按 hub registry.json 解析并克隆仓库、写指针、装钩子、更新快照；
      也对已有工程做对账（补克隆缺失仓库、清理 registry 已移除仓库的条目）。
      省略工程编码（如 aiw project add）进入交互式：列出 registry 工程供选择；目录只含
      registry.json（新克隆的 hub 知识库）也可直接 add 起步。
  aiw project remove [<project-code>|<dir>] [dir] [--delete-dirs]
      从工作区移除工程（清理快照与 .gitignore；默认保留克隆目录，--delete-dirs 一并删除）。
      省略工程编码进入交互式：列出当前工程（编码或序号选择）并询问是否删除克隆目录。
  aiw update [--check] [--force]
      读取 GitHub Release 最新发布，下载当前平台发布包并校验后替换 aiw 二进制。
      --check 仅检查最新版本；--force 同版本或本地版本更高时也强制安装最新发布版。
  aiw version
      打印版本。

配置文件示例见仓库 workspace.example.json，产品组注册表见 registry.example.json。`

func main() {
	cleanupStaleBinary()
	if len(os.Args) < 2 {
		fmt.Println(usage)
		os.Exit(1)
	}
	cmd := os.Args[1]
	var err error
	switch cmd {
	case "version", "-v", "--version":
		fmt.Println("aiw " + version)
	case "sync":
		dir := "."
		if len(os.Args) > 2 {
			dir = os.Args[2]
		}
		err = runSync(dir)
	case "install":
		err = runInstallCmd(os.Args[2:])
	case "init":
		err = runInitCmd(os.Args[2:])
	case "hub":
		err = runHubCmd(os.Args[2:])
	case "branch":
		err = runBranchCmd(os.Args[2:])
	case "project":
		err = runProjectCmd(os.Args[2:])
	case "update":
		err = runUpdateCmd(os.Args[2:])
	case "help", "-h", "--help":
		fmt.Println(usage)
	default:
		if strings.HasPrefix(cmd, "-") {
			// 省略 install 子命令时按安装/升级处理：aiw --update --hooks == aiw install . --update --hooks
			err = runInstallCmd(os.Args[1:])
			break
		}
		fmt.Fprintln(os.Stderr, "未知命令:", cmd)
		fmt.Println(usage)
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "\n[aiw] 中止：%v\n", err)
		os.Exit(1)
	}
}

func runInstallCmd(args []string) error {
	var update, hooks bool
	var projectName, target string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--update":
			update = true
		case "--hooks":
			hooks = true
		case "--project-name":
			if i+1 >= len(args) {
				return fmt.Errorf("--project-name 缺少取值")
			}
			i++
			projectName = args[i]
		default:
			if strings.HasPrefix(a, "--project-name=") {
				projectName = strings.TrimPrefix(a, "--project-name=")
			} else if strings.HasPrefix(a, "-") {
				return fmt.Errorf("未知参数: %s", a)
			} else if target == "" {
				target = a
			} else {
				return fmt.Errorf("多余参数: %s", a)
			}
		}
	}
	if target == "" {
		target = "."
	}
	var report []string
	if err := runInstall(target, update, hooks, projectName, &report); err != nil {
		return err
	}
	if len(report) > 0 {
		printReport(report)
	}
	return nil
}

func runInitCmd(args []string) error {
	var hooks bool
	var root, configPath string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--hooks":
			hooks = true
		case "--root":
			if i+1 >= len(args) {
				return fmt.Errorf("--root 缺少取值")
			}
			i++
			root = args[i]
		default:
			if strings.HasPrefix(a, "--root=") {
				root = strings.TrimPrefix(a, "--root=")
			} else if strings.HasPrefix(a, "-") {
				return fmt.Errorf("未知参数: %s", a)
			} else if configPath == "" {
				configPath = a
			} else {
				return fmt.Errorf("多余参数: %s", a)
			}
		}
	}
	return runInit(configPath, root, hooks)
}
