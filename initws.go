package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type wsRepo struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Url    string `json:"url"`
	Branch string `json:"branch,omitempty"`
}

type wsBase struct {
	Version string `json:"version,omitempty"`
	Branch  string `json:"branch,omitempty"`
	Commit  string `json:"commit,omitempty"`
}

type wsHub struct {
	Url    string `json:"url"`
	Branch string `json:"branch,omitempty"`
	Name   string `json:"name,omitempty"`
}

type wsProject struct {
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Description    string   `json:"description,omitempty"`
	Project        string   `json:"project,omitempty"` // 注册表 registry.json 中的引用
	Group          string   `json:"group,omitempty"`   // 交付组
	Base           *wsBase  `json:"base,omitempty"`    // 产品分支基线
	Repos          []wsRepo `json:"repos"`
	AiTools        []string `json:"aiTools,omitempty"`
	PreferredModel string   `json:"preferredModel,omitempty"`
	Layout         string   `json:"layout,omitempty"`
}

type wsConfig struct {
	Comment        string      `json:"$comment,omitempty"`
	Root           string      `json:"root,omitempty"`
	Hooks          bool        `json:"hooks,omitempty"`
	AiTools        []string    `json:"aiTools,omitempty"`
	PreferredModel string      `json:"preferredModel,omitempty"`
	Layout         string      `json:"layout,omitempty"`
	Hub            *wsHub      `json:"hub,omitempty"`
	Projects       []wsProject `json:"projects"`
}

// ---------- 产品/项目/版本关联注册表（位于产品组知识库仓库 registry.json） ----------

type regBranch struct {
	Version string `json:"version"`
	Branch  string `json:"branch"`
	Stage   string `json:"stage,omitempty"`
}

type regGroup struct {
	Code string `json:"code"`
	Name string `json:"name,omitempty"`
}

type registry struct {
	Comment          string      `json:"$comment,omitempty"`
	Product          string      `json:"product"`
	Name             string      `json:"name"`
	Description      string      `json:"description,omitempty"`
	ProductRepo      string      `json:"productRepo,omitempty"`
	BranchConvention string      `json:"branchConvention,omitempty"`
	Branches         []regBranch `json:"branches,omitempty"`
	Groups           []regGroup  `json:"groups,omitempty"`
	Projects         []wsProject `json:"projects"`
}

func loadRegistry(hubDir string) (*registry, error) {
	b, err := os.ReadFile(filepath.Join(hubDir, "registry.json"))
	if err != nil {
		return nil, err
	}
	var r registry
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("解析 registry.json 失败: %w", err)
	}
	return &r, nil
}

// resolveProject 合并本地 spec 与注册表条目：本地非空字段优先，其余取自 registry
func resolveProject(spec wsProject, reg *registry) wsProject {
	out := spec
	if reg != nil {
		key := spec.Project
		if key == "" {
			key = spec.Code
		}
		for _, rp := range reg.Projects {
			if rp.Code != key && rp.Project != key {
				continue
			}
			if out.Code == "" {
				out.Code = rp.Code
			}
			if out.Name == "" {
				out.Name = rp.Name
			}
			if out.Description == "" {
				out.Description = rp.Description
			}
			if out.Group == "" {
				out.Group = rp.Group
			}
			if out.Base == nil {
				out.Base = rp.Base
			}
			if len(out.Repos) == 0 {
				out.Repos = rp.Repos
			}
			if len(out.AiTools) == 0 {
				out.AiTools = rp.AiTools
			}
			if out.PreferredModel == "" {
				out.PreferredModel = rp.PreferredModel
			}
			break
		}
	}
	if out.Code == "" {
		out.Code = out.Project
	}
	if out.Name == "" {
		out.Name = out.Code
	}
	return out
}

// toolAdapters 把 AI 工具选择映射为 adapters 开关
var toolAdapters = map[string]string{
	"qoder": "agents", "codex": "agents", "generic": "agents",
	"claude": "claude", "cursor": "cursor", "copilot": "copilot",
}

func deriveAdapters(aiTools []string) aiAdapters {
	if len(aiTools) == 0 {
		t := true
		return aiAdapters{Agents: &t, Claude: true, Cursor: true, Copilot: true}
	}
	f := false
	a := aiAdapters{Agents: &f}
	for _, t := range aiTools {
		switch toolAdapters[t] {
		case "agents":
			tr := true
			a.Agents = &tr
		case "claude":
			a.Claude = true
		case "cursor":
			a.Cursor = true
		case "copilot":
			a.Copilot = true
		}
	}
	return a
}

type initOpts struct {
	root           string
	hooks          bool
	aiTools        []string
	preferredModel string
	layout         string
}

func cloneRepo(repo wsRepo, dest string, report *[]string) bool {
	if fileExists(dest) && !dirEmpty(dest) {
		if fileExists(filepath.Join(dest, ".git")) {
			*report = append(*report, fmt.Sprintf("skip  %s（目录已存在且是 git 仓库，跳过克隆）", repo.Name))
			return true
		}
		*report = append(*report, fmt.Sprintf("fail  %s（目录已存在但不是 git 仓库，请手动处理）", repo.Name))
		return false
	}
	args := []string{"clone"}
	if repo.Branch != "" {
		args = append(args, "-b", repo.Branch)
	}
	args = append(args, repo.Url, dest)
	fmt.Printf("[clone] %s → %s\n", repo.Url, dest)
	cmd := exec.Command("git", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err == nil {
		*report = append(*report, fmt.Sprintf("ok    %s（克隆成功）", repo.Name))
		return true
	}
	*report = append(*report, fmt.Sprintf("fail  %s（克隆失败，检查地址/分支/凭据后重跑本命令即可续做）", repo.Name))
	return false
}

func writePointerAgentsMd(repoDir string, repo wsRepo, project wsProject) string {
	file := filepath.Join(repoDir, "AGENTS.md")
	if fileExists(file) && !isGeneratedFile(file) {
		return "skip（已有 AGENTS.md，未覆盖）"
	}
	content := fmt.Sprintf(`<!-- GENERATED by aiw init — 请勿手改 -->

# AGENTS.md

本仓库是 **%s（%s）** 工作区的子工程（类型：%s）。

团队规范、Agent 角色、Skill 工作流与共享记忆位于工作区根目录 `+"`../.ai/`"+`：

1. 会话启动先读 `+"`../.ai/AGENTS.md`"+`，遵循其中的启动流程、三层知识结构与规范优先级；
2. 编码/提交/评审/安全规范见 `+"`../.ai/rules/`"+`；
3. 排查问题前先检索 `+"`../.ai/memory/`"+`（产品级）与 `+"`../.ai-local/memory/`"+`（项目级，如有）；
   解决新坑后写回：产品级（多项目通用）→ `+"`../.ai/memory/`"+`，仅本工作区适用 → `+"`../.ai-local/memory/`"+`，并更新对应 MEMORY.md 索引。

**独立克隆本仓库时（`+"`../.ai`"+` 不存在）**：从团队 AI-WORKSPACE 获取 aiw 二进制（dist/ 目录），执行
`+"`aiw install <本仓库路径>`"+` 在仓库内安装完整规范。
`, project.Name, project.Code, repo.Type)
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		return "fail（写入失败）"
	}
	return "gen"
}

func patchAiConfig(aiDir string, project wsProject, aiTools []string, preferredModel string) error {
	cfg, err := readAiConfig(aiDir)
	if err != nil {
		return err
	}
	cfg.Project.Name = project.Code
	desc := project.Description
	if desc == "" {
		desc = project.Name
	}
	cfg.Project.Description = desc
	cfg.Project.AiTools = aiTools
	cfg.Project.PreferredModel = preferredModel
	cfg.Adapters = deriveAdapters(aiTools)
	cfg.Repos = nil
	if len(project.Repos) > 1 {
		for _, r := range project.Repos {
			cfg.Repos = append(cfg.Repos, aiRepoRef{Name: r.Name, Type: r.Type, Branch: r.Branch})
		}
	}
	return writeAiConfig(aiDir, cfg)
}

func initProject(project wsProject, opts initOpts) []string {
	var report []string
	aiTools := project.AiTools
	if len(aiTools) == 0 {
		aiTools = opts.aiTools
	}
	preferredModel := project.PreferredModel
	if preferredModel == "" {
		preferredModel = opts.preferredModel
	}
	if project.Code == "" || len(project.Repos) == 0 {
		name := project.Code
		if name == "" {
			name = "(未命名)"
		}
		return []string{fmt.Sprintf("fail  %s: 缺少工程编码或仓库列表", name)}
	}

	layout := project.Layout
	if layout == "" {
		layout = opts.layout
	}
	if layout == "" {
		layout = "auto"
	}
	effective := layout
	if layout == "auto" {
		effective = "workspace"
		if len(project.Repos) == 1 {
			effective = "in-repo"
		}
	}
	projectDir := filepath.Join(opts.root, project.Code)
	os.MkdirAll(projectDir, 0o755)
	fmt.Printf("\n== 工程 %s（%s） 布局: %s ==\n", project.Name, project.Code, effective)

	if effective == "in-repo" {
		// 单工程：仓库即项目目录，.ai/ 完整安装进仓库（随仓库提交）
		repo := project.Repos[0]
		ok := cloneRepo(repo, projectDir, &report)
		if !ok && !fileExists(filepath.Join(projectDir, ".git")) {
			return report
		}
		hasAi := fileExists(filepath.Join(projectDir, ".ai"))
		if err := runInstall(projectDir, hasAi, opts.hooks, project.Code, &report); err != nil {
			report = append(report, fmt.Sprintf("fail  %s: %v", project.Code, err))
			return report
		}
		if err := patchAiConfig(filepath.Join(projectDir, ".ai"), project, aiTools, preferredModel); err != nil {
			report = append(report, fmt.Sprintf("fail  %s: 写入配置失败（%v）", project.Code, err))
			return report
		}
		if err := runSync(projectDir); err != nil {
			report = append(report, fmt.Sprintf("fail  %s: %v", project.Code, err))
			return report
		}
		mode := "全新安装"
		if hasAi {
			mode = "升级模式，memory 已保留"
		}
		report = append(report, fmt.Sprintf("ok    %s: .ai/ 内核与适配层已安装到仓库内（%s）", project.Code, mode))
		return report
	}

	// workspace 布局：项目根放完整 .ai/，子仓库放指针 AGENTS.md
	snapshot := map[string]any{
		"generatedBy":    "AI-WORKSPACE aiw init",
		"project":        project,
		"aiTools":        aiTools,
		"preferredModel": preferredModel,
		"layout":         effective,
	}
	if b, err := json.MarshalIndent(snapshot, "", "  "); err == nil {
		os.WriteFile(filepath.Join(projectDir, "workspace.json"), append(b, '\n'), 0o644)
	}
	targetAi := filepath.Join(projectDir, ".ai")
	upgrade := fileExists(filepath.Join(targetAi, "config.json"))
	if upgrade {
		if err := overwriteAiKernel(targetAi); err != nil {
			return append(report, fmt.Sprintf("fail  %s: 升级 .ai/ 内核失败（%v）", project.Code, err))
		}
	} else if err := copyTreeFS(templateFS, templateAiRoot, targetAi); err != nil {
		return append(report, fmt.Sprintf("fail  %s: 安装 .ai/ 失败（%v）", project.Code, err))
	}
	if err := patchAiConfig(targetAi, project, aiTools, preferredModel); err != nil {
		return append(report, fmt.Sprintf("fail  %s: 写入配置失败（%v）", project.Code, err))
	}
	if err := runSync(projectDir); err != nil {
		return append(report, fmt.Sprintf("fail  %s: %v", project.Code, err))
	}
	if upgrade {
		report = append(report, fmt.Sprintf("ok    %s: 工作区级 .ai/ 已升级（memory 保留）并重新生成适配层", project.Code))
	} else {
		report = append(report, fmt.Sprintf("ok    %s: 工作区级 .ai/ 与适配层已生成", project.Code))
	}

	for _, repo := range project.Repos {
		dest := filepath.Join(projectDir, repo.Name)
		if !cloneRepo(repo, dest, &report) {
			continue
		}
		r := writePointerAgentsMd(dest, repo, project)
		prefix := "ok  "
		if !strings.HasPrefix(r, "gen") {
			prefix = "note"
		}
		report = append(report, fmt.Sprintf("%s  %s: 指针 AGENTS.md %s", prefix, repo.Name, r))
		if opts.hooks {
			installHooks(dest, &report)
		}
	}
	return report
}

// ensureGitignore 把缺失的忽略项追加进 .gitignore（已存在则不动）
func ensureGitignore(path string, lines ...string) {
	existing := ""
	if b, err := os.ReadFile(path); err == nil {
		existing = string(b)
	}
	content := existing
	changed := false
	for _, l := range lines {
		if l == "" {
			continue
		}
		found := false
		for _, e := range strings.Split(existing, "\n") {
			if strings.TrimSpace(e) == l {
				found = true
				break
			}
		}
		if !found {
			if content != "" && !strings.HasSuffix(content, "\n") {
				content += "\n"
			}
			content += l + "\n"
			changed = true
		}
	}
	if changed {
		os.WriteFile(path, []byte(content), 0o644)
	}
}

func removeGitignoreLines(path string, lines ...string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	drop := map[string]bool{}
	for _, l := range lines {
		if l != "" {
			drop[l] = true
		}
	}
	var kept []string
	changed := false
	for _, e := range strings.Split(string(b), "\n") {
		if drop[strings.TrimSpace(e)] {
			changed = true
			continue
		}
		kept = append(kept, e)
	}
	if changed {
		os.WriteFile(path, []byte(strings.Join(kept, "\n")), 0o644)
	}
}

func upsertSnapshotProject(snap *wsSnapshot, p wsProject) {
	for i := range snap.Projects {
		if snap.Projects[i].Code == p.Code {
			snap.Projects[i] = p
			return
		}
	}
	snap.Projects = append(snap.Projects, p)
}

// runInitWithHub：产品组知识库（hub）模式。
// 工作区根目录 = 产品组仓库克隆（含产品层 .ai/、registry.json、docs/），子仓库克隆于其下。
func runInitWithHub(cfg wsConfig, root string, hooksFlag bool) error {
	hub := cfg.Hub
	hubName := hub.Name
	if hubName == "" {
		hubName = strings.TrimSuffix(filepath.Base(strings.TrimSuffix(hub.Url, "/")), ".git")
	}
	hubDir := filepath.Join(root, hubName)
	var report []string
	hooks := hooksFlag || cfg.Hooks

	fmt.Printf("\n== 产品组知识库（hub）: %s ==\n", hubName)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	if !fileExists(filepath.Join(hubDir, ".git")) {
		if fileExists(hubDir) && !dirEmpty(hubDir) {
			report = append(report, fmt.Sprintf("fail  %s: 目录已存在但不是 git 仓库，请手动处理", hubName))
			printReport(report)
			return fmt.Errorf("hub 初始化失败")
		}
		args := []string{"clone"}
		if hub.Branch != "" {
			args = append(args, "-b", hub.Branch)
		}
		args = append(args, hub.Url, hubDir)
		fmt.Printf("[clone] %s → %s\n", hub.Url, hubDir)
		cmd := exec.Command("git", args...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			report = append(report, fmt.Sprintf("fail  %s: 知识库克隆失败，检查地址/分支/凭据后重跑本命令即可续做", hubName))
			printReport(report)
			return fmt.Errorf("hub 初始化失败")
		}
		report = append(report, fmt.Sprintf("ok    %s: 产品组知识库克隆成功", hubName))
	} else {
		report = append(report, fmt.Sprintf("skip  %s（知识库已存在，跳过克隆；更新请用 aiw hub pull）", hubName))
	}

	var reg *registry
	if fileExists(filepath.Join(hubDir, "registry.json")) {
		r, err := loadRegistry(hubDir)
		if err != nil {
			return err
		}
		reg = r
	} else {
		report = append(report, fmt.Sprintf("note  %s: 未找到 registry.json，按本地配置继续（项目需自带仓库列表）", hubName))
	}

	// 知识库根 .ai/：已有则沿用（hub 维护），没有则装入平台内核作为产品层
	hubAi := filepath.Join(hubDir, ".ai")
	if !fileExists(filepath.Join(hubAi, "config.json")) {
		if err := copyTreeFS(templateFS, templateAiRoot, hubAi); err != nil {
			return fmt.Errorf("初始化知识库 .ai/ 失败: %w", err)
		}
		if ac, err := readAiConfig(hubAi); err == nil {
			productName := hubName
			productDesc := ""
			if reg != nil {
				if reg.Product != "" {
					productName = reg.Product
				}
				if reg.Description != "" {
					productDesc = reg.Description
				} else if reg.Name != "" {
					productDesc = reg.Name
				}
			}
			ac.Project.Name = productName
			if productDesc != "" {
				ac.Project.Description = productDesc
			}
			ac.Project.AiTools = cfg.AiTools
			ac.Project.PreferredModel = cfg.PreferredModel
			ac.Adapters = deriveAdapters(cfg.AiTools)
			writeAiConfig(hubAi, ac)
		}
		report = append(report, fmt.Sprintf("ok    %s: 知识库根 .ai/ 已初始化（产品层）", hubName))
	} else {
		report = append(report, fmt.Sprintf("ok    %s: 使用知识库自带的 .ai/（产品层）", hubName))
	}
	if err := runSync(hubDir); err != nil {
		return err
	}

	ignores := []string{".ai-local/", "workspace.json", stagedConfigName}

	snapPath := filepath.Join(hubDir, "workspace.json")
	snap := wsSnapshot{GeneratedBy: "AI-WORKSPACE aiw init"}
	if b, err := os.ReadFile(snapPath); err == nil {
		_ = json.Unmarshal(b, &snap)
		if snap.GeneratedBy == "" {
			snap.GeneratedBy = "AI-WORKSPACE aiw init"
		}
	}
	snap.Hub = hub
	if hooks {
		snap.Hooks = true
	}
	if len(cfg.AiTools) > 0 {
		snap.AiTools = cfg.AiTools
	}
	if cfg.PreferredModel != "" {
		snap.PreferredModel = cfg.PreferredModel
	}
	if reg != nil {
		snap.Product = reg.Product
	}

	failed := 0
	for _, spec := range cfg.Projects {
		resolved := resolveProject(spec, reg)
		if resolved.Code == "" || len(resolved.Repos) == 0 {
			label := spec.Project
			if label == "" {
				label = spec.Code
			}
			if label == "" {
				label = "(未命名)"
			}
			report = append(report, fmt.Sprintf("fail  %s: 无法解析工程（registry 未找到该 project 或缺少仓库列表）", label))
			continue
		}
		if len(resolved.AiTools) == 0 {
			resolved.AiTools = cfg.AiTools
		}
		if resolved.PreferredModel == "" {
			resolved.PreferredModel = cfg.PreferredModel
		}
		fmt.Printf("\n== 工程 %s（%s） 布局: hub-workspace ==\n", resolved.Name, resolved.Code)

		for _, repo := range resolved.Repos {
			ignores = append(ignores, repo.Name)
			dest := filepath.Join(hubDir, repo.Name)
			if !cloneRepo(repo, dest, &report) {
				continue
			}
			r := writePointerAgentsMd(dest, repo, resolved)
			prefix := "ok  "
			if !strings.HasPrefix(r, "gen") {
				prefix = "note"
			}
			report = append(report, fmt.Sprintf("%s  %s: 指针 AGENTS.md %s", prefix, repo.Name, r))
			if hooks {
				installHooks(dest, &report)
			}
		}
		upsertSnapshotProject(&snap, resolved)
		baseDesc := ""
		if resolved.Base != nil && resolved.Base.Branch != "" {
			baseDesc = "，基线 " + resolved.Base.Branch
		}
		report = append(report, fmt.Sprintf("ok    %s: 工程仓库就绪（%d 个%s）", resolved.Code, len(resolved.Repos), baseDesc))
	}

	ensureGitignore(filepath.Join(hubDir, ".gitignore"), ignores...)
	if b, err := json.MarshalIndent(snap, "", "  "); err == nil {
		os.WriteFile(snapPath, append(b, '\n'), 0o644)
	}
	printReport(report)
	for _, r := range report {
		if strings.HasPrefix(r, "fail") {
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("有 %d 项失败，修复后重跑同一命令即可续做（幂等）", failed)
	}
	fmt.Println("\n[aiw init] 完成。知识库（hub）与子仓库已就绪；知识库变更走 PR，子仓库的指针 AGENTS.md 可随仓库提交。")
	return nil
}

func printReport(report []string) int {
	fmt.Println("\n== 结果汇总 ==")
	failed := 0
	for _, r := range report {
		fmt.Println("  " + r)
		if strings.HasPrefix(r, "fail") {
			failed++
		}
	}
	return failed
}

func runInit(configPath string, rootOverride string, hooksFlag bool) error {
	var cfg wsConfig
	if configPath != "" {
		b, err := os.ReadFile(configPath)
		if err != nil {
			return fmt.Errorf("读取配置失败: %w", err)
		}
		if err := json.Unmarshal(b, &cfg); err != nil {
			return fmt.Errorf("解析配置失败: %w", err)
		}
	} else {
		var err error
		cfg, err = interactiveCollect()
		if err != nil {
			return err
		}
		if b, err := json.MarshalIndent(cfg, "", "  "); err == nil {
			stagedAbs, _ := filepath.Abs(stagedConfigName)
			os.WriteFile(stagedConfigName, append(b, '\n'), 0o644)
			fmt.Printf("[aiw init] 配置已暂存: %s（失败时只需编辑错误项后重跑 aiw init %s，已完成的步骤自动跳过）\n", stagedAbs, stagedConfigName)
		}
		configPath = stagedConfigName
	}
	hint := func(err error) error {
		if err == nil || configPath == "" {
			return err
		}
		return fmt.Errorf("%v\n  修复提示：编辑配置 %s 中的错误项后重跑 aiw init %s（幂等续做，已完成的步骤自动跳过）", err, configPath, configPath)
	}

	root := cfg.Root
	if rootOverride != "" {
		root = rootOverride
	}
	if root == "" {
		root = "./workspaces"
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return err
	}

	if cfg.Hub != nil && cfg.Hub.Url != "" {
		toolsDesc := strings.Join(cfg.AiTools, ", ")
		if toolsDesc == "" {
			toolsDesc = "(全部)"
		}
		fmt.Printf("[aiw init] 工作目录根: %s\n", rootAbs)
		fmt.Printf("[aiw init] AI 工具: %s  首选模型: %s\n", toolsDesc, cfg.PreferredModel)
		return hint(runInitWithHub(cfg, rootAbs, hooksFlag))
	}

	opts := initOpts{
		root:           rootAbs,
		hooks:          hooksFlag || cfg.Hooks,
		aiTools:        cfg.AiTools,
		preferredModel: cfg.PreferredModel,
		layout:         cfg.Layout,
	}
	if opts.layout == "" {
		opts.layout = "auto"
	}

	toolsDesc := strings.Join(opts.aiTools, ", ")
	if toolsDesc == "" {
		toolsDesc = "(全部)"
	}
	modelDesc := opts.preferredModel
	if modelDesc == "" {
		modelDesc = "(未指定)"
	}
	fmt.Printf("[aiw init] 工作目录根: %s\n", rootAbs)
	fmt.Printf("[aiw init] AI 工具: %s  首选模型: %s\n", toolsDesc, modelDesc)

	var all []string
	for _, p := range cfg.Projects {
		all = append(all, initProject(p, opts)...)
	}

	if printReport(all) > 0 {
		return hint(fmt.Errorf("有失败项，修复后重跑同一命令即可续做（幂等）"))
	}
	fmt.Println("\n[aiw init] 完成。建议将 .ai/、适配层与 workspace.json 提交到对应仓库/工作区版本库。")
	return nil
}
