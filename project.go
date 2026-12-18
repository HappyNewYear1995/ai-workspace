package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func saveSnapshot(dir string, snap *wsSnapshot) error {
	b, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "workspace.json"), append(b, '\n'), 0o644)
}

func findSnapProject(snap *wsSnapshot, code string) int {
	for i, p := range snap.Projects {
		if p.Code == code || p.Project == code {
			return i
		}
	}
	return -1
}

func findRegistryProject(reg *registry, code string) *regProject {
	return reg.findProject(code)
}

func workspaceUsesHooks(snap *wsSnapshot, dir string) bool {
	if snap.Hooks {
		return true
	}
	for _, p := range snap.Projects {
		for _, r := range p.Repos {
			if fileExists(filepath.Join(dir, r.Name, "scripts", "git-hooks")) {
				return true
			}
		}
	}
	return false
}

func runProjectList(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	snap, err := loadSnapshot(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s 下没有 workspace.json（先执行 aiw init 生成工作区）", abs)
		}
		return err
	}
	reg := refreshFromRegistry(abs, snap)
	fmt.Printf("[aiw project list] 工作区: %s（产品: %s，工程 %d 个）\n", abs, snap.Product, len(snap.Projects))
	for _, p := range snap.Projects {
		var repos []string
		for _, r := range p.Repos {
			name := r.Name
			if r.Version != "" {
				name += "@" + r.Version
			}
			st := "已克隆"
			if !fileExists(filepath.Join(abs, r.Name, ".git")) {
				st = "未克隆"
			}
			if base := formatRepoBaseline(reg, p, r); base != "" {
				st += "，基线 " + base
			}
			repos = append(repos, name+"("+st+")")
		}
		group := p.Group
		if group == "" {
			group = "-"
		}
		ver := p.Version
		if ver == "" {
			ver = "-"
		}
		fmt.Printf("  %-12s %-16s 组:%-12s 版本:%-10s 主线:%-24s 组件: %s\n", p.Code, p.Name, group, ver, formatMainline(reg, p.Mainline), strings.Join(repos, ", "))
	}
	return nil
}

// loadWorkspaceForAdd 读取工作区快照；若目录是刚克隆的 hub 知识库（有 registry.json 但还没有
// workspace.json），则生成初始快照，便于直接 project add 起步。
func loadWorkspaceForAdd(abs string) (*wsSnapshot, error) {
	snap, err := loadSnapshot(abs)
	if err == nil {
		return snap, nil
	}
	if !os.IsNotExist(err) {
		return nil, err
	}
	if fileExists(filepath.Join(abs, "registry.json")) {
		s := &wsSnapshot{GeneratedBy: "AI-WORKSPACE aiw project"}
		if reg, e := loadRegistry(abs); e == nil && reg != nil {
			if reg.Product.Code != "" {
				s.Product = reg.Product.Code
			} else {
				s.Product = reg.Product.Name
			}
		}
		if fileExists(filepath.Join(abs, ".git")) {
			url, _ := gitRaw(abs, "remote", "get-url", "origin")
			branch, _ := gitRaw(abs, "rev-parse", "--abbrev-ref", "HEAD")
			if url != "" {
				s.Hub = &wsHub{Url: url, Branch: branch}
			}
		}
		return s, nil
	}
	return nil, fmt.Errorf("%s 下既没有 workspace.json 也没有 registry.json（hub 工作区根应含其一；新建请先执行 aiw init）", abs)
}

// runProjectAdd 按 hub registry.json 新增或刷新（对账）一个工程：
// 克隆缺失仓库、写指针、装钩子、清理 registry 已移除的仓库条目；保留已有工程的本地记忆与配置。
func runProjectAdd(code, dir string, hooksFlag bool) error {
	if code == "" {
		return fmt.Errorf("用法: aiw project add <project-code> [dir] [--hooks]（省略参数进入交互式）")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	snap, err := loadWorkspaceForAdd(abs)
	if err != nil {
		return err
	}
	reg, err := loadRegistry(abs)
	if err != nil {
		return fmt.Errorf("%s 缺少可用的 registry.json（project add 依赖 hub 注册表）", abs)
	}
	rp := findRegistryProject(reg, code)
	if rp == nil {
		var codes []string
		for _, p := range reg.Projects {
			codes = append(codes, p.Code)
		}
		return fmt.Errorf("registry.json 中没有工程 %q（可用: %s）", code, strings.Join(codes, ", "))
	}
	resolved := resolveProject(wsProject{Project: rp.Code}, reg)
	if resolved.Code == "" {
		resolved.Code = rp.Code
	}
	if resolved.Code == "" || len(resolved.Repos) == 0 {
		return fmt.Errorf("registry 中工程 %q 缺少 code 或 repos", code)
	}
	if len(resolved.AiTools) == 0 {
		resolved.AiTools = snap.AiTools
	}
	if resolved.PreferredModel == "" {
		resolved.PreferredModel = snap.PreferredModel
	}

	idx := findSnapProject(snap, resolved.Code)
	var removedRepos []string
	if idx >= 0 {
		exists := map[string]bool{}
		for _, r := range resolved.Repos {
			exists[r.Name] = true
		}
		for _, r := range snap.Projects[idx].Repos {
			if !exists[r.Name] {
				removedRepos = append(removedRepos, r.Name)
			}
		}
	}

	var report []string
	useHooks := hooksFlag || workspaceUsesHooks(snap, abs)
	fmt.Printf("[aiw project add] 工程 %s（%s）\n", resolved.Name, resolved.Code)
	for _, repo := range resolved.Repos {
		dest := filepath.Join(abs, repo.Name)
		if !cloneRepo(repo, dest, &report) {
			continue
		}
		r := writePointerAgentsMd(dest, repo, resolved)
		prefix := "ok  "
		if !strings.HasPrefix(r, "gen") {
			prefix = "note"
		}
		report = append(report, fmt.Sprintf("%s  %s: 指针 AGENTS.md %s", prefix, repo.Name, r))
		if useHooks {
			installHooks(dest, &report)
		}
	}
	if len(removedRepos) > 0 {
		report = append(report, fmt.Sprintf("note  %s: registry 已移除仓库 %s（快照与 .gitignore 已清理，磁盘目录保留）", resolved.Code, strings.Join(removedRepos, ", ")))
		removeGitignoreLines(filepath.Join(abs, ".gitignore"), removedRepos...)
	}
	upsertSnapshotProject(snap, resolved)
	ignores := []string{".ai-local/", "workspace.json", stagedConfigName}
	for _, r := range resolved.Repos {
		ignores = append(ignores, r.Name)
	}
	ensureGitignore(filepath.Join(abs, ".gitignore"), ignores...)
	if err := updateAiConfigRepos(filepath.Join(abs, ".ai"), snap.Projects); err != nil {
		return fmt.Errorf("更新 .ai/config.json 仓库列表失败: %w", err)
	}
	if err := saveSnapshot(abs, snap); err != nil {
		return err
	}
	if printReport(report) > 0 {
		return fmt.Errorf("有失败项，修复后重跑同一命令即可续做（幂等）")
	}
	if fileExists(filepath.Join(abs, ".ai", "config.json")) {
		if err := runSync(abs); err != nil {
			return err
		}
	}
	fmt.Printf("[aiw project add] 完成：%s 已写入工作区快照（%d 个仓库）。\n", resolved.Code, len(resolved.Repos))
	return nil
}

func runProjectRemove(code, dir string, deleteDirs bool) error {
	if code == "" {
		return fmt.Errorf("用法: aiw project remove <project-code> [dir] [--delete-dirs]")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	snap, err := loadSnapshot(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s 下没有 workspace.json（先执行 aiw init 生成工作区）", abs)
		}
		return err
	}
	idx := findSnapProject(snap, code)
	if idx < 0 {
		return fmt.Errorf("workspace.json 中没有工程 %q", code)
	}
	p := snap.Projects[idx]
	var names []string
	for _, r := range p.Repos {
		names = append(names, r.Name)
	}
	snap.Projects = append(snap.Projects[:idx], snap.Projects[idx+1:]...)
	if err := saveSnapshot(abs, snap); err != nil {
		return err
	}
	if err := updateAiConfigRepos(filepath.Join(abs, ".ai"), snap.Projects); err != nil {
		return fmt.Errorf("更新 .ai/config.json 仓库列表失败: %w", err)
	}
	removeGitignoreLines(filepath.Join(abs, ".gitignore"), names...)
	kept := 0
	for _, r := range p.Repos {
		rd := filepath.Join(abs, r.Name)
		if deleteDirs {
			if fileExists(rd) {
				if err := os.RemoveAll(rd); err != nil {
					fmt.Printf("  fail  %s: 删除目录失败（%v）\n", r.Name, err)
				} else {
					fmt.Printf("  ok    %s: 已删除克隆目录\n", r.Name)
				}
			}
		} else if fileExists(rd) {
			kept++
		}
	}
	fmt.Printf("[aiw project remove] 已从工作区快照移除 %s（仓库: %s）\n", p.Code, strings.Join(names, ", "))
	if !deleteDirs && kept > 0 {
		fmt.Printf("  克隆目录仍保留在磁盘（共 %d 个）；如需同时删除加 --delete-dirs。\n", kept)
	}
	fmt.Println("  提示: registry.json 属于产品组知识库，如永久下架该工程请在 registry.json 删除对应条目并提 PR。")
	if fileExists(filepath.Join(abs, ".ai", "config.json")) {
		if err := runSync(abs); err != nil {
			return err
		}
	}
	return nil
}

// isReleasePackageDir 判断目录是否像 aiw 发布包解压目录/示例配置目录（不是工作区）
func isReleasePackageDir(dir string) bool {
	return fileExists(filepath.Join(dir, "registry.example.json")) || fileExists(filepath.Join(dir, "workspace.hub.example.json"))
}

func hubWorkspaceHint() string {
	return "  registry.json 属于产品组知识库仓库（hub），不会随 aiw 发布包生成：\n" +
		"  - 已有 hub 仓库：克隆后在 hub 根目录重跑本命令，或 aiw project add <工程编码> <hub目录>\n" +
		"  - 还没有 hub 仓库：按 docs/hub-guide.md 创建，把 registry.example.json 复制为 registry.json 填写并提交，再用 aiw init 接入\n" +
		"  - 不需要 hub：用非 hub 的 workspace 配置执行 aiw init（project add/remove 仅用于 hub 工作区）"
}

// pickHubWorkspaceDir 交互式确定 hub 工作区目录：当前目录符合则回车即用；
// 当前目录不是工作区（如刚解压的发布包目录）时列出子目录候选，并允许输入路径重试/留空中止
func pickHubWorkspaceDir(p *prompter, marker, cmd string) (string, error) {
	cwd, err := filepath.Abs(".")
	if err != nil {
		return "", err
	}
	has := func(dir string) bool { return fileExists(filepath.Join(dir, marker)) }
	var cands []string
	def := "."
	if !has(cwd) {
		fmt.Printf("当前目录 %s 不是 hub 工作区（缺少 %s）。\n", cwd, marker)
		if marker == "registry.json" && isReleasePackageDir(cwd) {
			fmt.Println("提示：发布包解压目录只是 aiw 工具目录，不是工作区。")
			fmt.Println(hubWorkspaceHint())
		}
		if entries, e := os.ReadDir(cwd); e == nil {
			for _, ent := range entries {
				if ent.IsDir() && !strings.HasPrefix(ent.Name(), ".") && has(filepath.Join(cwd, ent.Name())) {
					cands = append(cands, ent.Name())
				}
			}
		}
		def = ""
		if len(cands) > 0 {
			fmt.Println("发现以下子目录可作为 hub 工作区：")
			for i, c := range cands {
				fmt.Printf("  %d) %s\n", i+1, c)
			}
			def = "1"
		}
	}
	for {
		q := "hub 工作区目录（含 " + marker + "，回车=当前目录）"
		if def != "." {
			q = "hub 工作区目录（含 " + marker + "，序号或路径，留空=中止）"
		}
		ans, err := p.ask(q, def)
		if err != nil {
			return "", err
		}
		if ans == "" {
			if marker == "registry.json" {
				return "", fmt.Errorf("未找到 hub 工作区（%s 缺少 %s）。\n%s", cwd, marker, hubWorkspaceHint())
			}
			return "", fmt.Errorf("未找到工作区（%s 缺少 %s）。\n  发布包解压目录本身不是工作区；请进入已初始化的 hub 工作区重跑，或先执行 aiw init", cwd, marker)
		}
		pick := ans
		if n, e := strconv.Atoi(ans); e == nil && n >= 1 && n <= len(cands) {
			pick = cands[n-1]
		}
		abs, err := filepath.Abs(pick)
		if err == nil && has(abs) {
			return abs, nil
		}
		if err == nil {
			fmt.Printf("  无效：%s 缺少 %s，请重试。\n", abs, marker)
			if marker == "registry.json" && isReleasePackageDir(abs) {
				fmt.Println("  提示：这是发布包解压目录，不是 hub 工作区；registry.json 需在产品组知识库仓库（hub）中创建/填写并克隆后使用，留空可中止。")
			} else if marker == "registry.json" {
				if st, e := os.Stat(abs); e == nil && st.IsDir() {
					fmt.Printf("  提示：%s 不是 hub 工作区（缺少 registry.json）。\n", abs)
					fmt.Println("  - 要把它当 hub 工作区：在该目录执行 aiw install . --hooks --project-name <产品名>，再把 registry.example.json 复制为 registry.json 按实际填写")
					fmt.Println("  - 不需要 hub：留空中止，改用 aiw init（hub 地址直接回车）配置普通工作区")
				}
			}
		}
	}
}

// interactiveProjectAdd 交互式新增工程：选定工作区目录（默认当前目录）与 registry 中的工程编码
func interactiveProjectAdd(dir string) error {
	p := &prompter{sc: bufio.NewScanner(os.Stdin)}
	if dir == "" {
		d, err := pickHubWorkspaceDir(p, "registry.json", "add")
		if err != nil {
			return err
		}
		dir = d
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	reg, err := loadRegistry(abs)
	if err != nil {
		return fmt.Errorf("%s 缺少可用的 registry.json（project add 依赖 hub 注册表；新建工作区请先 aiw init）", abs)
	}
	if len(reg.Projects) == 0 {
		return fmt.Errorf("%s/registry.json 中没有任何工程", abs)
	}
	snap, _ := loadSnapshot(abs)
	fmt.Printf("== 新增工程到 hub 工作区: %s ==\n", abs)
	fmt.Println("registry 中可用工程：")
	for _, rp := range reg.Projects {
		mark := ""
		if snap != nil && findSnapProject(snap, rp.Code) >= 0 {
			mark = "（已在工作区，再选=对账刷新）"
		}
		name := rp.Name
		if name == "" {
			name = "-"
		}
		fmt.Printf("  %-16s %s%s\n", rp.Code, name, mark)
	}
	code, err := p.mustAsk("要添加的工程编码", func(v string) bool { return findRegistryProject(reg, v) != nil })
	if err != nil {
		return err
	}
	return runProjectAdd(code, abs, false)
}

// interactiveProjectRemove 交互式移除工程：从快照中选工程，并确认是否同时删除克隆目录
func interactiveProjectRemove(dir string) error {
	p := &prompter{sc: bufio.NewScanner(os.Stdin)}
	if dir == "" {
		d, err := pickHubWorkspaceDir(p, "workspace.json", "remove")
		if err != nil {
			return err
		}
		dir = d
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	snap, err := loadSnapshot(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s 下没有 workspace.json（先执行 aiw init 生成 hub 工作区）", abs)
		}
		return err
	}
	if len(snap.Projects) == 0 {
		fmt.Println("工作区当前没有任何工程，无需移除。")
		return nil
	}
	fmt.Printf("== 移除 hub 工作区中的工程: %s ==\n当前工程：\n", abs)
	for i, pr := range snap.Projects {
		var repos []string
		for _, r := range pr.Repos {
			repos = append(repos, r.Name)
		}
		fmt.Printf("  %d) %-16s %s  仓库: %s\n", i+1, pr.Code, pr.Name, strings.Join(repos, ", "))
	}
	pick, err := p.mustAsk("要移除的工程（编码或序号）", func(v string) bool {
		if findSnapProject(snap, v) >= 0 {
			return true
		}
		var n int
		if _, e := fmt.Sscanf(v, "%d", &n); e == nil && n >= 1 && n <= len(snap.Projects) {
			return true
		}
		return false
	})
	if err != nil {
		return err
	}
	code := pick
	var n int
	if _, e := fmt.Sscanf(pick, "%d", &n); e == nil && n >= 1 && n <= len(snap.Projects) {
		code = snap.Projects[n-1].Code
	}
	ans, err := p.ask("同时删除克隆目录？(y/N，默认仅从快照移除、保留磁盘目录)", "n")
	if err != nil {
		return err
	}
	return runProjectRemove(code, abs, strings.ToLower(ans) == "y")
}

func runProjectCmd(args []string) error {
	const usage = "用法: aiw project list [dir] | aiw project add [<project-code>|dir] [dir] [--hooks] | aiw project remove [<project-code>|dir] [dir] [--delete-dirs]（add/remove 省略工程编码进入交互式）"
	if len(args) == 0 {
		return fmt.Errorf("%s", usage)
	}
	sub := args[0]
	var hooksFlag, deleteDirs bool
	var pos []string
	for _, a := range args[1:] {
		switch a {
		case "--hooks":
			hooksFlag = true
		case "--delete-dirs":
			deleteDirs = true
		default:
			if strings.HasPrefix(a, "-") {
				return fmt.Errorf("未知参数: %s", a)
			}
			pos = append(pos, a)
		}
	}
	dir := "."
	switch sub {
	case "list":
		if len(pos) > 1 {
			return fmt.Errorf("%s", usage)
		}
		if len(pos) == 1 {
			dir = pos[0]
		}
		return runProjectList(dir)
	case "add":
		if len(pos) > 2 {
			return fmt.Errorf("%s", usage)
		}
		if len(pos) == 0 {
			return interactiveProjectAdd("")
		}
		if len(pos) == 1 {
			// 单参数：若是工作区目录（含 workspace.json 或 registry.json）则交互选工程，否则按工程编码
			cand := pos[0]
			if fileExists(cand) && (fileExists(filepath.Join(cand, "workspace.json")) || fileExists(filepath.Join(cand, "registry.json"))) {
				return interactiveProjectAdd(cand)
			}
			return runProjectAdd(cand, ".", hooksFlag)
		}
		return runProjectAdd(pos[0], pos[1], hooksFlag)
	case "remove":
		if len(pos) > 2 {
			return fmt.Errorf("%s", usage)
		}
		if len(pos) == 0 {
			return interactiveProjectRemove("")
		}
		if len(pos) == 1 {
			cand := pos[0]
			if fileExists(cand) && fileExists(filepath.Join(cand, "workspace.json")) {
				return interactiveProjectRemove(cand)
			}
			return runProjectRemove(cand, ".", deleteDirs)
		}
		return runProjectRemove(pos[0], pos[1], deleteDirs)
	default:
		return fmt.Errorf("未知子命令: %s（支持 list / add / remove）", sub)
	}
}
