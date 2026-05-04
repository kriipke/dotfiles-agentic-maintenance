package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "starship",
		VersionCmd: []string{"starship", "--version"},
		ConfigPaths: []string{
			"~/.config/starship.toml",
			"~/.config/starship/config.toml",
		},
		DuplicatePatterns: []string{
			`^\s*\[([^\]]+)\]`,
			`^\s*([A-Za-z0-9_-]+)\s*=`,
		},
		DeprecatedPatterns: [][2]string{
			{`scan_timeout\s*=\s*0`, "Use a positive scan_timeout unless intentionally disabling scans"},
		},
	})
}
