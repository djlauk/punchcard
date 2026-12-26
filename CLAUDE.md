# Working on punchcard

punchcard is a command line time tracker written in Go, with a web view in
progress. `SPEC.md` describes the goals and the outline of the web view;
`docs/milestone-NN.md` holds the details of each milestone.

## Communication

- Report back with short summaries: what changed, how it was tested, what
  is left. No long recaps.
- Ask before decisions that are the user's to make, and give a
  recommendation with the question.
- Ask before anything that leaves the machine: pushing, commenting on
  issues, publishing.

## Work style

- Always work on a branch, never on `master`. The user lands branches
  (`git land <branch>`) and pushes.
- Keep the scope minimal: no extra config options, fallbacks or features
  beyond what was asked.
- Conventional commits (`feat(web): ...`, `fix(data): ...`). Reference
  issues in the footer (`Closes #16`), so they show up in the changelog.
- Edit files with the edit tool, not with scripts. Keep shell commands short
  and simple; no `cd ... &&` chains. Python only via `uv run python`.
- New files get an SPDX header:
  `SPDX-FileCopyrightText: <year> Daniel J. Lauk <djlauk@users.noreply.github.com>`
  and `SPDX-License-Identifier: GPL-3.0-or-later`.
- Code, comments, docs and user interface are in English.

## Code layout

- `cmd/`: CLI commands: flag handling and output only.
- `data/`: the data file, entries, projects and all checks.
- `report/`: periods, rounding, summaries, daily totals.
- `templates/`: weekly templates from the config file.
- `timeinput/`: days and times as typed, with short forms (`815`, `-1`).
- `server/`: the web view's HTTP server: API, live updates, protection.
- `web/`: the web view frontend (Svelte 5, runes only, TypeScript).
- `webui/`: embeds the frontend build into the binary.

The CLI and the web view share the logic in `data/`, `report/`,
`templates/` and `timeinput/`, so both always give the same results.

## Data

- The data file is the user's work log: existing files must keep working
  when the format changes (e.g. entries without an id get one when read).
- Times are stored exactly; rounding is only applied in reports.

## Checks

- `go vet ./...` and `go test ./...` must pass. With the web view:
  `go tool task check` runs all checks, frontend included.
- Tests must not depend on the machine's time zone: use fixed zones,
  `time/tzdata`, and calendar arithmetic (`AddDate`), not multiples of 24h.
- Frontend: `npm --prefix web ...`, builds via `go tool task ...`.

## Releases

The user releases with `scripts/release.sh X.Y.Z` (or `release.ps1`) and
pushes the tag; the release workflow builds the binaries.
