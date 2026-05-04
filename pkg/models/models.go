package models

import "encoding/json"

type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
)

type Issue struct {
	FilePath       string   `json:"file_path"`
	LineNumber     *int     `json:"line_number"`
	IssueType      string   `json:"issue_type"`
	Severity       Severity `json:"severity"`
	Description    string   `json:"description"`
	RecommendedFix string   `json:"recommended_fix"`
	Context        any      `json:"context,omitempty"`
}

type AgentReport struct {
	AgentName string  `json:"agent_name"`
	Status    string  `json:"status"`
	Issues    []Issue `json:"issues"`
	RawOutput string  `json:"raw_output,omitempty"`
	Metadata  any     `json:"metadata,omitempty"`
}

func (a *AgentReport) ToJSON() (string, error) {
	b, err := json.MarshalIndent(a, "", "  ")
	return string(b), err
}

type ConfigFile struct {
	Path        string   `json:"path"`
	Exists      bool     `json:"exists"`
	SizeBytes   *int64   `json:"size_bytes,omitempty"`
	LineCount   *int     `json:"line_count,omitempty"`
	SourceFiles []string `json:"source_files,omitempty"`
	Metadata    any      `json:"metadata,omitempty"`
}

type AggregateSummary struct {
	Timestamp        string         `json:"timestamp"`
	TotalAgents      int            `json:"total_agents"`
	AgentsWithIssues int            `json:"agents_with_issues"`
	TotalIssues      int            `json:"total_issues"`
	BySeverity       map[string]int `json:"by_severity"`
	ByAgent          map[string]any `json:"by_agent"`
	ByType           map[string]int `json:"by_type"`
	CriticalIssues   []IssueRef     `json:"critical_issues"`
	AllIssues        []IssueRef     `json:"all_issues"`
}

type IssueRef struct {
	Agent string `json:"agent"`
	Issue Issue  `json:"issue"`
}
