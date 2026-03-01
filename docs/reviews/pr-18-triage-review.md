# PR #18 Review: pr-triage

**Reviewer:** swift-badger (Claude) + Gemini second opinion
**Date:** 2026-02-28
**PR:** https://github.com/whitmo/multiclaude/pull/18
**Status:** Request Changes

## Summary

PR #18 claims to merge "5 clean PRs from upstream" but actually contains a full upstream sync: 99 commits, 91 files changed, 17,183 insertions, 5,535 deletions.

## Scope Analysis

| Claimed | Actual |
|---------|--------|
| 5 upstream PRs | 99 commits from full upstream history |
| ~659 lines of tests | 17,183 additions / 5,535 deletions |
| 3 test files | 91 files changed |

Only 7 of 99 commits relate to the 5 claimed PRs. The other 92 include:
- Full CLI noun-group restructuring
- Fork-aware workflow (#267, #274-#276)
- Agent definitions infrastructure (#236-#240)
- Task management (#313)
- CI changes (golangci-lint, gofmt)
- Repo lifecycle commands (#315-#317)

## Test Results

- Build: PASS
- 24/25 test packages: PASS
- pkg/tmux: 2 flaky tests (pre-existing)

## Code Quality Findings

### Good
- `periodicLoop` helper reduces daemon loop duplication
- `startAgentWithConfig` consolidates agent startup
- `socket.SuccessResponse`/`ErrorResponse` standardize API responses
- Error messages updated for new CLI structure

### Concerns
1. **Fragile type inference** — `handleSpawnAgent` uses `strings.Contains(name, "review")` to determine agent type
2. **Removed crash notification** — `notifySupervisorOfCrash` removed without replacement
3. **Removed selective wake** — `agentHasWork` check removed; all agents woken uniformly
4. **Removed cleanup** — `DeleteBranch` and `RemoveAll(agentConfigDir)` removed from agent teardown
5. **PID=0 in test mode** — `MULTICLAUDE_TEST_MODE=1` skips Claude startup, leaves PID at 0

## Recommendation

Split into:
1. Full upstream sync PR (with accurate description)
2. Focused 5-PR cherry-pick (matching current description)

Address code concerns before merging.
