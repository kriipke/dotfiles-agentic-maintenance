package main

import (
	"strings"

	"github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"
	"github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/models"
	"github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/utils"
)

func main() {
	xdg := utils.ExpandPath("$XDG_CONFIG_HOME")
	paths := []string{"~/.config/nvim/init.lua", "~/.config/nvim/init.vim", "~/.nvimrc"}
	if xdg != "" && !strings.Contains(xdg, "$") {
		paths = append(paths, xdg+"/nvim/init.lua", xdg+"/nvim/init.vim")
	}
	agent.Run(agent.Spec{
		Name:        "nvim",
		VersionCmd:  []string{"nvim", "--version"},
		ConfigPaths: paths,
		DuplicatePatterns: []string{
			`^\s*vim\.api\.nvim_create_user_command\(['"]([^'"]+)`,
			`^\s*command!?\s+([A-Za-z0-9_]+)`,
			`^\s*function!?\s+([A-Za-z0-9_#]+)`,
		},
		DeprecatedPatterns: [][2]string{
			{`vim\.lsp\.diagnostic`, "Use vim.diagnostic APIs"},
			{`vim\.tbl_flatten`, "Use vim.iter or vim.tbl_* replacement appropriate for your Neovim version"},
		},
		ExtraFiles: func() []string { return utils.SourceTraceNvim() },
		ExtraChecks: func(files []string) []models.Issue {
			health := utils.CheckHealthNvim()
			if strings.Contains(strings.ToLower(health), "error") {
				return []models.Issue{{FilePath: "nvim checkhealth", IssueType: "misconfiguration", Severity: models.SeverityHigh, Description: "nvim checkhealth reported errors", RecommendedFix: "Run :checkhealth and fix the reported provider/plugin issues"}}
			}
			return nil
		},
	})
}
