# PR-Triage-B2 Opportunities & Simplification Report

**Branch:** `origin/pr-triage-b2` vs `upstream/main`
**Scope:** 16 files, +2153/-127 lines
**Reviewed by:** Gemini + Claude Code deep analysis
**Date:** 2026-02-28

---

## Executive Summary

The branch merges 8 PRs (#289, #308, #333, #337, #338, #339, #341, plus tests). The biggest concern is **duplicated orchestration logic** between CLI and daemon for repair/agent-creation. There's also a confirmed **display bug**, **dead code**, a **stale proposal doc**, and a **phantom skill reference** in the worker template.

---

## Critical Issues

### 1. BUG: Token warning message never displayed
- **File:** `internal/cli/cli.go` (systemStatus function, around the token warning block)
- **What:** `format.Dimmed("  Stop token usage: multiclaude repo hibernate --all")` returns a string but never prints it. The next line is `fmt.Println()` which prints blank.
- **Fix:** Wrap in `fmt.Println(...)`
- **Effort:** Trivial

### 2. Phantom skill reference in worker template
- **File:** `internal/templates/agent-templates/worker.md`
- **What:** PR #341 added guidance telling workers to use `sc:index-repo` for "94% token reduction". This skill is not part of the multiclaude codebase — it appears to be an assumption about a specific user's environment. Workers spawned in environments without this skill will see confusing, incorrect advice.
- **Fix:** Remove or gate behind environment detection. At minimum, soften to "if available" language.
- **Effort:** Trivial

---

## High-Severity: Duplicated Logic (CLI vs Daemon)

### 3. `ensureCoreAgents` duplicated across layers
- **CLI:** `internal/cli/cli.go` — `ensureCoreAgents()` + `createCoreAgent()` (~142 lines combined)
- **Daemon:** `internal/daemon/daemon.go` — `ensureCoreAgents()` + `spawnCoreAgent()` (~68 lines combined)
- **What:** Both implement identical decision logic (check supervisor, determine fork mode, conditionally create merge-queue or pr-shepherd). But spawning differs: CLI manually orchestrates tmux/prompts/claude-binary (~87 lines), daemon delegates to `handleRestartAgent()` (~13 lines).
- **Risk:** If agent creation logic changes, two codepaths must be updated. CLI version is 2x more complex than daemon version for no clear reason.
- **Fix:** CLI `repair` should delegate to daemon when daemon is running. Local repair (daemon-off) could share extracted helpers.
- **Effort:** Medium

### 4. `ensureDefaultWorkspace` duplicated across layers
- **CLI:** `internal/cli/cli.go` — 107 lines
- **Daemon:** `internal/daemon/daemon.go` — 141 lines
- **What:** Nearly identical workspace creation logic with subtle differences in prompt handling (CLI uses `c.writePromptFile()`, daemon manually calls `prompts.GetPrompt()` + `os.WriteFile()`). Different error handling strategies.
- **Risk:** Same as above — divergence over time.
- **Fix:** Extract shared `WorkspaceCreator` or have CLI delegate to daemon.
- **Effort:** Medium

### 5. Prompt file writing inconsistency
- **CLI `createCoreAgent`:** Uses `c.writePromptFile()` / `c.writeMergeQueuePromptFile()` helpers (switch on agent type)
- **Daemon `ensureDefaultWorkspace`:** Directly calls `prompts.GetPrompt()` + raw `os.WriteFile()`
- **What:** Two different patterns for the same operation — one uses helpers, one goes raw.
- **Fix:** Standardize on one pattern. The CLI helper approach is cleaner.
- **Effort:** Small

---

## Medium-Severity

### 6. Dead code: `workerCount` variable removed but logic remnants
- **File:** `internal/cli/cli.go` (systemStatus)
- **What:** The diff removes `workerCount` and `coreAgents` variables and the line that printed them (`fmt.Printf("      Agents: %d core, %d workers\n", coreAgents, workerCount)`), replacing with richer `core_agents`/`worker_names` arrays from daemon response. This is correct, but verify the new code path fully replaces the old display — the removed variables suggest the refactor may be incomplete.
- **Effort:** Small (verify and clean)

### 7. Stale proposal document checked in
- **File:** `docs/CLI_RESTRUCTURE_PROPOSAL.md` (323 lines)
- **What:** Status says "Draft proposal for discussion." Parts of this proposal are already implemented in this branch (categorized help, hidden aliases). The document will become stale quickly.
- **Fix:** Either move to `.github/ADRs/` with "Status: Partially Implemented", or delete and reference in PR description instead.
- **Effort:** Trivial

### 8. `verify-docs` workflow references Go 1.25
- **File:** `.github/workflows/verify-docs.yml`
- **What:** `go-version: '1.25'` — verify this matches the project's go.mod requirement. Go 1.25 doesn't exist as of early 2026; this might be aspirational or a typo for 1.24 or 1.23.
- **Fix:** Check go.mod and align.
- **Effort:** Trivial

### 9. Hidden alias registration boilerplate
- **File:** `internal/cli/cli.go` (registerCommands)
- **What:** Four identical copy-set-hidden-assign blocks for `init`, `list`, `history`, `work`:
  ```go
  initAlias := *repoCmd.Subcommands["init"]
  initAlias.Hidden = true
  c.rootCmd.Subcommands["init"] = &initAlias
  ```
- **Fix:** Extract `registerHiddenAlias(name, source, target)` helper.
- **Effort:** Small

---

## Low-Severity / Quick Wins

### 10. Double branch cleanup passes
- **File:** `internal/cli/cli.go` (localCleanup)
- **What:** `cleanupOrphanedBranchesWithPrefix` called twice — once for `"multiclaude/"`, once for `"work/"` (legacy prefix migration).
- **Fix:** Acceptable for now. Add TODO to remove `"work/"` pass after migration period.
- **Effort:** Trivial (add comment)

### 11. `refresh` command: direct git ops in CLI vs daemon
- **File:** `internal/cli/cli.go` (refreshAgentWorktree)
- **What:** When running inside an agent worktree, the CLI performs git operations directly (fetch, rebase, stash) bypassing daemon. This is intentional for performance but means agent refreshes aren't logged by daemon.
- **Fix:** Acceptable trade-off. Consider adding daemon notification after direct refresh completes.
- **Effort:** Small (optional)

### 12. Test coverage gap: no daemon repair tests
- **File:** `internal/daemon/handlers_test.go`
- **What:** Tests added for `handleListRepos` enriched response, but no tests for `handleRepairState`, `ensureCoreAgents`, or `ensureDefaultWorkspace` on the daemon side. All repair tests are CLI-side only.
- **Fix:** Add daemon repair unit tests.
- **Effort:** Medium

---

## Summary Table

| # | Issue | Severity | Effort | Category |
|---|-------|----------|--------|----------|
| 1 | Token warning never printed | **Critical** | Trivial | Bug |
| 2 | Phantom `sc:index-repo` skill in worker template | **Critical** | Trivial | Bad Advice |
| 3 | Duplicate `ensureCoreAgents` CLI/daemon | High | Medium | Redundancy |
| 4 | Duplicate `ensureDefaultWorkspace` CLI/daemon | High | Medium | Redundancy |
| 5 | Inconsistent prompt file writing | Medium | Small | Consistency |
| 6 | Dead code remnants in systemStatus | Medium | Small | Dead Code |
| 7 | Stale proposal doc in repo | Medium | Trivial | Docs |
| 8 | Go 1.25 in CI workflow | Medium | Trivial | Config |
| 9 | Boilerplate hidden alias registration | Low | Small | Simplification |
| 10 | Double branch cleanup passes | Low | Trivial | Migration Debt |
| 11 | Direct git ops bypass daemon logging | Low | Small | Architecture |
| 12 | No daemon repair tests | Medium | Medium | Testing |

---

## Recommended Priority

1. **Fix the bug** (#1) — users are missing actionable advice
2. **Fix phantom skill** (#2) — misleading workers
3. **Archive proposal doc** (#7) — already stale
4. **Fix Go version** (#8) — CI may break
5. **Address duplication** (#3, #4, #5) — biggest maintenance risk, but medium effort
6. **Everything else** — nice-to-haves for future cleanup
