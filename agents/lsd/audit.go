package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "lsd",
		VersionCmd: []string{"lsd", "--version"},
		ConfigPaths: []string{
			"~/.config/lsd/config.yaml",
			"~/.config/lsd/colors.yaml",
			"~/.config/lsd/icons.yaml",
		},
		DuplicatePatterns: []string{
			`^\s*([A-Za-z0-9_-]+)\s*:`,
		},
		DeprecatedPatterns: [][2]string{
			{`classic\s*:`, "Verify classic mode is intentional because it disables multiple visual features"},
		},
	})
}
