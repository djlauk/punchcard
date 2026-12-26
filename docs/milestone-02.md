# Milestone 2: Entries

Goal: a page for the entries of a period, to look through them, correct
them, delete them and add forgotten ones, with clashes highlighted.

Already there: entry ids, `UpdateEntry` and `DeleteEntry` with the check
for entries changed in the meantime (`data`), `FindOverlaps` (`report
overlaps`), the periods and daily totals (`report`), the text field for
days and times (`TimeField`, `GET /api/time`).

## Tasks

Each task is its own branch, landed in order.

1. End-to-end tests with Playwright, starting with the Now page *(see open
   question 1)*
2. Server: the entries query and the commands add, update and delete
3. Navigation, and the Entries page: period, list, totals, clashes
4. Adding, correcting and deleting on the Entries page

## 1. End-to-end tests

- Playwright in `web/` (dev dependency), Chromium and Firefox.
- The tests start the real binary (`punchcard web --no-open --port …`) on
  a temporary config and data file, so they test what users get.
- `go tool task test:e2e` runs them; `go tool task check` stays as it is,
  as they need the browsers installed (`npx playwright install`). CI runs
  them in its own step.
- First tests: the Now page: start, switch, resume, stop, Stop at…, a
  change from the command line showing up, the empty state, and a narrow
  window (360 px).
- Screenshots at full width and 360 px, so changes to the look can be
  checked without opening a browser.

## 2. Server

### Query

`GET /api/entries?period=week&date=2026-12-21`, or
`GET /api/entries?from=2026-12-01&to=2026-12-15`

- `period` is `day`, `week` or `month`; `date` any day in it (default:
  today). Weeks start on Monday. The server works out the range (new
  `report.PeriodOf(kind, day)`), so the page doesn't calculate weeks
  itself.
- `from` and `to` are days, both included, read with
  `timeinput.ParseDate`, so `-7` and `.` work too.
- Answer:
  - `start`, `end`: the range (end excluded), for the heading and for
    going back and forth (previous: the day before `start`; next: `end`).
  - `entries`: the finished entries starting in the range, each with
    `overlaps`: the ids of the entries it clashes with (anywhere in the
    data file, not only in the range).
  - `running`: the running entry, if it started in the range.
  - `days`: the total per day, exact times (`report.Daily`), and `total`.
  - `projects`: all projects, with `closed`, for the project list when
    correcting (a closed project can stay on its entries).

### Commands

| Method and path      | Input                                        | Does                    |
|----------------------|----------------------------------------------|-------------------------|
| `POST /api/add`      | project, description, reference, start, end  | Adds a finished entry   |
| `POST /api/update`   | `entry` as the page showed it, and the new values | Corrects an entry  |
| `POST /api/delete`   | `entry` as the page showed it                | Deletes an entry        |

- `add` answers with the new entry, so the page can show where it went.
- The checks are those of the command line: open project, description
  not empty, start before end, no overlap. `overlap` names the other entry.
- `update` and `delete` refuse with `changed` if the entry is no longer as
  the page showed it, and with `not-found` if it's gone.
- The running entry isn't changed here *(see open question 2)*.

### Tests

Handler tests as in milestone 1: each endpoint, the periods (week across a
month and a year end, a daylight saving week), the error cases, nothing
saved after an error.

## 3. The Entries page

### Navigation

- The header gets "Now" and "Entries". The page is in the address, as a
  hash: `#/entries?period=week&date=2026-12-21`, so reloading, the back
  button and bookmarks keep the place. No router library: a few lines
  around `location.hash`.

### Layout

Top to bottom, in one column as on the Now page:

1. **Period**: Day / Week / Month / From–to, the range as a heading ("Mon
   21 – Sun 27 Dec 2026"), buttons **←** and **→**, and **Today** (back to
   the period containing today). From–to: two `TimeField`-like day fields.
2. **Add entry** (button; the form opens in place, see task 4).
3. **The entries**, by day: a heading per day with its total ("Mon 21 Dec
   · 7:45"), then per entry: start–end, duration, description, project and
   reference, and **Edit**. The running entry shows as "running", with a
   link to the Now page instead of Edit.
4. **Total** of the period.

- Clashes: the entries concerned get a red mark at the side and "Clashes
  with 09:00–10:00 'class A'" below them; at the top a notice: "2 entries
  clash. Correct the times, or delete the one recorded twice."
- Empty period: "No entries in this period."
- Exact times throughout; rounding is for reports (milestone 4).
- Dates with the year where it isn't the current year, as `SPEC.md` says.
- Narrow window: the same, each entry as a small block; buttons span the
  width.

## 4. Adding, correcting, deleting

- **Edit** turns the entry into a form in place: project (the open
  projects, plus the entry's own if it's closed), description, reference,
  start and end (`TimeField`, filled in as `2026-12-21 08:15`, so only
  what's wrong needs typing). **Save**, **Cancel**, **Delete**.
- **Delete** asks in place: "Delete this entry (08:15–09:30 'class A')?"
  **Delete** / **Keep**. No browser pop-up.
- **Add entry** opens the same form at the top. Start and end are filled
  with the day shown (day view) or today, without a time.
- Only one form open at a time.
- Errors above the form, in plain language; the input stays.
- `changed`: "This entry was changed elsewhere in the meantime. It now
  shows as it is saved; make your change again if it's still needed." The
  form closes.
- Live updates while a form is open: the list updates, the open form keeps
  what was typed. If its entry was deleted elsewhere, the form says so.
- After saving: the form closes, and the entry is briefly highlighted
  where it now is (it may have moved to another day).

### Tests

vitest for the logic outside components (hash parsing, grouping by day,
the clash texts); Playwright for add, correct, delete, a clash, a change
from elsewhere while editing (`changed`), and a narrow window.

## Done when

- The Entries page works in Chrome/Edge and Firefox, wide and narrow.
- Everything that can be corrected with a text editor in the data file
  (except the running entry) can be corrected on the page.
- `go tool task check`, the end-to-end tests and CI pass.
- README: the web view section mentions the Entries page.

## Open questions

1. **Playwright now?** Milestone 1 left end-to-end tests for later. With
   forms for adding and correcting, checking everything by hand gets
   long, and I can't look at the page myself without it; the screenshots
   would let me check the layout at 360 px too. *Recommendation: yes, as
   task 1.*
2. **Correcting the running entry** (a typo in the description, a wrong
   start)? Today only by stopping and starting again, or with an editor.
   *Recommendation: yes, but on the Now page ("Edit" next to Stop), with a
   `POST /api/update-running`; as a small extra task 5.*
3. **The Now page's Today list:** link to the Entries page? *Recommendation:
   the heading "Today" links to the day view of today; no Edit buttons on
   the Now page, so it stays simple.*
4. **From–to:** `to` included in the page (as people say "1 to 15
   December"), while the CLI's `--end` is excluded. *Recommendation:
   included on the page, converted by the server; the CLI stays as it is.*
5. **Splitting an entry** (e.g. forgot to switch at 10:00): a "Split at…"
   button, or edit one and add the other by hand? *Recommendation: by hand
   for now; maybe later.*
