package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "opencode",
		VersionCmd: []string{"opencode", "--version"},
		ConfigPaths: []string{
			"~/.config/opencode/opencode.json",
			"~/.config/opencode/config.json",
			"~/.config/opencode/AGENTS.md",
			"~/.opencode.json",
		},
		DuplicatePatterns: []string{
			`"([A-Za-z0-9_\-]+)"\s*:`,
		},
		DeprecatedPatterns: [][2]string{
			{`delegate_task`, "Use the current task/delegation API naming expected by your OpenCode version"},
		},
	})
}
