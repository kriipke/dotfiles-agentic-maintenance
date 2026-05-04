# Dotfiles Agentic Maintenance

Go-based dotfile audit system with one agent per tool.

Agents included: `nnn`, `zsh`, `nvim`, `git`, `opencode`, `lsd`, `grc`, `fzf`, `lnav`, `starship`, `iterm`, `rg`, `fd`.

## Build

```bash
go build ./...
go build -o bin/dotfiles-agentic-maintenance ./cmd/orchestrator
```

## Run

```bash
go run ./cmd/orchestrator --verbose
```

Run selected agents:

```bash
go run ./cmd/orchestrator --agents zsh,nvim,git --verbose
```

Reports are written to `reports/` as JSON and Markdown.

## Behavior

Each agent:

- detects the relevant tool version when available
- locates known user-level config files
- audits readable config files for duplicate definitions and deprecated or risky patterns
- runs tool-specific startup or health checks where safe
- emits a structured report with file path, line number, issue type, severity, description, and recommended fix

The orchestrator builds each agent binary on demand, runs it, gathers reports, and writes an aggregate report sorted by severity.
