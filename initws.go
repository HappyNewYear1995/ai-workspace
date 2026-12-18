package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type wsBaseline struct {
	Line    string `json:"line,omitempty"`    // 可选：覆盖工程 mainline
	Branch  string `json:"branch,omitempty"`  // 可选：覆盖主线默认分支
	Version string `json:"version,omitempty"` // 上次合入的主线版本（展示/核对用）
	Commit  string `json:"commit,omitempty"`  // 该组件产品分支上次下发/合并到的提交
}

type wsRepo struct {
	Name     string      `json:"name"`
	Type     string      `json:"type"`
	Url      string      `json:"url"`
	Branch   string      `json:"branch,omitempty"`
	Version  string      `json:"version,omitempty"`  // 组件独立版本
	Baseline *wsBaseline `json:"baseline,omitempty"` // 产品主线基线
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
	Project        string   `json:"project,omitempty"`  // 注册表 registry.json 中的引用
	Group          string   `json:"group,omitempty"`    // 交付组
	Branch         string   `json:"branch,omitempty"`   // 项目分支（registry 显式配置，aiw 不推断命名）
	Version        string   `json:"version,omitempty"`  // 项目交付版本（独立）
	Mainline       string   `json:"mainline,omitempty"` // 默认跟踪的主线版本线（mainlines[].line）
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

// ---------- 产品/项目/组件/版本关联注册表（位于产品组知识库仓库 registry.json，schemaVersion 2） ----------

type regProduct struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	HubRepo     string `json:"hubRepo,omitempty"`
}

type regMainline struct {
	Line    string `json:"line"`
	Version string `json:"version,omitempty"`
	Branch  string `json:"branch"`
	Stage   string `json:"stage,omitempty"`
}

type regGroup struct {
	Code string `json:"code"`
	Name string `json:"name,omitempty"`
}

type regProject struct {
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Description    string   `json:"description,omitempty"`
	Group          string   `json:"group,omitempty"`
	Branch         string   `json:"branch,omitempty"`
	Version        string   `json:"version,omitempty"`
	Mainline       string   `json:"mainline,omitempty"`
	Components     []wsRepo `json:"components,omitempty"`
	AiTools        []string `json:"aiTools,omitempty"`
	PreferredModel string   `json:"preferredModel,omitempty"`
}

type registry struct {
	Comment       string        `json:"$comment,omitempty"`
	SchemaVersion int           `json:"schemaVersion,omitempty"`
	Product       regProduct    `json:"product"`
	Groups        []regGroup    `json:"groups,omitempty"`
	Mainlines     []regMainline `json:"mainlines,omitempty"`
	Projects      []regProject  `json:"projects"`
}

// schemaVersion 1（1.1 及更早）只读兼容结构
type legacyRegBranch struct {
	Version string `json:"version"`
	Branch  string `json:"branch"`
	Stage   string `json:"stage,omitempty"`
}

type legacyRegProjectBase struct {
	Version string `json:"version"`
	Branch  string `json:"branch,omitempty"`
}

type legacyRegRepo struct {
	Name   string      `json:"name"`
	Type   string      `json:"type"`
	Url    string      `json:"url"`
	Branch string      `json:"branch,omitempty"`
	Base   *wsBaseline `json:"base,omitempty"`
}

type legacyRegProject struct {
	Code           string                `json:"code"`
	Name           string                `json:"name"`
	Description    string                `json:"description,omitempty"`
	Project        string                `json:"project,omitempty"`
	Group          string                `json:"group,omitempty"`
	Branch         string                `json:"branch,omitempty"`
	Base           *legacyRegProjectBase `json:"base,omitempty"`
	Repos          []legacyRegRepo       `json:"repos,omitempty"`
	AiTools        []string              `json:"aiTools,omitempty"`
	PreferredModel string                `json:"preferredModel,omitempty"`
}

type legacyRegistry struct {
	Comment     string             `json:"$comment,omitempty"`
	Product     string             `json:"product"`
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	ProductRepo string             `json:"productRepo,omitempty"`
	Branches    []legacyRegBranch  `json:"branches,omitempty"`
	Groups      []regGroup         `json:"groups,omitempty"`
	Projects    []legacyRegProject `json:"projects"`
}

func normalizeLegacyRegistry(lr legacyRegistry) registry {
	r := registry{
		Comment:       lr.Comment,
		SchemaVersion: 2,
		Product: regProduct{
			Code:        lr.Product,
			Name:        lr.Name,
			Description: lr.Description,
			HubRepo:     lr.ProductRepo,
		},
		Groups: lr.Groups,
	}
	for _, b := range lr.Branches {
		r.Mainlines = append(r.Mainlines, regMainline{
			Line:    b.Version,
			Version: b.Version,
			Branch:  b.Branch,
			Stage:   b.Stage,
		})
	}
	for _, lp := range lr.Projects {
		code := lp.Code
		if code == "" {
			code = lp.Project
		}
		baseVersion, baseBranch := "", ""
		if lp.Base != nil {
			baseVersion, baseBranch = lp.Base.Version, lp.Base.Branch
		}
		rp := regProject{
			Code:           code,
			Name:           lp.Name,
			Description:    lp.Description,
			Group:          lp.Group,
			Branch:         lp.Branch,
			Mainline:       baseVersion,
			AiTools:        lp.AiTools,
			PreferredModel: lp.PreferredModel,
		}
		for _, lr := range lp.Repos {
			comp := wsRepo{Name: lr.Name, Type: lr.Type, Url: lr.Url, Branch: lr.Branch}
			bs := &wsBaseline{Line: baseVersion}
			if lr.Base != nil {
				bs.Branch = lr.Base.Branch
				bs.Commit = lr.Base.Commit
			}
			if bs.Branch == "" {
				bs.Branch = baseBranch
			}
			if bs.Line != "" || bs.Branch != "" || bs.Commit != "" {
				comp.Baseline = bs
			}
			rp.Components = append(rp.Components, comp)
		}
		r.Projects = append(r.Projects, rp)
	}
	return r
}

func loadRegistry(hubDir string) (*registry, error) {
	b, err := os.ReadFile(filepath.Join(hubDir, "registry.json"))
	if err != nil {
		return nil, err
	}
	var probe struct {
		SchemaVersion int             `json:"schemaVersion"`
		Product       json.RawMessage `json:"product"`
	}
	if err := json.Unmarshal(b, &probe); err != nil {
		return nil, fmt.Errorf("解析 registry.json 失败: %w", err)
	}
	isV2 := probe.SchemaVersion >= 2
	if !isV2 {
		p := bytes.TrimSpace(probe.Product)
		isV2 = len(p) > 0 && p[0] == '{'
	}
	if isV2 {
		var r registry
		if err := json.Unmarshal(b, &r); err != nil {
			return nil, fmt.Errorf("解析 registry.json 失败: %w", err)
		}
		if r.SchemaVersion == 0 {
			r.SchemaVersion = 2
		}
		return &r, nil
	}
	var lr legacyRegistry
	if err := json.Unmarshal(b, &lr); err != nil {
		return nil, fmt.Errorf("解析 registry.json 失败: %w", err)
	}
	r := normalizeLegacyRegistry(lr)
	return &r, nil
}

func (r *registry) mainlineByLine(line string) *regMainline {
	if r == nil || line == "" {
		return nil
	}
	for i := range r.Mainlines {
		if r.Mainlines[i].Line == line {
			return &r.Mainlines[i]
		}
	}
	return nil
}

func (r *registry) findProject(code string) *regProject {
	if r == nil || code == "" {
		return nil
	}
	for i := range r.Projects {
		if r.Projects[i].Code == code {
			return &r.Projects[i]
		}
	}
	return nil
}

// wsProjectFromReg 把注册表工程（components）转为内部工程快照（repos）；
// 分支只继承 registry 显式值，不推断任何命名约定
func wsProjectFromReg(rp regProject) wsProject {
	repos := make([]wsRepo, len(rp.Components))
	copy(repos, rp.Components)
	p := wsProject{
		Code:           rp.Code,
		Name:           rp.Name,
		Description:    rp.Description,
		Group:          rp.Group,
		Branch:         rp.Branch,
		Version:        rp.Version,
		Mainline:       rp.Mainline,
		Repos:          repos,
		AiTools:        rp.AiTools,
		PreferredModel: rp.PreferredModel,
	}
	for i := range p.Repos {
		if p.Repos[i].Branch == "" && p.Branch != "" {
			p.Repos[i].Branch = p.Branch
		}
	}
	return p
}

// resolveProject 合并本地 spec 与注册表条目：本地非空字段优先，其余取自 registry
func resolveProject(spec wsProject, reg *registry) wsProject {
	out := spec
	if reg != nil {
		key := spec.Project
		if key == "" {
			key = spec.Code
		}
		if rp := reg.findProject(key); rp != nil {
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
			if out.Branch == "" {
				out.Branch = rp.Branch
			}
			if out.Version == "" {
				out.Version = rp.Version
			}
			if out.Mainline == "" {
				out.Mainline = rp.Mainline
			}
			if len(out.Repos) == 0 {
				out.Repos = wsProjectFromReg(*rp).Repos
			}
			if len(out.AiTools) == 0 {
				out.AiTools = rp.AiTools
			}
			if out.PreferredModel == "" {
				out.PreferredModel = rp.PreferredModel
			}
		}
	}
	if out.Code == "" {
		out.Code = out.Project
	}
	if out.Name == "" {
		out.Name = out.Code
	}
	for i := range out.Repos {
		if out.Repos[i].Branch == "" && out.Branch != "" {
			out.Repos[i].Branch = out.Branch
		}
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

团队规则、Agent 角色、Skill 工作流与共享记忆位于工作区根目录 `+"`../.ai/`"+`：

1. 会话启动先读 `+"`../.ai/AGENTS.md`"+`，遵循其中的启动流程、知识分层与规范优先级；
2. 规则/Agent/Skill/命令见 `+"`../.ai/rules/`"+`、`+"`../.ai/agents/`"+`、`+"`../.ai/skills/`"+`、`+"`../.ai/commands/`"+`（规范由产品组/项目维护，aiw 不内置）；
3. 排查问题前先检索 `+"`../.ai/memory/`"+`（产品级）与 `+"`../.ai-local/memory/`"+`（项目级，如有）；
   解决新坑后写回：产品/团队级（多项目通用）→ `+"`../.ai/memory/`"+`，仅本工作区适用 → `+"`../.ai-local/memory/`"+`，并更新对应 MEMORY.md 索引。

**独立克隆本仓库时（`+"`../.ai`"+` 不存在）**：从团队 AI-WORKSPACE 获取 aiw 二进制（dist/ 目录），执行
`+"`aiw install <本仓库路径>`"+` 在仓库内安装 .ai/ 结构骨架。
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

func buildAiRepoRefs(projects []wsProject) []aiRepoRef {
	var refs []aiRepoRef
	seen := map[string]bool{}
	for _, p := range projects {
		for _, r := range p.Repos {
			if r.Name == "" || seen[r.Name] {
				continue
			}
			seen[r.Name] = true
			refs = append(refs, aiRepoRef{Name: r.Name, Type: r.Type, Branch: r.Branch})
		}
	}
	return refs
}

// updateAiConfigRepos 按工作区工程快照刷新 .ai/config.json 的 repos（hub 工作区在 init / project add|remove 后调用）
func updateAiConfigRepos(aiDir string, projects []wsProject) error {
	if !fileExists(filepath.Join(aiDir, "config.json")) {
		return nil
	}
	cfg, err := readAiConfig(aiDir)
	if err != nil {
		return err
	}
	cfg.Repos = buildAiRepoRefs(projects)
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
			mode = "升级模式，团队文件与 memory 已保留"
		}
		report = append(report, fmt.Sprintf("ok    %s: .ai/ 结构骨架与适配层已安装到仓库内（%s）", project.Code, mode))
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
			return append(report, fmt.Sprintf("fail  %s: 升级 .ai/ 结构模板失败（%v）", project.Code, err))
		}
	} else if err := installAiKernelFresh(targetAi); err != nil {
		return append(report, fmt.Sprintf("fail  %s: 安装 .ai/ 失败（%v）", project.Code, err))
	}
	if err := patchAiConfig(targetAi, project, aiTools, preferredModel); err != nil {
		return append(report, fmt.Sprintf("fail  %s: 写入配置失败（%v）", project.Code, err))
	}
	if err := runSync(projectDir); err != nil {
		return append(report, fmt.Sprintf("fail  %s: %v", project.Code, err))
	}
	if upgrade {
		report = append(report, fmt.Sprintf("ok    %s: 工作区级 .ai/ 结构模板已更新（团队文件与 memory 保留）并重新生成适配层", project.Code))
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

	// 知识库根 .ai/：已有则沿用（hub 维护），没有则装入 .ai/ 结构骨架作为产品层
	hubAi := filepath.Join(hubDir, ".ai")
	if !fileExists(filepath.Join(hubAi, "config.json")) {
		if err := installAiKernelFresh(hubAi); err != nil {
			return fmt.Errorf("初始化知识库 .ai/ 失败: %w", err)
		}
		if ac, err := readAiConfig(hubAi); err == nil {
			productName := hubName
			productDesc := ""
			if reg != nil {
				if reg.Product.Code != "" {
					productName = reg.Product.Code
				}
				if reg.Product.Description != "" {
					productDesc = reg.Product.Description
				} else if reg.Product.Name != "" {
					productDesc = reg.Product.Name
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
		if reg.Product.Code != "" {
			snap.Product = reg.Product.Code
		} else {
			snap.Product = reg.Product.Name
		}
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
		if resolved.Mainline != "" {
			baseDesc = "，主线 " + formatMainline(reg, resolved.Mainline)
		}
		verDesc := ""
		if resolved.Version != "" {
			verDesc = "，版本 " + resolved.Version
		}
		report = append(report, fmt.Sprintf("ok    %s: 工程组件就绪（%d 个%s%s）", resolved.Code, len(resolved.Repos), verDesc, baseDesc))
	}

	ensureGitignore(filepath.Join(hubDir, ".gitignore"), ignores...)
	if err := updateAiConfigRepos(hubAi, snap.Projects); err != nil {
		return fmt.Errorf("写入知识库 .ai/config.json 仓库列表失败: %w", err)
	}
	if b, err := json.MarshalIndent(snap, "", "  "); err == nil {
		os.WriteFile(snapPath, append(b, '\n'), 0o644)
	}
	if err := runSync(hubDir); err != nil {
		return err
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
