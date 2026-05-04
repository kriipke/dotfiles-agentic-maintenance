package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "rg",
		VersionCmd: []string{"rg", "--version"},
		ConfigPaths: []string{
			"~/.ripgreprc",
			"~/.config/ripgrep/rc",
			"$RIPGREP_CONFIG_PATH",
		},
		DuplicatePatterns: []string{
			`^\s*(--[A-Za-z0-9_-]+)`,
		},
		DeprecatedPatterns: [][2]string{
			{`--hidden\s+--no-ignore`, "Verify broad hidden/no-ignore searches are intentional because they can be slow and noisy"},
		},
	})
}
