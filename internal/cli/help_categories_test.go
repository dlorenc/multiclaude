package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/dlorenc/multiclaude/pkg/config"
)

// newMinimalCLI creates a CLI without needing a daemon (just for inspecting command structure).
func newMinimalCLI(t *testing.T) *CLI {
	t.Helper()
	tmpDir := t.TempDir()
	paths := &config.Paths{
		Root:       tmpDir,
		DaemonSock: tmpDir + "/daemon.sock",
		DaemonPID:  tmpDir + "/daemon.pid",
		DaemonLog:  tmpDir + "/daemon.log",
		StateFile:  tmpDir + "/state.json",
		ReposDir:   tmpDir + "/repos",
	}
	return NewWithPaths(paths)
}

// captureStdout captures stdout output from a function.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestAllCommandsHaveCategory(t *testing.T) {
	cli := newMinimalCLI(t)

	validCategories := map[string]bool{
		"daemon": true,
		"repo":   true,
		"agent":  true,
		"comm":   true,
		"maint":  true,
		"meta":   true,
	}

	for name, cmd := range cli.rootCmd.Subcommands {
		// Skip internal commands
		if strings.HasPrefix(name, "_") {
			continue
		}
		// Hidden commands may inherit category from their source, but should still have one
		if cmd.Category == "" && !cmd.Hidden {
			t.Errorf("visible command %q has no category assigned", name)
		}
		if cmd.Category != "" && !validCategories[cmd.Category] {
			t.Errorf("command %q has unknown category %q", name, cmd.Category)
		}
	}
}

func TestHiddenCommandsExcludedFromHelp(t *testing.T) {
	cli := newMinimalCLI(t)

	// Collect which commands are hidden
	hiddenCmds := []string{}
	for name, cmd := range cli.rootCmd.Subcommands {
		if cmd.Hidden {
			hiddenCmds = append(hiddenCmds, name)
		}
	}

	if len(hiddenCmds) == 0 {
		t.Fatal("expected at least one hidden command, found none")
	}

	// Capture help output
	output := captureStdout(t, func() {
		cli.showHelp()
	})

	// Extract only the categorized sections (after QUICK START, starting from DAEMON:)
	daemonIdx := strings.Index(output, "DAEMON:")
	if daemonIdx == -1 {
		t.Fatal("missing DAEMON: header in help output")
	}
	categorizedSection := output[daemonIdx:]

	// Verify hidden commands are NOT listed in the categorized command sections
	for _, name := range hiddenCmds {
		// Check that the hidden command name doesn't appear as a command entry
		// in the categorized sections (format: "  %-15s description")
		entry := fmt.Sprintf("  %-15s", name)
		if strings.Contains(categorizedSection, entry) {
			t.Errorf("hidden command %q should not appear in categorized help output, but found entry %q", name, entry)
		}
	}
}

func TestExpectedHiddenCommands(t *testing.T) {
	cli := newMinimalCLI(t)

	// These commands should be hidden (backward-compat aliases)
	expectedHidden := []string{"start", "init", "list", "history", "work", "attach"}

	for _, name := range expectedHidden {
		cmd, ok := cli.rootCmd.Subcommands[name]
		if !ok {
			t.Errorf("expected hidden command %q not found in root commands", name)
			continue
		}
		if !cmd.Hidden {
			t.Errorf("command %q should be Hidden=true (backward-compat alias), but is visible", name)
		}
	}
}

func TestHiddenCommandsStillExecutable(t *testing.T) {
	// Verify hidden commands are still registered and routable (just not displayed)
	cli := newMinimalCLI(t)

	hiddenCmds := []string{}
	for name, cmd := range cli.rootCmd.Subcommands {
		if cmd.Hidden {
			hiddenCmds = append(hiddenCmds, name)
		}
	}

	for _, name := range hiddenCmds {
		cmd, ok := cli.rootCmd.Subcommands[name]
		if !ok {
			t.Errorf("hidden command %q is not registered", name)
			continue
		}
		// It should have either a Run function or Subcommands (indicating it's routable)
		if cmd.Run == nil && len(cmd.Subcommands) == 0 {
			t.Errorf("hidden command %q has no Run function and no Subcommands - not executable", name)
		}
	}
}

func TestCategorizedHelpFormat(t *testing.T) {
	cli := newMinimalCLI(t)

	output := captureStdout(t, func() {
		cli.showHelp()
	})

	// Verify QUICK START section is present
	if !strings.Contains(output, "QUICK START:") {
		t.Error("help output missing QUICK START section")
	}

	// Verify all expected category headers appear in order
	expectedHeaders := []string{
		"DAEMON:",
		"REPOSITORIES:",
		"AGENTS:",
		"COMMUNICATION:",
		"MAINTENANCE:",
		"META:",
	}

	lastIdx := -1
	for _, header := range expectedHeaders {
		idx := strings.Index(output, header)
		if idx == -1 {
			t.Errorf("help output missing category header %q", header)
			continue
		}
		if idx <= lastIdx {
			t.Errorf("category header %q appears before a preceding category (out of order)", header)
		}
		lastIdx = idx
	}

	// Verify footer
	if !strings.Contains(output, "Run 'multiclaude <command> --help' for details.") {
		t.Error("help output missing footer with usage hint")
	}
}

func TestCategoryCommandAssignment(t *testing.T) {
	cli := newMinimalCLI(t)

	// Expected visible commands per category
	expectedByCategory := map[string][]string{
		"daemon": {"daemon", "stop-all"},
		"repo":   {"repo", "config"},
		"agent":  {"worker", "workspace", "agent", "claude", "review", "agents"},
		"comm":   {"message"},
		"maint":  {"status", "cleanup", "repair", "refresh", "logs"},
		"meta":   {"docs", "bug", "diagnostics", "version"},
	}

	for category, expectedCmds := range expectedByCategory {
		for _, cmdName := range expectedCmds {
			cmd, ok := cli.rootCmd.Subcommands[cmdName]
			if !ok {
				t.Errorf("expected command %q in category %q not found", cmdName, category)
				continue
			}
			if cmd.Category != category {
				t.Errorf("command %q: expected category %q, got %q", cmdName, category, cmd.Category)
			}
			if cmd.Hidden {
				t.Errorf("command %q in category %q should not be hidden", cmdName, category)
			}
		}
	}
}

func TestVisibleCommandsAppearInHelpOutput(t *testing.T) {
	cli := newMinimalCLI(t)

	output := captureStdout(t, func() {
		cli.showHelp()
	})

	// All visible (non-hidden, non-underscore) commands should appear
	for name, cmd := range cli.rootCmd.Subcommands {
		if cmd.Hidden || strings.HasPrefix(name, "_") {
			continue
		}
		if !strings.Contains(output, name) {
			t.Errorf("visible command %q not found in help output", name)
		}
	}
}

func TestHelpOutputContainsDescriptions(t *testing.T) {
	cli := newMinimalCLI(t)

	output := captureStdout(t, func() {
		cli.showHelp()
	})

	// Each visible command's description should appear in the output
	for name, cmd := range cli.rootCmd.Subcommands {
		if cmd.Hidden || strings.HasPrefix(name, "_") {
			continue
		}
		if cmd.Description == "" {
			t.Errorf("visible command %q has empty description", name)
			continue
		}
		if !strings.Contains(output, cmd.Description) {
			t.Errorf("visible command %q description %q not found in help output", name, cmd.Description)
		}
	}
}

func TestSubcommandHelpHidesHiddenSubcommands(t *testing.T) {
	cli := newMinimalCLI(t)

	// The daemon _run command should be hidden from daemon --help
	daemonCmd := cli.rootCmd.Subcommands["daemon"]
	if daemonCmd == nil {
		t.Fatal("daemon command not found")
	}

	output := captureStdout(t, func() {
		cli.showCommandHelp(daemonCmd)
	})

	if strings.Contains(output, "_run") {
		t.Error("internal _run command should not appear in daemon help output")
	}

	// But real subcommands should
	for _, expected := range []string{"start", "stop", "status", "logs"} {
		if !strings.Contains(output, expected) {
			t.Errorf("daemon help should show subcommand %q", expected)
		}
	}
}

func TestRootCommandHelpRedirects(t *testing.T) {
	cli := newMinimalCLI(t)

	// showCommandHelp on root cmd should produce the categorized help (same as showHelp)
	rootOutput := captureStdout(t, func() {
		cli.showCommandHelp(cli.rootCmd)
	})

	helpOutput := captureStdout(t, func() {
		cli.showHelp()
	})

	if rootOutput != helpOutput {
		t.Error("showCommandHelp(rootCmd) should produce same output as showHelp()")
	}
}

func TestNoEmptyCategories(t *testing.T) {
	cli := newMinimalCLI(t)

	output := captureStdout(t, func() {
		cli.showHelp()
	})

	// Each category header should be followed by at least one command entry
	headers := []string{"DAEMON:", "REPOSITORIES:", "AGENTS:", "COMMUNICATION:", "MAINTENANCE:", "META:"}

	for _, header := range headers {
		idx := strings.Index(output, header)
		if idx == -1 {
			continue // Already tested elsewhere
		}
		// Get the text after the header until the next header or end
		after := output[idx+len(header):]
		nextHeaderIdx := len(after)
		for _, other := range headers {
			if other == header {
				continue
			}
			if i := strings.Index(after, other); i != -1 && i < nextHeaderIdx {
				nextHeaderIdx = i
			}
		}
		section := after[:nextHeaderIdx]
		// Should contain at least one "  <command>" entry (indented with 2 spaces)
		lines := strings.Split(section, "\n")
		hasEntry := false
		for _, line := range lines {
			if strings.HasPrefix(line, "  ") && strings.TrimSpace(line) != "" {
				hasEntry = true
				break
			}
		}
		if !hasEntry {
			t.Errorf("category %q has no command entries", header)
		}
	}
}

func TestCommandsWithinCategorySorted(t *testing.T) {
	cli := newMinimalCLI(t)

	output := captureStdout(t, func() {
		cli.showHelp()
	})

	headers := []string{"DAEMON:", "REPOSITORIES:", "AGENTS:", "COMMUNICATION:", "MAINTENANCE:", "META:"}

	for i, header := range headers {
		idx := strings.Index(output, header)
		if idx == -1 {
			continue
		}
		after := output[idx+len(header):]

		// Find end of this section (next header or "Run '" footer)
		endIdx := len(after)
		for _, other := range headers[i+1:] {
			if j := strings.Index(after, other); j != -1 && j < endIdx {
				endIdx = j
			}
		}
		if j := strings.Index(after, "Run '"); j != -1 && j < endIdx {
			endIdx = j
		}
		section := after[:endIdx]

		// Extract command names from the section
		var names []string
		for _, line := range strings.Split(section, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.Fields(line)
			if len(parts) >= 1 {
				names = append(names, parts[0])
			}
		}

		// Verify alphabetical order
		for j := 1; j < len(names); j++ {
			if names[j] < names[j-1] {
				t.Errorf("commands in %q are not sorted: %q comes after %q", header, names[j], names[j-1])
			}
		}
	}
}

func TestQuickStartSection(t *testing.T) {
	cli := newMinimalCLI(t)

	output := captureStdout(t, func() {
		cli.showHelp()
	})

	// Quick start should have the 4 key commands
	quickStartEntries := []string{
		"repo init",
		"start",
		"worker",
		"status",
	}

	for _, entry := range quickStartEntries {
		if !strings.Contains(output, entry) {
			t.Errorf("QUICK START section should mention %q", entry)
		}
	}

	// Quick start should appear before the first category
	qsIdx := strings.Index(output, "QUICK START:")
	daemonIdx := strings.Index(output, "DAEMON:")
	if qsIdx == -1 || daemonIdx == -1 {
		t.Fatal("missing QUICK START or DAEMON header")
	}
	if qsIdx >= daemonIdx {
		t.Error("QUICK START should appear before DAEMON category")
	}
}

func TestInternalCommandsExcluded(t *testing.T) {
	cli := newMinimalCLI(t)

	output := captureStdout(t, func() {
		cli.showHelp()
	})

	// Commands starting with _ should never appear
	for name := range cli.rootCmd.Subcommands {
		if strings.HasPrefix(name, "_") {
			if strings.Contains(output, name) {
				t.Errorf("internal command %q should not appear in help output", name)
			}
		}
	}
}

func TestLongDescriptionInSubcommandHelp(t *testing.T) {
	cli := newMinimalCLI(t)

	// repo hibernate has a LongDescription
	repoCmd := cli.rootCmd.Subcommands["repo"]
	if repoCmd == nil {
		t.Fatal("repo command not found")
	}
	hibernateCmd := repoCmd.Subcommands["hibernate"]
	if hibernateCmd == nil {
		t.Fatal("repo hibernate command not found")
	}
	if hibernateCmd.LongDescription == "" {
		t.Fatal("hibernate command should have a LongDescription")
	}

	output := captureStdout(t, func() {
		cli.showCommandHelp(hibernateCmd)
	})

	if !strings.Contains(output, "STOPS ALL TOKEN CONSUMPTION") {
		t.Error("hibernate help should show LongDescription content")
	}
}
