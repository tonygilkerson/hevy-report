# Code Review Plan

## 1. Project Overview & Architecture

- **Tech Stack & Dependencies:** Go 1.27.4, standard library only (net/http, encoding/json, flag), testify for testing. External API: Hevy REST API (api.hevyapp.com).
- **Entry Points & Core Flow:** `cmd/hevy-report/main.go` → CLI parsing (`flag` package) → routing to `runRoutines`/`runWorkouts` → `internal/hevy.Client` API calls → `internal/report` formatting. Pagination handled via `fetchAllPages` in main or `FetchAllPages` in hevy package.
- **Current Quality Tooling:** Unit tests with `httptest` and `testdata/` fixtures (no live API calls). Uses testify assertions. No CI config found. Formatting: `gofmt`. Linting: `go vet`.

## 2. Review Phases (Ordered by Risk & Dependency)

### Phase 1: Core Domain Types & Data Models
**Target Files:**
- `internal/hevy/models.go`

**Focus Areas & Checklist:**
- Verify JSON tag consistency with actual API responses (`testdata/workouts.json`, `testdata/routines.json`)
- Check nullable fields are properly typed as pointers (e.g., `*int`, `*float64`, `*string`)
- Ensure all exposed struct fields have corresponding JSON tags
- Validate time.Time fields handle timezone parsing correctly
- Check for any unused or missing fields compared to API docs in `docs/models/`

### Phase 2: External API Client & HTTP Layer
**Target Files:**
- `internal/hevy/client.go`
- `internal/hevy/routines.go`
- `internal/hevy/workouts.go`
- `internal/hevy/paginate.go`

**Focus Areas & Checklist:**
- **Resource management:** Verify `defer resp.Body.Close()` on all HTTP responses (check for early returns before close)
- **Error handling:** Check error wrapping with `%w`, ensure `APIError` provides useful context
- **HTTP client configuration:** Timeout is set to 10s; verify this is appropriate and consistent
- **Authentication:** Confirm `api-key` header is set on all requests, never logged or exposed
- **Pagination logic:** Review `fetchAllPages` in main vs `FetchAllPages` in hevy—check for code duplication and consistency
- **Rate limiting:** Check if there's any retry/backoff logic (likely missing)
- **Context usage:** Verify `context.Context` is passed through all async operations and respects cancellation/timeout

### Phase 3: CLI Interface & Flag Parsing
**Target Files:**
- `cmd/hevy-report/main.go`

**Focus Areas & Checklist:**
- **Flag parsing errors:** Check that invalid flag values return descriptive errors (e.g., invalid `--units`, `--detail`)
- **Exit codes:** Verify appropriate exit codes for different failure modes (config error vs. API error)
- **Help text:** Ensure usage messages are clear and complete
- **Subcommand routing:** Check that unknown commands produce helpful error messages
- **Nil checks:** Verify `opts.Writer` is validated before use in helper functions
- **Duplicate code:** Review `fetchAllPages` function—should it be moved to a shared package?

### Phase 4: Report Formatting & Output
**Target Files:**
- `internal/report/report.go`

**Focus Areas & Checklist:**
- **Writer validation:** Check that nil writer is caught early in all public functions
- **Unit conversion:** Verify `kgToLbs` constant precision and rounding behavior
- **Detail levels:** Ensure all `DetailLevel` variants are handled in switch statements (no fallthrough bugs)
- **Edge cases:** Check handling of empty arrays, null fields, supersets (`SupersetId != nil && *SupersetId > 0`)
- **JSON output consistency:** Verify JSON encoding is stable and includes all relevant fields
- **String formatting:** Check for potential panics in `fmt.Sprintf` with nil pointers

### Phase 5: Tests & Edge Cases
**Target Files:**
- `internal/hevy/client_test.go`
- `internal/report/report_test.go`
- `testdata/*.json`

**Focus Areas & Checklist:**
- **Test coverage:** Check that all public functions have corresponding tests
- **Error case tests:** Verify tests cover error paths (HTTP errors, decode failures, nil writers)
- **Fixture accuracy:** Ensure `testdata/` files match actual API response structure
- **Table-driven tests:** Review test structure for clarity and maintainability
- **Mock server setup:** Check that `httptest.NewServer` is used correctly with proper cleanup (`defer server.Close()`)

## 3. Initial Red Flags & Questions

1. **Duplicate pagination logic:** `fetchAllPages` in `cmd/hevy-report/main.go` and `FetchAllPages` in `internal/hevy/paginate.go` do similar things—potential code duplication risk.

2. **Hardcoded API URL:** Base URL `"https://api.hevyapp.com/v1"` is hardcoded; consider making it configurable or at least documented.

3. **Missing context propagation:** HTTP client timeout is set but `context.Context` is not passed to `c.httpClient.Do(req)`—requests won't respect cancellation.

4. **Debug code remnants:** `internal/hevy/routines.go` has commented-out debug code (`dumpHTTPResponse`, `//AEGDEBUG`) that should be cleaned up or removed.

5. **Nil pointer dereference risk:** In `FormatSet`, `set.Index != nil` check is present but comments say "non nill default"—verify logic is correct.

6. **Unused struct fields:** `Exercise` has `exercise_template_id` in testdata but not in `models.go`; `Set` has `rpe` field missing.

7. **No rate limiting:** Hevy API likely has rate limits; no retry/backoff logic visible.

8. **Incomplete error messages:** Some errors use `resp.Status` instead of body content (e.g., in `GetRoutines`).

## 4. Suggested Execution Workflow

1. **Phase 1 first:** Validate data models against test fixtures—catches fundamental API contract issues early.
2. **Run tests after Phase 1:** `go test ./...` to ensure model changes don't break parsing.
3. **Phase 2 (API client):** Focus on HTTP safety patterns and error handling; verify all responses are properly closed.
4. **Phase 3 (CLI):** Test flag parsing edge cases manually with invalid inputs.
5. **Phase 4 (reporting):** Verify unit conversion accuracy and detail level rendering.
6. **Phase 5 (tests):** Ensure comprehensive coverage, especially for error paths.
7. **Final validation:** Run `go vet ./... && gofmt -l .` and manual CLI testing with real API key if available.
