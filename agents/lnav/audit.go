package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "lnav",
		VersionCmd: []string{"lnav", "--version"},
		ConfigPaths: []string{
			"~/.lnav/configs/default/config.json",
			"~/.config/lnav/config.json",
			"~/.lnav/formats/installed/default",
		},
		DuplicatePatterns: []string{
			`"([A-Za-z0-9_\-]+)"\s*:`,
		},
		DeprecatedPatterns: [][2]string{
			{`log_format`, "Verify format definitions match your installed lnav schema"},
		},
	})
}
