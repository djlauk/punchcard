# punchcard

A simple CLI for tracking time.

## Installation

Download `punchcard.exe` (Windows) or `punchcard-linux-amd64` (Linux) from the [latest release](https://github.com/djlauk/punchcard/releases/latest), and put it somewhere on your `PATH`.
`SHA256SUMS` lists the checksums for verifying the download.

## Getting started

Create a configuration file in `$HOME/.punchcard.yaml`:

```yaml
# ~/.punchcard.yaml
# configuration for punchcard
storage:
  data: ~/punchcard/data.yaml

report:
  # round start and end times in reports to the nearest multiple of this duration
  # (times are always recorded exactly; use `report ... --exact` to see them)
  # for details on the format see https://pkg.go.dev/time#ParseDuration
  roundTo: 15m

# optional: weekly recurring entries, see `punchcard template apply --help`
templates:
  workweek:
    - weekday: monday
      start: "07:15"
      end: "07:30"
      project: work.teaching
      message: setup classroom
      reference: room 12   # optional
```

Run the commands for instructions and/or examples:

```
punchcard help

punchcard examples
```

## Web view

For those who prefer the browser over the command line:

```
punchcard web
```

opens the web view at <http://127.0.0.1:6006/>: **Now** shows what's running, to start, stop, switch, resume and correct it; **Entries** shows the entries of a day, week, month or any range, with totals and clashes, to add forgotten entries, correct and delete them. It works on the same data file, so the command line can be used at the same time, and the page updates when either changes it. Stop it with Ctrl+C.

- `--port N` uses another port (default: the `PORT` environment variable, else 6006).
- `--no-open` doesn't open the browser.

The web view is only reachable from your own computer.

## Developer documentation

Some short information on how to keep this going. (Because I tend to forget these things.)

### Building

You need [Go](https://go.dev/) and [Node.js](https://nodejs.org/) (LTS, with npm).
The web view (`web/`, Svelte) is built first and embedded into the binary, so plain `go build` or `go test` fail until it has been built once.
[Task](https://taskfile.dev/) runs the steps; it is pinned in `go.mod`, nothing to install:

-   `go tool task setup`: install the frontend dependencies
-   `go tool task build`: build the frontend, then the binary
-   `go tool task check`: all checks: Go vet and tests, frontend typecheck, lint and tests
-   `go tool task test:e2e`: end-to-end tests with Playwright, in Chromium and Firefox, on the built binary; screenshots of the pages go to `web/screenshots/`.
    Install the browsers once: `npm --prefix web exec -- playwright install chromium firefox`.
    To run only some: `go tool task test:e2e -- now --project chromium`
-   `go tool task dev`: the web view server and the Vite dev server side by side, at http://127.0.0.1:5173/ (with your normal config file; for test data: `go tool task dev -- --config test.yaml`)
-   `go tool task`: list all tasks

### Contributing

1.  Create an issue.
1.  Fork the repository.
1.  Run the checks (all should be OK): `go tool task check`
1.  Write tests.
1.  Run tests (some should fail).
1.  Implement fix / feature.
1.  Run tests (all should be OK again).
1.  Commit, push and send a pull request, referencing the issue from step 1.

### Releasing a new version

I use [git-cliff](https://git-cliff.org/) to generate the [CHANGELOG](./CHANGELOG.md) from the [conventional commits](https://www.conventionalcommits.org/) and to determine the next version number.
The version shown by `punchcard --version` comes from the git tag; there's no version number to update in the code.

1.  Find the next version: `git cliff --bumped-version` (e.g. `v0.5.0`).
1.  On `master`, with a clean working tree, run `scripts/release.sh 0.5.0` (Git Bash) or `pwsh scripts/release.ps1 0.5.0` (PowerShell).
    It runs the checks, updates the changelog, and commits and tags the release.
1.  Publish: `git push origin master v0.5.0`.
    Pushing the tag creates the GitHub release, with binaries for Windows and Linux.

## LICENSE

GPLv3 (or later). See file [LICENSE](./LICENSE) for the full license text.
