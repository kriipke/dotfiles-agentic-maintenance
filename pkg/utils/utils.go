package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/spencersmolen/dotfiles-agentic-maintenance/pkg/models"
)

func HomeDir() string {
	return os.Getenv("HOME")
}

func ExpandPath(p string) string {
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(HomeDir(), p[2:])
	}
	p = os.ExpandEnv(p)
	return p
}

func FileExists(p string) bool {
	expanded := ExpandPath(p)
	info, err := os.Stat(expanded)
	return err == nil && !info.IsDir()
}

func DirExists(p string) bool {
	expanded := ExpandPath(p)
	info, err := os.Stat(expanded)
	return err == nil && info.IsDir()
}

func ReadFileLines(filepath string) ([]string, error) {
	expanded := ExpandPath(filepath)
	data, err := os.ReadFile(expanded)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	return lines, nil
}

func RunCmd(name string, args []string, timeoutSec int) (int, string, string) {
	cmd := exec.Command(name, args...)
	stdoutPipe, _ := cmd.StdoutPipe()
	stderrPipe, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		return -1, "", err.Error()
	}

	done := make(chan bool, 2)
	var stdout, stderr strings.Builder

	go func() {
		io.Copy(&stdout, stdoutPipe)
		done <- true
	}()
	go func() {
		io.Copy(&stderr, stderrPipe)
		done <- true
	}()

	timer := time.NewTimer(time.Duration(timeoutSec) * time.Second)
	defer timer.Stop()

	for i := 0; i < 2; i++ {
		select {
		case <-done:
		case <-timer.C:
			cmd.Process.Kill()
			return -1, stdout.String(), "command timed out"
		}
	}
	cmd.Wait()

	return cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()
}

func DetectVersion(tool string) string {
	for _, flag := range []string{"--version", "-version", "version"} {
		rc, out, _ := RunCmd(tool, []string{flag}, 10)
		if rc == 0 && strings.TrimSpace(out) != "" {
			lines := strings.Split(out, "\n")
			return strings.TrimSpace(lines[0])
		}
	}
	return ""
}

func FindLineNumber(content string, pattern string) *int {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if re.MatchString(line) {
			ln := i + 1
			return &ln
		}
	}
	return nil
}

func FindFilesInDir(dir string, pattern string) []string {
	expanded := ExpandPath(dir)
	if !DirExists(dir) {
		return nil
	}
	matches, _ := filepath.Glob(filepath.Join(expanded, pattern))
	return matches
}

func SourceTraceNvim() []string {
	tmpFile := "/tmp/nvim_scriptnames.txt"
	rc, _, _ := RunCmd("nvim", []string{
		"--headless",
		"-c", fmt.Sprintf("redir! > %s", tmpFile),
		"-c", "scriptnames",
		"-c", "qa!",
	}, 15)

	sourced := []string{}
	if rc != 0 || !FileExists(tmpFile) {
		return sourced
	}

	data, err := os.ReadFile(tmpFile)
	if err != nil {
		return sourced
	}

	re := regexp.MustCompile(`^\s*\d+:\s+(.+)$`)
	for _, line := range strings.Split(string(data), "\n") {
		m := re.FindStringSubmatch(line)
		if m != nil {
			path := strings.TrimSpace(m[1])
			if !slices.Contains(sourced, path) {
				sourced = append(sourced, path)
			}
		}
	}
	os.Remove(tmpFile)
	return sourced
}

func SourceTraceZsh() []string {
	rc, out, err := RunCmd("zsh", []string{"-x", "-c", "exit"}, 10)
	sourced := []string{}
	var combined string
	if rc == 0 {
		combined = out
	} else {
		combined = err
	}

	re := regexp.MustCompile(`\bsource\s+(\S+)`)
	matches := re.FindAllStringSubmatch(combined, -1)
	for _, m := range matches {
		path := ExpandPath(m[1])
		if !slices.Contains(sourced, path) {
			sourced = append(sourced, path)
		}
	}

	re2 := regexp.MustCompile(`\.\s+(\S+)`)
	matches2 := re2.FindAllStringSubmatch(combined, -1)
	for _, m := range matches2 {
		path := ExpandPath(m[1])
		if !slices.Contains(sourced, path) {
			sourced = append(sourced, path)
		}
	}
	return sourced
}

func CheckSyntaxZsh(filepath string) (bool, string) {
	expanded := ExpandPath(filepath)
	rc, _, stderr := RunCmd("zsh", []string{"-n", expanded}, 10)
	return rc == 0, stderr
}

func CheckHealthNvim() string {
	rc, out, err := RunCmd("nvim", []string{
		"--headless",
		"-c", "checkhealth",
		"-c", "qa!",
	}, 30)
	if rc == 0 {
		return out
	}
	return err
}

func CheckSyntaxNvim(filepath string) (bool, string) {
	expanded := ExpandPath(filepath)
	rc, _, stderr := RunCmd("nvim", []string{
		"--headless",
		"-c", fmt.Sprintf("luafile %s", expanded),
		"-c", "qa!",
	}, 15)
	return rc == 0, stderr
}

func FindDeprecatedPatterns(content string, deprecatedList [][2]string) [][3]any {
	results := [][3]any{}
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		for _, entry := range deprecatedList {
			pattern := entry[0]
			re, err := regexp.Compile(pattern)
			if err != nil {
				continue
			}
			if re.MatchString(line) {
				ln := i + 1
				results = append(results, [3]any{ln, pattern, entry[1]})
			}
		}
	}
	return results
}

func FindDuplicateDefinitions(content string, patterns []string) map[string][]int {
	definitions := map[string][]int{}
	lines := strings.Split(content, "\n")
	for _, pattern := range patterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			continue
		}
		for i, line := range lines {
			m := re.FindStringSubmatch(line)
			if m != nil {
				name := ""
				if len(m) > 1 {
					name = m[1]
				} else {
					name = m[0]
				}
				definitions[name] = append(definitions[name], i+1)
			}
		}
	}
	result := map[string][]int{}
	for name, lines := range definitions {
		if len(lines) > 1 {
			result[name] = lines
		}
	}
	return result
}

func WriteReportJSON(report models.AgentReport, outputPath string) error {
	expanded := ExpandPath(outputPath)
	dir := filepath.Dir(expanded)
	os.MkdirAll(dir, 0755)
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(expanded, data, 0644)
}

func SeverityOrder(s models.Severity) int {
	switch s {
	case models.SeverityCritical:
		return 0
	case models.SeverityHigh:
		return 1
	case models.SeverityMedium:
		return 2
	case models.SeverityLow:
		return 3
	default:
		return 4
	}
}

func SortIssuesBySeverity(issues []models.Issue) {
	for i := 0; i < len(issues); i++ {
		for j := i + 1; j < len(issues); j++ {
			if SeverityOrder(issues[j].Severity) < SeverityOrder(issues[i].Severity) {
				issues[i], issues[j] = issues[j], issues[i]
			}
		}
	}
}

func SortIssueRefsBySeverity(refs []models.IssueRef) {
	for i := 0; i < len(refs); i++ {
		for j := i + 1; j < len(refs); j++ {
			if SeverityOrder(refs[j].Issue.Severity) < SeverityOrder(refs[i].Issue.Severity) {
				refs[i], refs[j] = refs[j], refs[i]
			}
		}
	}
}

func CompileRegex(pattern string) (*regexp.Regexp, error) {
	return regexp.Compile(pattern)
}
