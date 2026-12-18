package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const stagedConfigName = "workspace.init.json"

var errEOF = errors.New("输入流意外结束")

var codePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

type toolOption struct {
	value string
	label string
}

var toolOptions = []toolOption{
	{"qoder", "Qoder / 通用 AGENTS.md（Codex、Amp 等同样读取）"},
	{"claude", "Claude Code（CLAUDE.md + .claude/）"},
	{"cursor", "Cursor（.cursor/rules + commands）"},
	{"copilot", "GitHub Copilot（.github/copilot-instructions.md）"},
}

type prompter struct {
	sc *bufio.Scanner
}

// readLine 顺序读取一行；管道输入下 bufio 天然逐行消费，无丢行问题
func (p *prompter) readLine(promptText string) (string, error) {
	fmt.Print(promptText)
	if p.sc.Scan() {
		return p.sc.Text(), nil
	}
	return "", errEOF
}

func (p *prompter) ask(q, def string) (string, error) {
	suffix := ""
	if def != "" {
		suffix = " [" + def + "]"
	}
	a, err := p.readLine(q + suffix + ": ")
	if err != nil {
		return "", err
	}
	a = strings.TrimSpace(a)
	if a == "" {
		return def, nil
	}
	return a, nil
}

func (p *prompter) mustAsk(q string, validate func(string) bool) (string, error) {
	for {
		raw, err := p.readLine(q + ": ")
		if err != nil {
			return "", err
		}
		a := strings.TrimSpace(raw)
		if a != "" && (validate == nil || validate(a)) {
			return a, nil
		}
		fmt.Println("  输入无效，请重试。")
	}
}

func interactiveCollect() (wsConfig, error) {
	var cfg wsConfig
	p := &prompter{sc: bufio.NewScanner(os.Stdin)}

	// 上次交互式 init 暂存的配置：可直接复用，也可先编辑文件再回车
	if b, err := os.ReadFile(stagedConfigName); err == nil {
		var prev wsConfig
		if json.Unmarshal(b, &prev) == nil && len(prev.Projects) > 0 {
			var codes []string
			for _, pr := range prev.Projects {
				label := pr.Code
				if label == "" {
					label = pr.Project
				}
				if pr.Name != "" {
					label += "(" + pr.Name + ")"
				}
				codes = append(codes, label)
			}
			fmt.Printf("检测到暂存配置 %s：工程 %s", stagedConfigName, strings.Join(codes, "、"))
			if prev.Hub != nil && prev.Hub.Url != "" {
				fmt.Printf("，hub %s", prev.Hub.Url)
			}
			fmt.Println()
			ans, err := p.ask("直接复用暂存配置？(Y/n；可先编辑该文件再回车复用，n=重新采集)", "y")
			if err != nil {
				return cfg, err
			}
			if strings.ToLower(ans) != "n" {
				return prev, nil
			}
		}
	}

	fmt.Println("== AI-WORKSPACE 工程工作区初始化 ==")
	fmt.Println()
	code, err := p.mustAsk("工程编码（小写字母/数字/中划线，如 demo-mall）", func(v string) bool { return codePattern.MatchString(v) })
	if err != nil {
		return cfg, err
	}
	name, err := p.mustAsk("工程名称", nil)
	if err != nil {
		return cfg, err
	}
	description, err := p.ask("工程描述（一句话）", "")
	if err != nil {
		return cfg, err
	}
	root, err := p.ask("工作目录根路径", "./workspaces")
	if err != nil {
		return cfg, err
	}

	// 产品组知识库（hub，可选）
	project := wsProject{Code: code, Name: name, Description: description}
	var hub *wsHub
	useRegistry := false
	hubUrl, err := p.ask("产品组知识库(hub)仓库地址（可选，不使用直接回车）", "")
	if err != nil {
		return cfg, err
	}
	if hubUrl != "" {
		hubBranch, err := p.ask("  知识库分支（留空=远端默认分支）", "")
		if err != nil {
			return cfg, err
		}
		hub = &wsHub{Url: hubUrl, Branch: hubBranch}
		projRef, err := p.ask("  注册表项目编码（registry.json 中 project 字段；回车=手动填写仓库列表）", "")
		if err != nil {
			return cfg, err
		}
		if projRef != "" {
			project.Project = projRef
			useRegistry = true
		}
	}

	if !useRegistry {
		// 仓库列表
		countRaw, err := p.ask("代码仓库数量（前后端分离填 2+，单工程填 1）", "1")
		if err != nil {
			return cfg, err
		}
		count, _ := strconv.Atoi(countRaw)
		if count < 1 {
			count = 1
		}
		types := []string{"frontend", "backend", "mobile", "fullstack"}
		repos := make([]wsRepo, 0, count)
		for i := 0; i < count; i++ {
			fmt.Printf("-- 仓库 %d/%d --\n", i+1, count)
			defName := code
			defType := "fullstack"
			if count > 1 {
				if i < len(types) {
					defName = code + "-" + types[i]
					defType = types[i]
				} else {
					defName = fmt.Sprintf("%s-repo%d", code, i)
					defType = "backend"
				}
			}
			rName, err := p.ask("  仓库目录名", defName)
			if err != nil {
				return cfg, err
			}
			rType, err := p.ask("  类型 ("+strings.Join(types, "/")+")", defType)
			if err != nil {
				return cfg, err
			}
			valid := false
			for _, t := range types {
				if rType == t {
					valid = true
				}
			}
			if !valid {
				rType = "backend"
			}
			rUrl, err := p.mustAsk("  Git 地址（ssh/https/本地路径）", nil)
			if err != nil {
				return cfg, err
			}
			rBranch, err := p.ask("  分支（留空=远端默认分支）", "")
			if err != nil {
				return cfg, err
			}
			repos = append(repos, wsRepo{Name: rName, Type: rType, Url: rUrl, Branch: rBranch})
		}
		project.Repos = repos
	}

	// AI 工具选择
	fmt.Println("\n-- AI 工具选择 --")
	for i, o := range toolOptions {
		fmt.Printf("  %d) %s\n", i+1, o.label)
	}
	sel, err := p.readLine("输入编号（逗号分隔，回车=全选）: ")
	if err != nil {
		return cfg, err
	}
	sel = strings.TrimSpace(sel)
	var aiTools []string
	if sel == "" {
		for _, o := range toolOptions {
			aiTools = append(aiTools, o.value)
		}
	} else {
		for _, part := range strings.FieldsFunc(sel, func(r rune) bool {
			return r == ',' || r == '，' || r == ' ' || r == '\t'
		}) {
			n, err := strconv.Atoi(part)
			if err == nil && n >= 1 && n <= len(toolOptions) {
				aiTools = append(aiTools, toolOptions[n-1].value)
			}
		}
	}

	preferredModel, err := p.ask("首选模型（可选，如 claude-sonnet-4.5 / gpt-5 / qwen-max，供团队与 AI 参考）", "")
	if err != nil {
		return cfg, err
	}
	hooksAns, err := p.ask("安装 Git 钩子分发器（调用 .ai/hooks/ 中团队自写脚本，不内置校验规则）？(Y/n)", "y")
	if err != nil {
		return cfg, err
	}

	cfg = wsConfig{
		Root:           root,
		Hooks:          strings.ToLower(hooksAns) != "n",
		AiTools:        aiTools,
		PreferredModel: preferredModel,
		Layout:         "auto",
		Hub:            hub,
		Projects:       []wsProject{project},
	}
	return cfg, nil
}
