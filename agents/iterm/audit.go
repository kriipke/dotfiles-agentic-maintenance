package main

import "github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/agent"

func main() {
	agent.Run(agent.Spec{
		Name:       "iterm",
		VersionCmd: []string{"defaults", "read", "com.googlecode.iterm2", "CFBundleShortVersionString"},
		ConfigPaths: []string{
			"~/Library/Preferences/com.googlecode.iterm2.plist",
			"~/Library/Application Support/iTerm2/DynamicProfiles",
			"~/.config/iterm2/AppSupport",
		},
		DuplicatePatterns: []string{
			`"Guid"\s*=\s*"([^"]+)"`,
			`"Name"\s*=\s*"([^"]+)"`,
		},
		DeprecatedPatterns: [][2]string{
			{`PromptOnQuit\s*=\s*0`, "Verify quitting without confirmation is intentional"},
		},
	})
}
