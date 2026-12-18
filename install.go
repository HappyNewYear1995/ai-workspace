package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const templateAiRoot = "template/.ai"

// installHooks 把内嵌钩子装入 target/scripts/git-hooks 并设置 core.hooksPath
func installHooks(target string, report *[]string) {
	hooksDst := filepath.Join(target, "scripts", "git-hooks")
	os.MkdirAll(hooksDst, 0o755)
	entries, err := hooksFS.ReadDir("hooks")
	if err != nil {
		*report = append(*report, fmt.Sprintf("fail  %s: 读取内嵌钩子失败（%v）", filepath.Base(target), err))
		return
	}
	for _, e := range entries {
		if e.IsDir() || e.Name() == "README.md" {
			continue
		}
		data, err := hooksFS.ReadFile("hooks/" + e.Name())
		if err != nil {
			continue
		}
		if err := os.WriteFile(filepath.Join(hooksDst, e.Name()), []byte(normalizeLF(string(data))), 0o755); err != nil {
			continue
		}
	}
	if fileExists(filepath.Join(target, ".git")) {
		cmd := exec.Command("git", "config", "core.hooksPath", "scripts/git-hooks")
		cmd.Dir = target
		if err := cmd.Run(); err == nil {
			*report = append(*report, fmt.Sprintf("ok    %s: Git 钩子已安装并启用", filepath.Base(target)))
			return
		}
	}
	*report = append(*report, fmt.Sprintf("note  %s: 非 git 仓库，钩子已放置但需手动 git config core.hooksPath scripts/git-hooks", filepath.Base(target)))
}

// overwriteAiKernel 用内嵌模板覆盖内核（AGENTS.md + rules/agents/skills/commands），保留 memory/ 与 config.json
func overwriteAiKernel(targetAi string) error {
	if data, err := templateFS.ReadFile(templateAiRoot + "/AGENTS.md"); err == nil {
		os.WriteFile(filepath.Join(targetAi, "AGENTS.md"), []byte(normalizeLF(string(data))), 0o644)
	}
	for _, dir := range []string{"rules", "agents", "skills", "commands"} {
		os.RemoveAll(filepath.Join(targetAi, dir))
		if err := copyTreeFS(templateFS, templateAiRoot+"/"+dir, filepath.Join(targetAi, dir)); err != nil {
			return fmt.Errorf("复制 %s 失败: %w", dir, err)
		}
	}
	return nil
}

// runInstall 把规范内核装入目标项目并生成适配层。
// update=false 全新安装（目标已有 .ai 时报错）；update=true 升级（保留 memory 与 config.json）。
func runInstall(target string, update, hooks bool, projectName string, report *[]string) error {
	target, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if !fileExists(target) {
		return fmt.Errorf("目标目录不存在: %s", target)
	}
	targetAi := filepath.Join(target, ".ai")

	if update {
		if !fileExists(targetAi) {
			return fmt.Errorf("目标项目没有 .ai/，请去掉 --update 做全新安装")
		}
		if err := overwriteAiKernel(targetAi); err != nil {
			return err
		}
		fmt.Println("[aiw install] 升级完成：rules/agents/skills/commands/AGENTS.md 已更新，memory/ 与 config.json 已保留。")
	} else {
		if fileExists(targetAi) {
			return fmt.Errorf("目标项目已存在 .ai/。如需升级请用 --update（保留 memory 与 config）")
		}
		if err := copyTreeFS(templateFS, templateAiRoot, targetAi); err != nil {
			return fmt.Errorf("安装 .ai/ 失败: %w", err)
		}
		cfg, err := readAiConfig(targetAi)
		if err != nil {
			return err
		}
		if projectName == "" {
			projectName = filepath.Base(target)
		}
		cfg.Project.Name = projectName
		if err := writeAiConfig(targetAi, cfg); err != nil {
			return err
		}
		fmt.Printf("[aiw install] 已安装 .ai/ 到 %s（项目名: %s）\n", target, projectName)
	}

	if hooks {
		installHooks(target, report)
	}
	return runSync(target)
}
