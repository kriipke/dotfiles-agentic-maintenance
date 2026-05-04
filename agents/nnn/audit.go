package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "nnn",
		VersionCmd: []string{"nnn", "-V"},
		ConfigPaths: []string{
			"~/.config/nnn/nnnrc",
			"~/.config/nnn/plugins/.nmv",
			"~/.config/nnn/plugins/.cbcp",
		},
		DuplicatePatterns: []string{
			`^\s*export\s+(NNN_[A-Z0-9_]+)=`,
			`^\s*alias\s+([A-Za-z0-9_\-]+)=`,
		},
		DeprecatedPatterns: [][2]string{
			{`NNN_OPENER`, "Confirm this variable is still supported by your installed nnn version"},
		},
	})
}
