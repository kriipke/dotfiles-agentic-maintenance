package agent

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/models"
	"github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/utils"
)

type Agent struct {
	Name        string
	ConfigPaths []string
	VersionCmd  []string
	Prompt      string
	HomeDir     string
}

type Spec struct {
	Name               string
	ConfigPaths        []string
	VersionCmd         []string
	SyntaxCmd          []string
	DuplicatePatterns  []string
	DeprecatedPatterns [][2]string
	ExtraFiles         func() []string
	ExtraChecks        func([]string) []models.Issue
}

func NewAgent(name string, configPaths []string, versionCmd []string) *Agent {
	return &Agent{
		Name:        name,
		ConfigPaths: configPaths,
		VersionCmd:  versionCmd,
		HomeDir:     utils.HomeDir(),
	}
}

func (a *Agent) DetectVersion() string {
	if len(a.VersionCmd) == 0 {
		return ""
	}
	rc, out, _ := utils.RunCmd(a.VersionCmd[0], a.VersionCmd[1:], 10)
	if rc == 0 && strings.TrimSpace(out) != "" {
		lines := strings.Split(out, "\n")
		return strings.TrimSpace(lines[0])
	}
	return ""
}

func (a *Agent) FindExistingConfigs() []string {
	var existing []string
	for _, p := range a.ConfigPaths {
		expanded := utils.ExpandPath(p)
		if utils.FileExists(expanded) {
			existing = append(existing, expanded)
		}
	}
	return existing
}

func (a *Agent) ReadPrompt() string {
	promptPath := filepath.Join(a.HomeDir, "codebase", "dotfiles-agentic-maintenance", "agents", a.Name, "prompt.md")
	if utils.FileExists(promptPath) {
		data, err := os.ReadFile(promptPath)
		if err == nil {
			return string(data)
		}
	}
	return ""
}

func (a *Agent) NewIssue(filePath string, lineNum *int, issueType string, severity models.Severity, desc string, fix string) models.Issue {
	return models.Issue{
		FilePath:       filePath,
		LineNumber:     lineNum,
		IssueType:      issueType,
		Severity:       severity,
		Description:    desc,
		RecommendedFix: fix,
	}
}

func (a *Agent) WriteReport(report models.AgentReport, outputPath string) error {
	return utils.WriteReportJSON(report, outputPath)
}

func (a *Agent) CreateReport(status string, issues []models.Issue) models.AgentReport {
	return models.AgentReport{
		AgentName: a.Name,
		Status:    status,
		Issues:    issues,
	}
}

func (a *Agent) ReportNoConfig() models.AgentReport {
	return models.AgentReport{
		AgentName: a.Name,
		Status:    "no_config",
		Issues: []models.Issue{
			a.NewIssue(
				"N/A", nil, "misconfiguration", models.SeverityMedium,
				fmt.Sprintf("No %s configuration files found", a.Name),
				fmt.Sprintf("Create %s config at one of: %v", a.Name, a.ConfigPaths),
			),
		},
	}
}

func (a *Agent) ToJSON(report models.AgentReport) (string, error) {
	b, err := json.MarshalIndent(report, "", "  ")
	return string(b), err
}

func (a *Agent) FindSourcedFiles(startupCmd []string) []string {
	rc, out, err := utils.RunCmd(startupCmd[0], startupCmd[1:], 15)
	if rc != 0 {
		return []string{}
	}
	combined := out + err

	sourceRe := `source\s+(\S+)`
	dotRe := `.\s+(\S+)`

	re1, _ := utils.CompileRegex(sourceRe)
	re2, _ := utils.CompileRegex(dotRe)

	found := []string{}
	for _, re := range []*regexp.Regexp{re1, re2} {
		if re == nil {
			continue
		}
		matches := re.FindAllStringSubmatch(combined, -1)
		for _, m := range matches {
			path := utils.ExpandPath(m[1])
			if !slices.Contains(found, path) {
				found = append(found, path)
			}
		}
	}
	return found
}

func (a *Agent) ParseScriptnames(content string) []string {
	re, _ := utils.CompileRegex(`^\s*\d+:\s+(.+)$`)
	if re == nil {
		return []string{}
	}
	lines := strings.Split(content, "\n")
	found := []string{}
	for _, line := range lines {
		m := re.FindStringSubmatch(line)
		if m != nil {
			path := strings.TrimSpace(m[1])
			if !slices.Contains(found, path) {
				found = append(found, path)
			}
		}
	}
	return found
}

func Run(spec Spec) {
	output := flag.String("output", "report.json", "output report path")
	flag.Parse()

	a := NewAgent(spec.Name, spec.ConfigPaths, spec.VersionCmd)
	files := a.FindExistingConfigs()
	if spec.ExtraFiles != nil {
		files = appendUnique(files, spec.ExtraFiles()...)
	}

	issues := []models.Issue{}
	if len(files) == 0 {
		report := a.ReportNoConfig()
		a.WriteReport(report, *output)
		return
	}

	for _, file := range files {
		file = utils.ExpandPath(file)
		if !utils.FileExists(file) {
			continue
		}
		contentBytes, err := os.ReadFile(file)
		if err != nil {
			issues = append(issues, a.NewIssue(file, nil, "error", models.SeverityHigh, err.Error(), "Ensure the file is readable"))
			continue
		}
		content := string(contentBytes)

		if len(spec.SyntaxCmd) > 0 {
			cmd := slices.Clone(spec.SyntaxCmd)
			for i, part := range cmd {
				cmd[i] = strings.ReplaceAll(part, "{file}", file)
			}
			rc, _, stderr := utils.RunCmd(cmd[0], cmd[1:], 20)
			if rc != 0 {
				issues = append(issues, a.NewIssue(file, nil, "error", models.SeverityCritical, strings.TrimSpace(stderr), "Fix the syntax error reported by the tool"))
			}
		}

		for _, hit := range utils.FindDeprecatedPatterns(content, spec.DeprecatedPatterns) {
			ln := hit[0].(int)
			replacement := hit[2].(string)
			issues = append(issues, a.NewIssue(file, &ln, "deprecated", models.SeverityMedium, fmt.Sprintf("Deprecated pattern matched: %s", hit[1]), replacement))
		}

		duplicates := utils.FindDuplicateDefinitions(content, spec.DuplicatePatterns)
		for name, lines := range duplicates {
			ln := lines[0]
			issues = append(issues, a.NewIssue(file, &ln, "duplicate", models.SeverityMedium, fmt.Sprintf("Duplicate definition: %s at lines %v", name, lines), "Consolidate the duplicate definitions and keep the intended final value"))
		}
	}

	if spec.ExtraChecks != nil {
		issues = append(issues, spec.ExtraChecks(files)...)
	}
	utils.SortIssuesBySeverity(issues)
	report := a.CreateReport("success", issues)
	report.Metadata = map[string]any{"version": a.DetectVersion(), "files": files}
	a.WriteReport(report, *output)
}

func appendUnique(base []string, items ...string) []string {
	seen := map[string]bool{}
	for _, item := range base {
		seen[item] = true
	}
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		base = append(base, item)
	}
	return base
}

func GrepLines(files []string, pattern string, issueType string, severity models.Severity, description string, fix string) []models.Issue {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	issues := []models.Issue{}
	for _, file := range files {
		file = utils.ExpandPath(file)
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			if re.MatchString(line) {
				ln := i + 1
				issues = append(issues, models.Issue{FilePath: file, LineNumber: &ln, IssueType: issueType, Severity: severity, Description: description, RecommendedFix: fix})
			}
		}
	}
	return issues
}
