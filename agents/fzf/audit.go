package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "fzf",
		VersionCmd: []string{"fzf", "--version"},
		ConfigPaths: []string{
			"~/.fzf.zsh",
			"~/.fzf.bash",
			"~/.config/fzf/fzfrc",
			"~/.config/fzf/config",
		},
		DuplicatePatterns: []string{
			`^\s*export\s+(FZF_[A-Z0-9_]+)=`,
			`--bind[= ]([^,\s]+)`,
		},
		DeprecatedPatterns: [][2]string{
			{`--height\s+100%`, "Use fullscreen default or an intentional smaller height"},
		},
	})
}
