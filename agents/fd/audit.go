package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "fd",
		VersionCmd: []string{"fd", "--version"},
		ConfigPaths: []string{
			"~/.fdignore",
			"~/.config/fd/ignore",
			"~/.config/fd/fdignore",
		},
		DuplicatePatterns: []string{
			`^\s*([^#!\s][^\n]+)$`,
		},
		DeprecatedPatterns: [][2]string{
			{`^\s*\*\*\s*$`, "Avoid ignoring every path unless that is intentional"},
		},
	})
}
