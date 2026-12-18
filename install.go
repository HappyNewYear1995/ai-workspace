package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	templateAiRoot     = "template/.ai"
	kernelManifestFile = ".aiw-kernel.json"
)

var kernelDirs = []string{"rules", "agents", "skills", "commands"}

type kernelManifest struct {
	Comment string   `json:"$comment"`
	Files   []string `json:"files"`
}

// templateKernelFiles 列出 aiw 管理的结构模板文件（AGENTS.md 与 rules/agents/skills/commands 下的内嵌结构文件），
// 不含 memory/ 与 config.json（这两部分初装后由项目维护）。
func templateKernelFiles() ([]string, error) {
	var files []string
	err := fs.WalkDir(templateFS, templateAiRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, templateAiRoot), "/")
		if rel == "config.json" || strings.HasPrefix(rel, "memory/") {
			return nil
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func writeKernelManifest(targetAi string, files []string) error {
	m := kernelManifest{
		Comment: "由 aiw 自动维护的结构模板文件清单，请勿手改；团队规则/角色/技能/命令/钩子请新增独立文件，升级时不会覆盖",
		Files:   files,
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(targetAi, kernelManifestFile), append(b, '\n'), 0o644)
}

func readKernelManifest(targetAi string) []string {
	b, err := os.ReadFile(filepath.Join(targetAi, kernelManifestFile))
	if err != nil {
		return nil
	}
	var m kernelManifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil
	}
	return m.Files
}

func isSafeKernelRel(rel string) bool {
	if rel == "" || strings.Contains(rel, "\\") || strings.HasPrefix(rel, "/") || strings.Contains(rel, ":") {
		return false
	}
	clean := path.Clean(rel)
	if clean != rel || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return false
	}
	if clean == "AGENTS.md" {
		return true
	}
	for _, d := range kernelDirs {
		if strings.HasPrefix(clean, d+"/") && len(clean) > len(d)+1 {
			return true
		}
	}
	return false
}

// installHooks 把内嵌钩子分发器装入 target/scripts/git-hooks 并设置 core.hooksPath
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
			*report = append(*report, fmt.Sprintf("ok    %s: Git 钩子分发器已安装并启用", filepath.Base(target)))
			return
		}
	}
	*report = append(*report, fmt.Sprintf("note  %s: 非 git 仓库，钩子已放置但需手动 git config core.hooksPath scripts/git-hooks", filepath.Base(target)))
}

// overwriteAiKernel 升级结构骨架：只覆盖 aiw 管理的结构模板文件；
// 旧版清单中已不属于 aiw 管理的文件（如旧版内置规范/角色/技能/命令）转为项目自有并保留，
// 团队规则、自定义角色/技能/命令、.ai/hooks/、memory/ 与 config.json 全部保留。
func overwriteAiKernel(targetAi string) error {
	files, err := templateKernelFiles()
	if err != nil {
		return fmt.Errorf("读取内嵌模板清单失败: %w", err)
	}
	current := make(map[string]bool, len(files))
	for _, rel := range files {
		current[rel] = true
	}
	var legacy []string
	for _, rel := range readKernelManifest(targetAi) {
		if current[rel] || !isSafeKernelRel(rel) {
			continue
		}
		if fileExists(filepath.Join(targetAi, filepath.FromSlash(rel))) {
			legacy = append(legacy, rel)
		}
	}
	for _, rel := range files {
		data, err := templateFS.ReadFile(templateAiRoot + "/" + rel)
		if err != nil {
			return fmt.Errorf("读取内嵌模板 %s 失败: %w", rel, err)
		}
		dst := filepath.Join(targetAi, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fmt.Errorf("写入结构模板 %s 失败: %w", rel, err)
		}
		if err := os.WriteFile(dst, []byte(normalizeLF(string(data))), 0o644); err != nil {
			return fmt.Errorf("覆盖结构模板 %s 失败: %w", rel, err)
		}
	}
	if err := writeKernelManifest(targetAi, files); err != nil {
		return fmt.Errorf("写入结构模板清单失败: %w", err)
	}
	for _, rel := range legacy {
		fmt.Printf("[aiw install] 旧版内置文件已转为项目自有（不再由 aiw 覆盖）：%s\n", rel)
	}
	if len(legacy) > 0 {
		fmt.Println("[aiw install] 提示：aiw 仅提供 .ai/ 结构骨架，不内置规范；请按需保留、调整或删除上述文件，团队规范统一在 .ai/rules/ 中维护。")
	}
	return nil
}

// installAiKernelFresh 全新安装 .ai/ 结构骨架并记录 aiw 管理的文件清单。
func installAiKernelFresh(targetAi string) error {
	if err := copyTreeFS(templateFS, templateAiRoot, targetAi); err != nil {
		return err
	}
	files, err := templateKernelFiles()
	if err != nil {
		return err
	}
	return writeKernelManifest(targetAi, files)
}

// runInstall 把 .ai/ 结构骨架装入目标项目并生成适配层。
// update=false 全新安装（目标已有 .ai 时报错）；update=true 升级（只覆盖 aiw 管理的结构模板文件，保留团队文件、memory 与 config.json）。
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
		fmt.Println("[aiw install] 升级完成：aiw 管理的结构模板已更新，团队规则/角色/技能/命令、.ai/hooks/、memory/ 与 config.json 已保留。")
	} else {
		if fileExists(targetAi) {
			return fmt.Errorf("目标项目已存在 .ai/。如需升级请用 --update（保留团队文件、memory 与 config）")
		}
		if err := installAiKernelFresh(targetAi); err != nil {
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
		fmt.Printf("[aiw install] 已安装 .ai/ 结构骨架到 %s（项目名: %s）\n", target, projectName)
	}

	if hooks {
		installHooks(target, report)
	}
	return runSync(target)
}
