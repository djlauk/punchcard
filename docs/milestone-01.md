# Milestone 1: Foundation and the Now page

Goal: `punchcard web` opens a page that covers the daily routine: see
what's running, start, stop, switch and resume work, and see today's
entries.

Already done: the shared `report` and `templates` packages, entry ids, and
updating and deleting entries in `data`.

## Tasks

Each task is its own branch, landed in order.

1. Build setup (`web/`, Taskfile, CI)
2. Server and API
3. The Now page

## 1. Build setup

Same setup as jlpt-prep:

- `web/`: Vite, Svelte 5 (runes only), TypeScript, `svelte-check`, eslint,
  vitest. A marker `web/go.mod` keeps `web/` (and `node_modules`) out of
  `go ./...`.
- The build goes to `webui/dist/`, which is embedded by the package
  `webui` and not committed. *(proposal: top-level packages `webui/` and
  `server/`, like `data/` and `report/`)*
- `Taskfile.yml`, run with `go tool task` (Task pinned in `go.mod`):
  - `setup`: install the frontend dependencies
  - `build`: frontend, then the binary
  - `dev`: server and Vite dev server side by side, Vite forwards `/api`
  - `check`: Go vet and tests, frontend typecheck, lint and tests
- CI (`checks.yml`): Node (current LTS), frontend checks, frontend build,
  then the Go steps. The weekly run also does `npm audit`.
- `release.yml`: builds the frontend before the binaries.
- README: the developer section explains `go tool task setup/build/check`.

## 2. Server and API

### Command

`punchcard web [--port N] [--no-open]`

- Port: `--port`, else `PORT`, else 6006. Listens on `127.0.0.1` only.
- Prints `punchcard web view: http://127.0.0.1:6006/ (Ctrl+C to stop)`.
- Opens that address in the browser, unless `--no-open`.
- If the port is taken: `port 6006 is in use: is punchcard web already
  running? Use --port to choose another one.`
- Config errors stop it at startup, with the same messages as the CLI.
- Ctrl+C finishes running requests, then stops.

### Protection

As in jlpt-prep: requests whose `Host` isn't a loopback address are
rejected (DNS rebinding), and so are cross-site requests from other
websites (`http.CrossOriginProtection`).

### API

JSON under `/api`, in RPC style over HTTP, with queries and commands
separated:

- Queries are `GET` requests, named after what a page shows, with
  parameters in the query string (later e.g. `GET /api/entries?period=last-week`).
- Commands are `POST /api/<operation>`, named after the operation, with
  the input as JSON. Each one either happens completely or not at all.

Times as RFC 3339 with offset. Errors:
`{"error": "message in plain language", "code": "..."}` with a fitting
status (400 invalid input, 404 not found, 409 conflict).

| Method and path    | Does                                                         |
|--------------------|--------------------------------------------------------------|
| `GET /api/now`     | Running entry, open projects, recent entries, today's entries (the page adds up the total, with the running time) |
| `GET /api/events`  | Live updates, see below                                      |
| `GET /api/time?text=…` | Reads a time as typed (`815`, `-1 8:15`, `-15m`), as the command line does |
| `POST /api/start`  | Start work: project, description, reference, optional start time |
| `POST /api/stop`   | Stop the running entry, optional end time                    |

- Start while something is running switches: the running entry ends when
  the new one starts.
- Resume is a start with the project, description and reference of a
  recent entry; no separate endpoint.
- The forgotten-stop check of the CLI applies: switching away from an
  entry that has been running for more than 12 hours is refused with code
  `forgotten-stop`, so the page can ask when it really ended.
- Recent entries: the last 8 different combinations of project,
  description and reference, newest first, only of open projects.

### Live updates

The server watches the data file, and tells the open pages when it has
changed, whether by the web view, the command line or an editor. The pages
then load again what they show.

- `GET /api/events` is a Server-Sent Events stream. It sends a `changed`
  event after each change of the data file. Its data is just `changed`
  (browsers ignore events without data).
- The watch is on the data file's directory, filtered by file name: saving
  replaces the file, which would end a watch on the file itself. Symlinks
  are resolved first, as when saving.
- Events within 100 ms are combined into one, as one save can cause
  several.
- Ctrl+C closes the open streams, so the server stops right away.
- `fsnotify` becomes a direct dependency (it is already used by viper).

### Tests

Handler tests with `httptest`, on a temporary data file: each endpoint,
the error cases, and the protection. For the live updates: a change saved
by the server and one written from outside each give exactly one
`changed` event.

## 3. The Now page

Layout, top to bottom, in one column (at most about 40 rem wide, centred):

1. **Header**: "punchcard", and the navigation (only "Now" for now).
2. **Running**: if something is running:
   - project, description and reference
   - started at ("since 08:15", with the date if not today)
   - time so far, counting up ("1:23")
   - buttons **Stop** and **Stop at…** (asks for the time, and the date
     if it started on an earlier day)
   - if it started on an earlier day, a notice: "This has been running
     since Mon 21 Dec. Did you forget to stop it?" with **Stop at…**

   Otherwise: "You're not working on anything."
3. **Start**: project (a list of open projects), description, reference
   (optional), and when: "now" or "earlier, at …" (time, and date). The
   button says **Start**, or **Switch** if something is running.
4. **Recent**: the recent entries, each with a **Resume** button, which
   starts it right away (or switches to it).
5. **Today**: today's entries (time, project, description), read-only, and
   the total for today.

Behaviour:

- Times are typed into one text field, the same way as on the command line,
  with short forms: `815` (08:15 today), `-1 815` (yesterday), `1102 8:15`
  (2 November), `-15m`. Below the field, the page shows what it means
  ("→ Mon 2 Nov, 08:15") or why it can't be read. The browser's own date
  and time fields aren't used: their format depends on the browser's
  language.
- The page loads the current state when it opens, after each `changed`
  event, and each time the event stream (re)connects. Reconnecting covers
  events missed while the connection was down, e.g. after sleep, and
  drives that don't report changes.
- Errors show above the form that caused them, in plain language; the
  input stays, so it can be corrected.
- No projects yet: "There are no projects yet. Create one on the command
  line: `punchcard project add --name … --description …`" (projects in
  the browser come with milestone 4).
- Narrow window: the same order; buttons span the width.

### Tests

vitest for the logic outside components (formatting durations and dates,
the recent entries). The page itself is checked by hand in the browser, at
full width and at about 360 px. End-to-end tests (Playwright) come later.

## Done when

- `go tool task build` gives a binary with the web view; the release
  workflow does the same.
- `go tool task check` and CI pass.
- The Now page works in Chrome/Edge and Firefox, wide and narrow.
- README: how to start the web view, and the developer section.

## Open questions

- None yet; collected here during the milestone.
