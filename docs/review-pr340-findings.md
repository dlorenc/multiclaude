# Code Review: Upstream PR #340 — Structured Error Constructors

**PR**: https://github.com/dlorenc/multiclaude/pull/340
**Reviewed by**: Gemini (via `gemini -p`) + manual analysis
**Date**: 2026-02-28

## Summary

PR #340 adds 17 new error constructors to `internal/errors/errors.go` and
converts ~50 `fmt.Errorf` calls in `internal/cli/cli.go` to use structured
`CLIError` values with categories and actionable suggestions. This aligns
with the P0 roadmap item: "Clear error messages."

**Files changed**: 2 (`internal/errors/errors.go`, `internal/cli/cli.go`)
**+235 / -65 lines**

## Findings

### Positive

1. **Thorough conversion**: All `fmt.Errorf` calls in the refactored
   sections were converted to structured errors. No raw errors left behind.

2. **Good constructor naming**: Names like `StateLoadFailed`,
   `PromptWriteFailed`, `ClaudeStartFailed` are descriptive and follow
   Go conventions.

3. **Actionable suggestions**: Every error constructor includes a
   `Suggestion` field telling users what to try next. This is the main
   UX win.

4. **Proper error wrapping**: `CLIError` implements `Unwrap()`, so
   `errors.Is` and `errors.As` work correctly through the chain.

5. **Consistent categorization**: Uses `CategoryConfig`, `CategoryRuntime`,
   `CategoryUsage`, `CategoryNotFound` appropriately across all constructors.

### Issues Found

#### Critical: Duplicate constructor definitions with different signatures

PR #340 defines constructors that already exist in our fork's `errors.go`
with **different signatures**:

| Constructor | Our fork (PR #11) | Upstream PR #340 |
|---|---|---|
| `InvalidWorkspaceName` | `(reason string)` | `(name, reason string)` |
| `WorkspaceAlreadyExists` | `CategoryRuntime` | `CategoryConfig` |
| `LogFileNotFound` | Same signature, different suggestion text | Same |
| `InvalidDuration` | Same signature, different suggestion text | Same |

**Impact**: Applying PR #340 as-is to our fork would cause compile errors
or behavior changes. The merge commit (`a03d3ea`) resolved this by keeping
our fork's versions.

**Call site mismatch**: PR #340's CLI changes call `InvalidWorkspaceName(name, reason)`
with 2 params, but our codebase's constructor takes 1 param. The CLI in our
fork correctly uses the 1-param version.

#### Minor: Verbose string-to-error wrapping

In several places, `resp.Error` (a string) is wrapped via
`fmt.Errorf("%s", resp.Error)` to create an `error` for the `Cause` field:

```go
errors.AgentRegistrationFailed("repository", fmt.Errorf("%s", resp.Error))
```

This works but is slightly verbose. Could use `errors.New(resp.Error)` from
the standard library or add a string-accepting variant of the constructor.

#### Minor: Category inconsistency for `WorkspaceAlreadyExists`

PR #340 uses `CategoryConfig` (a workspace that already exists is a config
state issue), while our fork uses `CategoryRuntime`. Both are defensible,
but the category affects the error prefix shown to users:
- `CategoryConfig` → "Configuration error: ..."
- `CategoryRuntime` → "Error: ..."

### Recommendations

1. **No action needed for merge conflicts** — already resolved in `a03d3ea`.

2. **Consider updating `InvalidWorkspaceName` to include the name** in the
   error message (PR #340's 2-param version provides better context:
   `"invalid workspace name 'foo': cannot be empty"` vs
   `"invalid workspace name: cannot be empty"`).

3. **Consider standardizing** the `WorkspaceAlreadyExists` category to
   `CategoryConfig` to match upstream.

4. **Consider adding a string-accepting helper** for `AgentRegistrationFailed`
   to avoid `fmt.Errorf("%s", str)` verbosity.

## Verdict

PR #340 is a solid improvement to error UX. The structured error approach is
well-designed and the conversion is thorough. The main risk for integration
is the duplicate constructor definitions with different signatures, which
has already been resolved in our merge. The minor issues above are
opportunities, not blockers.
