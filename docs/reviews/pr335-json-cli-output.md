# Code Review: PR #335 — JSON CLI Output (`--json` flag)

**Source:** dlorenc/multiclaude#335
**Reviewed by:** Gemini + nice-badger agent
**Date:** 2026-02-28

## Summary

PR #335 adds a `--json` flag to the multiclaude CLI that outputs command schemas as JSON. This enables machine-readable/LLM-friendly output from help commands.

**Changes:** 212 lines across `internal/cli/cli.go` and `internal/cli/cli_test.go`

## Scope Check

**In scope.** The `--json` flag enhances the terminal-native CLI interface without adding web dashboards or REST APIs. Supports LLM integration which aligns with the project's purpose as a Claude Code orchestrator.

## Findings

### 1. Test Coverage Gap — JSON output content not validated (Medium)

`TestHelpJSON` only checks that `cli.Execute([]string{"--json"})` doesn't error. It does **not** capture or validate the actual JSON written to stdout. The `toSchema` conversion is well-tested separately in `TestCommandSchemaConversion`, but the integration path (CLI args → JSON output) lacks content assertions.

**Recommendation:** Capture stdout and unmarshal the JSON to validate structure. Example:
```go
r, w, _ := os.Pipe()
os.Stdout = w
cli.Execute([]string{"--json"})
w.Close()
out, _ := io.ReadAll(r)
var schema CommandSchema
json.Unmarshal(out, &schema)
// assert schema.Name, etc.
```

### 2. Flag order sensitivity (Low)

`multiclaude --json --help` and `multiclaude --help --json` both work but take different code paths. The first hits the `args[0] == "--json"` check; the second hits `args[0] == "--help"` then parses `--json` from remaining flags. Both produce the same output, so this is a style/consistency issue, not a bug.

### 3. ParseFlags error handling — NOT an issue

Gemini flagged `ParseFlags` error return being ignored, but `ParseFlags` in this codebase returns `(map[string]string, []string)` — no error return. This is consistent with all 20+ existing call sites. No issue here.

### 4. Duplicate flag-check logic (Low, Optional)

The `--help`/`--json` checks are duplicated between `Execute()` (top-level) and `executeCommand()` (subcommand-level). Minor DRY opportunity if more top-level flags are added in the future.

### 5. Internal command filtering — Good

`toSchema()` correctly skips subcommands prefixed with `_`, keeping the public JSON schema clean. Well-tested.

### 6. Backward compatibility — No issues

- `showHelp(false)` and `showCommandHelp(cmd, false)` preserve existing text output
- All internal call sites updated in the diff
- New flag is purely additive

## Verdict

**Approve with minor suggestion.** The implementation is clean, well-structured, and follows existing codebase patterns. The only actionable item is improving test assertions on JSON output content (Finding #1). The rest are minor observations.

## Integration Notes for PR #18

PR #18 bundles this with 4 other upstream PRs and adds 142 lines of additional test coverage for cli_test.go. The JSON flag changes should merge cleanly as they're self-contained in `Execute()`, `executeCommand()`, `showHelp()`, and `showCommandHelp()`.
