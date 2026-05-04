package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "grc",
		VersionCmd: []string{"grc", "--version"},
		ConfigPaths: []string{
			"~/.grc.conf",
			"~/.config/grc/grc.conf",
			"~/.config/grc/colourfiles/conf.log",
		},
		DuplicatePatterns: []string{
			`^\s*\[([^\]]+)\]`,
			`^\s*conf\.([A-Za-z0-9_-]+)`,
		},
		DeprecatedPatterns: [][2]string{
			{`colour=`, "Prefer color= if your grc version expects American spelling"},
		},
	})
}
