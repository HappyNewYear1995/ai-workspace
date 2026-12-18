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
	if p.Project != "" {
		return "proj/" + p.Project
	}
	if p.Code != "" {
		return "proj/" + p.Code
	}
	return ""
}

func baseBranchOf(p wsProject) string {
	if p.Base != nil {
		return p.Base.Branch
	}
	return ""
}

type branchRow struct {
	project  string
	repo     string
	dir      string
	current  string
	baseRef  string
	target   string
	behind   int
	problem  string
}

// refreshFromRegistry 用 hub 根最新的 registry.json 刷新基线/分支（hub pull 后无需重跑 init）
func refreshFromRegistry(dir string, snap *wsSnapshot) {
	reg, err := loadRegistry(dir)
	if err != nil || reg == nil {
		return
	}
	for i := range snap.Projects {
		p := &snap.Projects[i]
		key := p.Project
		if key == "" {
			key = p.Code
		}
		for _, rp := range reg.Projects {
			if rp.Code != key && rp.Project != key {
				continue
			}
			if rp.Base != nil {
				p.Base = rp.Base
			}
			if len(rp.Repos) > 0 {
				byName := map[string]wsRepo{}
				for _, r := range rp.Repos {
					byName[r.Name] = r
				}
				for j := range p.Repos {
					if nr, ok := byName[p.Repos[j].Name]; ok && nr.Branch != "" {
						p.Repos[j].Branch = nr.Branch
					}
				}
			}
			break
		}
	}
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
	refreshFromRegistry(dir, snap)
	var rows []branchRow
	for _, p := range snap.Projects {
		baseBranch := baseBranchOf(p)
		for _, repo := range p.Repos {
			row := branchRow{project: p.Code, repo: repo.Name, dir: filepath.Join(dir, repo.Name)}
			row.target = repoBranchOf(p, repo)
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
				row.problem = "registry 未定义 base 分支"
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
		if target == "" {
			target = r.current
		}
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
			sha, _ := gitRaw(r.dir, "rev-parse", "--short", "HEAD")
			fmt.Printf("  已合并到 %s（HEAD=%s）。建议将 registry.json 中该工程的 base.commit 更新为 %s 并提 PR。\n", target, sha, sha)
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
