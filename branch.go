package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// wsSnapshot 是 hub 工作区根 workspace.json 的结构（机器本地，不入 hub 仓库）
type wsSnapshot struct {
	GeneratedBy    string      `json:"generatedBy,omitempty"`
	Product        string      `json:"product,omitempty"`
	Hub            *wsHub      `json:"hub,omitempty"`
	Hooks          bool        `json:"hooks,omitempty"`
	AiTools        []string    `json:"aiTools,omitempty"`
	PreferredModel string      `json:"preferredModel,omitempty"`
	Projects       []wsProject `json:"projects,omitempty"`
}

func loadSnapshot(dir string) (*wsSnapshot, error) {
	b, err := os.ReadFile(filepath.Join(dir, "workspace.json"))
	if err != nil {
		return nil, err
	}
	var s wsSnapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("解析 workspace.json 失败: %w", err)
	}
	return &s, nil
}

func gitRaw(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func repoBranchOf(p wsProject, repo wsRepo) string {
	if repo.Branch != "" {
		return repo.Branch
	}
	return p.Branch
}

// effectiveBaseBranch 解析组件有效的产品基线分支：
// components[].baseline.branch > mainline(baseline.line 或 project.mainline).branch
func effectiveBaseBranch(reg *registry, p wsProject, r wsRepo) (string, string) {
	if r.Baseline != nil && r.Baseline.Branch != "" {
		return r.Baseline.Branch, ""
	}
	line := p.Mainline
	if r.Baseline != nil && r.Baseline.Line != "" {
		line = r.Baseline.Line
	}
	if line == "" {
		return "", "registry 未定义主线或 baseline 分支"
	}
	if reg == nil {
		return "", "缺少 registry.json，无法解析主线分支"
	}
	ml := reg.mainlineByLine(line)
	if ml == nil {
		return "", fmt.Sprintf("registry 未定义主线 %q", line)
	}
	if ml.Branch == "" {
		return "", fmt.Sprintf("主线 %q 缺少 branch", line)
	}
	return ml.Branch, ""
}

// formatMainline 格式化主线版本线（line(version@branch)）
func formatMainline(reg *registry, line string) string {
	if line == "" {
		return "-"
	}
	ml := reg.mainlineByLine(line)
	if ml == nil {
		return line
	}
	var parts []string
	if ml.Version != "" && ml.Version != line {
		parts = append(parts, ml.Version)
	}
	if ml.Branch != "" {
		parts = append(parts, ml.Branch)
	}
	if len(parts) > 0 {
		return line + "(" + strings.Join(parts, "@") + ")"
	}
	return line
}

// formatRepoBaseline 格式化组件基线（branch(version)@commit），无则返回空串
func formatRepoBaseline(reg *registry, p wsProject, r wsRepo) string {
	branch, _ := effectiveBaseBranch(reg, p, r)
	version, commit := "", ""
	if r.Baseline != nil {
		version, commit = r.Baseline.Version, r.Baseline.Commit
	}
	head := branch
	if version != "" {
		if head != "" {
			head += "(" + version + ")"
		} else {
			head = version
		}
	}
	switch {
	case head != "" && commit != "":
		return head + "@" + commit
	case head != "":
		return head
	default:
		return commit
	}
}

type branchRow struct {
	project string
	repo    string
	dir     string
	current string
	baseRef string
	target  string
	behind  int
	problem string
}

// refreshFromRegistry 用 hub 根最新的 registry.json 刷新版本/基线/分支（hub pull 后无需重跑 init），
// 返回加载的注册表供解析主线分支。
func refreshFromRegistry(dir string, snap *wsSnapshot) *registry {
	reg, err := loadRegistry(dir)
	if err != nil || reg == nil {
		return nil
	}
	for i := range snap.Projects {
		p := &snap.Projects[i]
		key := p.Project
		if key == "" {
			key = p.Code
		}
		rp := reg.findProject(key)
		if rp == nil && p.Code != "" {
			rp = reg.findProject(p.Code)
		}
		if rp == nil {
			continue
		}
		p.Version = rp.Version
		p.Mainline = rp.Mainline
		p.Branch = rp.Branch
		if len(rp.Components) > 0 {
			byName := map[string]wsRepo{}
			for _, r := range rp.Components {
				byName[r.Name] = r
			}
			for j := range p.Repos {
				if nr, ok := byName[p.Repos[j].Name]; ok {
					if nr.Branch != "" {
						p.Repos[j].Branch = nr.Branch
					} else {
						p.Repos[j].Branch = p.Branch
					}
					p.Repos[j].Version = nr.Version
					p.Repos[j].Baseline = nr.Baseline
				}
			}
		}
	}
	return reg
}

func collectBranchRows(dir string, fetch bool) ([]branchRow, error) {
	snap, err := loadSnapshot(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%s 下没有 workspace.json（先执行 aiw init 生成 hub 工作区）", dir)
		}
		return nil, err
	}
	if len(snap.Projects) == 0 {
		return nil, fmt.Errorf("workspace.json 中没有注册表项目信息（branch 命令用于 hub 工作区）")
	}
	reg := refreshFromRegistry(dir, snap)
	var rows []branchRow
	for _, p := range snap.Projects {
		for _, repo := range p.Repos {
			baseBranch, baseProblem := effectiveBaseBranch(reg, p, repo)
			row := branchRow{project: p.Code, repo: repo.Name, dir: filepath.Join(dir, repo.Name)}
			row.target = repoBranchOf(p, repo)
			if row.target == "" {
				row.problem = "registry 未定义项目分支（projects[].branch / components[].branch）"
				rows = append(rows, row)
				continue
			}
			if !fileExists(row.dir) {
				row.problem = "未克隆"
				rows = append(rows, row)
				continue
			}
			if fetch {
				cmd := exec.Command("git", "fetch", "origin", "--quiet")
				cmd.Dir = row.dir
				_ = cmd.Run()
			}
			cur, err := gitRaw(row.dir, "rev-parse", "--abbrev-ref", "HEAD")
			if err != nil {
				row.problem = "无法读取当前分支"
				rows = append(rows, row)
				continue
			}
			row.current = cur
			if baseBranch == "" {
				if baseProblem == "" {
					baseProblem = "registry 未定义有效基线分支"
				}
				row.problem = baseProblem
				rows = append(rows, row)
				continue
			}
			baseRef := "origin/" + baseBranch
			if _, err := gitRaw(row.dir, "rev-parse", "--verify", "--quiet", baseRef); err != nil {
				baseRef = baseBranch
				if _, err2 := gitRaw(row.dir, "rev-parse", "--verify", "--quiet", baseRef); err2 != nil {
					row.problem = "缺少基准引用 " + baseBranch
					rows = append(rows, row)
					continue
				}
			}
			row.baseRef = baseRef
			cnt, err := gitRaw(row.dir, "rev-list", "--count", "HEAD.."+baseRef)
			if err != nil {
				row.problem = "无法计算落后提交数"
				rows = append(rows, row)
				continue
			}
			fmt.Sscanf(cnt, "%d", &row.behind)
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func runBranchStatus(dir string, fetch bool) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	rows, err := collectBranchRows(abs, fetch)
	if err != nil {
		return err
	}
	fmt.Printf("[aiw branch status] 工作区: %s\n", abs)
	lagging := 0
	problem := 0
	for _, r := range rows {
		name := r.project + "/" + r.repo
		switch {
		case r.problem != "":
			fmt.Printf("  %-30s %s\n", name, r.problem)
			problem++
		case r.behind == 0:
			fmt.Printf("  %-30s 分支 %-14s 已同步（基准 %s）\n", name, r.current, r.baseRef)
		default:
			fmt.Printf("  %-30s 分支 %-14s 落后 %d 个提交（基准 %s）\n", name, r.current, r.behind, r.baseRef)
			lagging++
		}
	}
	if lagging > 0 {
		fmt.Printf("\n共 %d 个仓库落后于产品基线，运行 aiw branch sync 查看合并步骤（--apply 自动执行）。\n", lagging)
	} else if problem > 0 {
		fmt.Printf("\n共 %d 个仓库无法判定基线（见上），检查 registry 基线分支/仓库克隆状态。\n", problem)
	} else {
		fmt.Println("\n全部仓库与产品基线同步。")
	}
	return nil
}

func runBranchSync(dir string, apply bool) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	rows, err := collectBranchRows(abs, apply)
	if err != nil {
		return err
	}
	fmt.Printf("[aiw branch sync] 工作区: %s\n", abs)
	lagging := 0
	for _, r := range rows {
		name := r.project + "/" + r.repo
		if r.problem != "" {
			fmt.Printf("  %-30s 跳过：%s\n", name, r.problem)
			continue
		}
		if r.behind == 0 {
			continue
		}
		lagging++
		target := r.target
		fmt.Printf("\n%s：落后 %d 个提交（基准 %s）\n", name, r.behind, r.baseRef)
		fmt.Printf("  步骤: cd %s && git fetch origin && git checkout %s && git merge --no-edit %s\n", r.dir, target, r.baseRef)
		if !apply {
			continue
		}
		steps := [][]string{
			{"fetch", "origin"},
			{"checkout", target},
			{"merge", "--no-edit", r.baseRef},
		}
		failed := false
		for _, s := range steps {
			cmd := exec.Command("git", s...)
			cmd.Dir = r.dir
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			if err := cmd.Run(); err != nil {
				if s[0] == "merge" {
					fmt.Printf("  冲突/失败：请在 %s 手动解决冲突并提交，或 git merge --abort 放弃本次合并。\n", r.dir)
				} else {
					fmt.Printf("  步骤 git %s 失败，已停止该仓库。\n", strings.Join(s, " "))
				}
				failed = true
				break
			}
		}
		if !failed {
			baseSha, _ := gitRaw(r.dir, "rev-parse", "--short", r.baseRef)
			headSha, _ := gitRaw(r.dir, "rev-parse", "--short", "HEAD")
			fmt.Printf("  已合并到 %s（HEAD=%s，产品基线 %s=%s）。请将 registry.json 中工程 %q 的 components[%q].baseline.commit 更新为 %s（主线版本有变化时同步更新 baseline.version）并提 PR。\n", target, headSha, r.baseRef, baseSha, r.project, r.repo, baseSha)
		}
	}
	if lagging == 0 {
		for _, r := range rows {
			if r.problem != "" {
				fmt.Println("  存在无法判定基线的仓库（见 aiw branch status），未执行同步。")
				return nil
			}
		}
		fmt.Println("  全部仓库与产品基线同步，无需合并。")
	} else if !apply {
		fmt.Println("\n以上为建议步骤；加 --apply 将自动执行 fetch/checkout/merge（需干净工作区）。")
	}
	return nil
}

func runBranchCmd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("用法: aiw branch status [dir] [--fetch] | aiw branch sync [dir] [--apply]")
	}
	sub := args[0]
	var apply, fetch bool
	var dir string
	for _, a := range args[1:] {
		switch a {
		case "--apply":
			apply = true
		case "--fetch":
			fetch = true
		case "--all":
			// 兼容别名
		default:
			if strings.HasPrefix(a, "-") {
				return fmt.Errorf("未知参数: %s", a)
			}
			if dir == "" {
				dir = a
			}
		}
	}
	if dir == "" {
		dir = "."
	}
	switch sub {
	case "status":
		return runBranchStatus(dir, fetch)
	case "sync":
		return runBranchSync(dir, apply)
	default:
		return fmt.Errorf("未知子命令: %s（支持 status / sync）", sub)
	}
}

func runHubCmd(args []string) error {
	if len(args) == 0 || args[0] != "pull" {
		return fmt.Errorf("用法: aiw hub pull [dir]")
	}
	dir := "."
	if len(args) > 1 {
		dir = args[1]
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if !fileExists(filepath.Join(abs, ".git")) {
		return fmt.Errorf("%s 不是 git 仓库（hub 工作区根目录才是产品组知识库仓库）", abs)
	}
	cmd := exec.Command("git", "pull", "--ff-only")
	cmd.Dir = abs
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("hub 拉取失败（可能存在本地未提交改动或分支分叉，请手动 git pull 处理）")
	}
	fmt.Println("[aiw hub] 知识库已更新；如需刷新适配层请运行 aiw sync")
	return nil
}
