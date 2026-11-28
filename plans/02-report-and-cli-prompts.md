# Prompt

Give Pi each prompt one at a time. Be sure enter the `/new` command before each prompt to start a fresh session.

## Prompt 1

Read the following:

* plans/02-report-and-cli.md
* docs/cli-design.md
* internal/hevy/models.go
* internal/hevy/routines.go
* internal/hevy/workouts.go

Then perform the following tasks:

* Implement only Step 1 in `internal/report/`.
* Import `github.com/tonygilkerson/hevy-report/internal/hevy` and use `hevy.*` types directly do not redefine those models or create extra JSON wrapper structs.
* Return an error if `opts.Writer` is nil.
* Stop once `go build ./internal/report` succeeds.

## Prompt 2

Read the following:

* plans/02-report-and-cli.md
* docs/cli-design.md
* internal/hevy/models.go
* internal/hevy/routines.go
* internal/hevy/workouts.go

Then perform the following tasks:

* Implement only Step 2 in `internal/report/`.
* Stop once `go build ./internal/report` succeeds.

## Prompt 3

Read the following:

- plans/02-report-and-cli.md
- docs/cli-design.md
- internal/report/
- internal/hevy/models.go

Implement only Step 3 in `internal/report/`. Follow these guidelines for the tests:

- Use small test fixture helpers (e.g., `baseRoutine`, `baseWorkout`) instead of repeating large struct literals in every table case.
- Validate `--json` output by unmarshaling the output buffer with `encoding/json` and checking key fields, rather than substring checks.
- Assert concrete expected text output (such as unit labels `lbs`/`kg`, detail levels, nullable set fields, folder names, and workout titles) rather than only checking `buf.Len() > 0`.
- Include an error test case when `opts.Writer` is nil.

Stop once `go test -v ./internal/report` succeeds.

## Prompt 4

Read the following:

* plans/02-report-and-cli.md
* docs/cli-design.md

Then perform the following tasks:

* Implement only Step 4 in `internal/cmd/`.
