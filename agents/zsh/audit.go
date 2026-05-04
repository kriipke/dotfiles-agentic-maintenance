package main

import (
	"os"

	"github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"
	"github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/utils"
)

func main() {
	root := utils.HomeDir()
	if zdotdir := os.Getenv("ZDOTDIR"); zdotdir != "" {
		root = zdotdir
	}
	agent.Run(agent.Spec{
		Name:       "zsh",
		VersionCmd: []string{"zsh", "--version"},
		ConfigPaths: []string{
			root + "/.zshenv",
			root + "/.zprofile",
			root + "/.zshrc",
			root + "/.zlogin",
		},
		SyntaxCmd: []string{"zsh", "-n", "{file}"},
		DuplicatePatterns: []string{
			`^\s*alias\s+([A-Za-z0-9_\-]+)=`,
			`^\s*function\s+([A-Za-z0-9_\-]+)`,
			`^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=`,
		},
		DeprecatedPatterns: [][2]string{
			{`setopt\s+flowcontrol`, "Remove flowcontrol or replace with a supported terminal/input setting"},
		},
		ExtraFiles: func() []string { return utils.SourceTraceZsh() },
	})
}
