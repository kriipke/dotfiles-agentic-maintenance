package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "git",
		VersionCmd: []string{"git", "--version"},
		ConfigPaths: []string{
			"~/.gitconfig",
			"~/.config/git/config",
			"~/.gitignore_global",
			"~/.config/git/ignore",
			"~/.config/git/attributes",
		},
		DuplicatePatterns: []string{
			`^\s*\[alias\]`,
			`^\s*([A-Za-z0-9_.-]+)\s*=`,
		},
		DeprecatedPatterns: [][2]string{
			{`credential\.helper\s*=\s*cache`, "Use osxkeychain or another persistent credential helper on macOS"},
		},
	})
}
