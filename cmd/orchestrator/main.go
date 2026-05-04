package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/models"
	"github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/utils"
)

var agents = []string{
	"nnn", "zsh", "nvim", "git", "opencode",
	"lsd", "grc", "fzf", "lnav", "starship", "iterm", "rg", "fd",
}

type agentRunner struct {
	repoRoot string
	reports  []models.AgentReport
	verbose  bool
}

func (a *agentRunner) log(msg string) {
	if a.verbose {
		fmt.Printf("[orchestrator] %s\n", msg)
	}
}

func (a *agentRunner) discoverAgents() []string {
	available := []string{}
	for _, name := range agents {
		agentDir := filepath.Join(a.repoRoot, "agents", name)
		auditScript := filepath.Join(agentDir, "audit.go")
		promptFile := filepath.Join(agentDir, "prompt.md")

		hasAudit := utils.FileExists(auditScript)
		hasPrompt := utils.FileExists(promptFile)

		if hasAudit || hasPrompt {
			available = append(available, name)
			a.log(fmt.Sprintf("discovered agent: %s", name))
		} else {
			a.log(fmt.Sprintf("missing agent: %s", name))
		}
	}
	return available
}

func (a *agentRunner) runAgent(agentName string) *models.AgentReport {
	agentDir := filepath.Join(a.repoRoot, "agents", agentName)
	auditBin := filepath.Join(agentDir, "audit")

	a.log(fmt.Sprintf("running agent: %s", agentName))

	reportDir := filepath.Join(a.repoRoot, "reports")
	os.MkdirAll(reportDir, 0755)
	timestamp := time.Now().Format("20060102_150405")
	reportFile := filepath.Join(reportDir, fmt.Sprintf("%s_%s.json", agentName, timestamp))

	a.log(fmt.Sprintf("building agent binary for %s", agentName))
	buildCmd := exec.Command("go", "build", "-o", auditBin, ".")
	buildCmd.Dir = agentDir
	if out, err := buildCmd.CombinedOutput(); err != nil {
		return &models.AgentReport{
			AgentName: agentName,
			Status:    "error",
			Issues: []models.Issue{
				{
					FilePath:       auditBin,
					IssueType:      "error",
					Severity:       models.SeverityCritical,
					Description:    fmt.Sprintf("Agent build failed: %s", string(out)),
					RecommendedFix: "Check agent audit.go for compile errors",
				},
			},
			RawOutput: string(out),
		}
	}

	cmd := exec.Command(auditBin, "--output", reportFile)
	cmd.Dir = agentDir
	stdout, err := cmd.CombinedOutput()

	if err != nil {
		a.log(fmt.Sprintf("agent %s failed: %s", agentName, string(stdout)))
		return &models.AgentReport{
			AgentName: agentName,
			Status:    "error",
			Issues: []models.Issue{
				{
					FilePath:       auditBin,
					IssueType:      "error",
					Severity:       models.SeverityCritical,
					Description:    fmt.Sprintf("Agent execution failed: %s", string(stdout)),
					RecommendedFix: "Check agent implementation",
				},
			},
			RawOutput: string(stdout),
		}
	}

	if utils.FileExists(reportFile) {
		data, err := os.ReadFile(reportFile)
		if err != nil {
			return nil
		}
		var report models.AgentReport
		if err := json.Unmarshal(data, &report); err != nil {
			return nil
		}
		return &report
	}

	return nil
}

func (a *agentRunner) runAll() []models.AgentReport {
	available := a.discoverAgents()
	a.log(fmt.Sprintf("running %d agents sequentially", len(available)))

	for _, name := range available {
		report := a.runAgent(name)
		if report != nil {
			a.reports = append(a.reports, *report)
		}
	}
	return a.reports
}

func (a *agentRunner) aggregate() models.AggregateSummary {
	summary := models.AggregateSummary{
		Timestamp:   time.Now().Format(time.RFC3339),
		TotalAgents: len(a.reports),
		BySeverity:  map[string]int{},
		ByAgent:     map[string]any{},
		ByType:      map[string]int{},
	}

	for _, r := range a.reports {
		if len(r.Issues) > 0 {
			summary.AgentsWithIssues++
		}
		summary.TotalIssues += len(r.Issues)
		summary.ByAgent[r.AgentName] = map[string]any{
			"status":      r.Status,
			"issue_count": len(r.Issues),
		}
		for _, issue := range r.Issues {
			sev := string(issue.Severity)
			summary.BySeverity[sev]++
			summary.ByType[issue.IssueType]++
			if issue.Severity == models.SeverityCritical {
				summary.CriticalIssues = append(summary.CriticalIssues, models.IssueRef{
					Agent: r.AgentName,
					Issue: issue,
				})
			}
			summary.AllIssues = append(summary.AllIssues, models.IssueRef{
				Agent: r.AgentName,
				Issue: issue,
			})
		}
	}

	utils.SortIssueRefsBySeverity(summary.AllIssues)
	return summary
}

func (a *agentRunner) generateMarkdown(summary models.AggregateSummary) string {
	var sb strings.Builder
	sb.WriteString("# Dotfiles Audit Report\n\n")
	sb.WriteString(fmt.Sprintf("**Generated**: %s\n\n", summary.Timestamp))
	sb.WriteString("## Summary\n\n")
	sb.WriteString(fmt.Sprintf("- **Total Agents Run**: %d\n", summary.TotalAgents))
	sb.WriteString(fmt.Sprintf("- **Agents With Issues**: %d\n", summary.AgentsWithIssues))
	sb.WriteString(fmt.Sprintf("- **Total Issues Found**: %d\n\n", summary.TotalIssues))
	sb.WriteString("### By Severity\n\n")
	for sev, count := range summary.BySeverity {
		sb.WriteString(fmt.Sprintf("- **%s**: %d\n", strings.ToUpper(sev), count))
	}
	sb.WriteString("\n### By Agent\n\n")
	for agent, info := range summary.ByAgent {
		infoMap := info.(map[string]any)
		sb.WriteString(fmt.Sprintf("- **%s**: %v issues (%s)\n", agent, infoMap["issue_count"], infoMap["status"]))
	}

	sb.WriteString("\n---\n\n## Critical Issues\n\n")
	if len(summary.CriticalIssues) == 0 {
		sb.WriteString("No critical issues found.\n")
	} else {
		for _, item := range summary.CriticalIssues {
			issue := item.Issue
			desc := issue.Description
			if len(desc) > 60 {
				desc = desc[:60] + "..."
			}
			sb.WriteString(fmt.Sprintf("### [%s] %s\n", item.Agent, desc))
			sb.WriteString(fmt.Sprintf("- **File**: `%s`\n", issue.FilePath))
			sb.WriteString(fmt.Sprintf("- **Line**: %s\n", formatLineNumber(issue.LineNumber)))
			sb.WriteString(fmt.Sprintf("- **Type**: %s\n", issue.IssueType))
			sb.WriteString(fmt.Sprintf("- **Severity**: %s\n", issue.Severity))
			sb.WriteString(fmt.Sprintf("- **Description**: %s\n", issue.Description))
			sb.WriteString(fmt.Sprintf("- **Fix**: %s\n\n", issue.RecommendedFix))
		}
	}

	sb.WriteString("\n---\n\n## All Issues (Sorted by Severity)\n\n")
	for _, item := range summary.AllIssues {
		issue := item.Issue
		desc := issue.Description
		if len(desc) > 60 {
			desc = desc[:60] + "..."
		}
		sb.WriteString(fmt.Sprintf("### [%s] %s\n", item.Agent, desc))
		sb.WriteString(fmt.Sprintf("- **File**: `%s`\n", issue.FilePath))
		sb.WriteString(fmt.Sprintf("- **Line**: %s\n", formatLineNumber(issue.LineNumber)))
		sb.WriteString(fmt.Sprintf("- **Type**: %s\n", issue.IssueType))
		sb.WriteString(fmt.Sprintf("- **Severity**: %s\n", issue.Severity))
		sb.WriteString(fmt.Sprintf("- **Description**: %s\n", issue.Description))
		sb.WriteString(fmt.Sprintf("- **Fix**: %s\n\n", issue.RecommendedFix))
	}
	return sb.String()
}

func formatLineNumber(line *int) string {
	if line == nil {
		return "N/A"
	}
	return fmt.Sprintf("%d", *line)
}

func (a *agentRunner) saveReport(summary models.AggregateSummary) {
	reportDir := filepath.Join(a.repoRoot, "reports")
	os.MkdirAll(reportDir, 0755)
	timestamp := time.Now().Format("20060102_150405")

	jsonPath := filepath.Join(reportDir, fmt.Sprintf("aggregate_%s.json", timestamp))
	mdPath := filepath.Join(reportDir, fmt.Sprintf("aggregate_%s.md", timestamp))

	jsonData, _ := json.MarshalIndent(summary, "", "  ")
	os.WriteFile(jsonPath, jsonData, 0644)
	a.log(fmt.Sprintf("saved JSON report to %s", jsonPath))

	mdContent := a.generateMarkdown(summary)
	os.WriteFile(mdPath, []byte(mdContent), 0644)
	a.log(fmt.Sprintf("saved Markdown report to %s", mdPath))
}

func main() {
	repo := flag.String("repo", filepath.Join(utils.HomeDir(), "codebase", "dotfiles-agentic-maintenance"), "path to repo root")
	agentList := flag.String("agents", "all", "comma-separated agent names or 'all'")
	verbose := flag.Bool("verbose", false, "verbose output")
	flag.Parse()

	runner := &agentRunner{
		repoRoot: *repo,
		verbose:  *verbose,
	}

	if *agentList != "all" {
		targets := strings.Split(*agentList, ",")
		for _, name := range targets {
			name = strings.TrimSpace(name)
			report := runner.runAgent(name)
			if report != nil {
				runner.reports = append(runner.reports, *report)
			}
		}
	} else {
		runner.runAll()
	}

	summary := runner.aggregate()
	runner.saveReport(summary)

	fmt.Printf("\nAudit complete. Total issues: %d\n", summary.TotalIssues)
	if len(summary.CriticalIssues) > 0 {
		fmt.Printf("CRITICAL issues require attention: %d\n", len(summary.CriticalIssues))
	}
}
