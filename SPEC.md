# punchcard web view

Issue #16: a web interface for people who would rather not use the command
line, to record their work, correct entries and see reports.

## Goals

- Everything needed day to day works in the browser: starting and stopping
  work, correcting entries, reports, projects, templates.
- The command line keeps working unchanged. Both work on the same data
  file and give the same results, and can be used side by side.
- Usable by less tech-savvy users without instructions.

## Principles

- **Plain language.** Short labels, no technical terms. Error messages say
  what happened and what to do, e.g. "This clashes with 09:00–10:00
  'class A'. Change the times, or correct the other entry first."
- **Choose, don't type.** Projects are picked from a list; times default
  to now and today.
- **Nothing gets lost by accident.** Deleting asks for confirmation. A
  change made from an outdated page is refused, with a hint to reload.
- **Plain and functional look.** Clean, few colours: neutral greys, one
  accent colour for main actions, red only for errors and deleting.
  System font. Light and dark follow the system setting. *(proposal)*
- **Responsive.** Works from a narrow window beside other windows (about
  360 px wide) up to a full screen. One column; tables become lists on
  narrow screens.
- **Accessible.** Every input has a label, everything works with the
  keyboard, visible focus, sufficient contrast.

## Words used in the interface

| Interface   | Data file / CLI | Meaning                                    |
|-------------|-----------------|--------------------------------------------|
| Project     | project         | What the time is booked to                 |
| Description | message         | What was done                              |
| Reference   | reference       | Optional, e.g. a ticket or room number     |
| Entry       | entry           | One piece of recorded time                 |

*(proposal: "Description" instead of "message", which is a CLI term)*

## Times and dates

- 24-hour clock, in the computer's time zone.
- Dates as "Mon 21 Dec 2026"; the year is left out for the current year.
  *(proposal)*
- Durations as hours and minutes, "1:30". Reports also show decimal hours
  ("1.50"), as the CLI does, for billing. *(proposal)*
- Days and times are typed into text fields, read the same way as on the
  command line, with short forms (`815`, `-1 8:15`); the page shows what
  was understood. The browser's own date and time fields aren't used:
  their format depends on the browser's language.

## Running it

- `punchcard web` starts the web view on `127.0.0.1` only, and opens it in
  the browser. Ctrl+C stops it.
- Port: `--port`, else the `PORT` environment variable, else 6006.
- `--no-open` doesn't open the browser (e.g. when started by pult).
- The web view uses the same config file and data file as the CLI. Setting
  them up stays a one-time step on the command line (see README).

## Data and safety

- The data file stays the only storage. The server reads it fresh for each
  request and saves it atomically. It watches the file, so changes from
  the terminal show up in open pages right away.
- Entries are identified by their id. Changes send the entry as the page
  showed it; if it has changed since, the change is refused.
- The config file (and so the templates) is read-only in the web view.
- No login: the server only accepts connections from the same computer,
  and blocks requests from other websites.

## Pages

| Page      | Purpose                                                                                      | Milestone |
|-----------|----------------------------------------------------------------------------------------------|-----------|
| Now       | What's running; start, stop, switch, resume; today's entries                                 | 1         |
| Entries   | Entries of a period; add, correct, delete; clashes highlighted                               | 2         |
| Calendar  | Same as 'Entries', but as a weekly calendar (weeks start on Monday, as in the CLI)           | 3         |
| Reports   | Summary and daily totals of a period; rounded or exact; download                             | 4         |
| Projects  | List, add, rename, close, reopen                                                             | 5         |
| Templates | Apply a template to a day or period, with a preview                                          | 5         |

## Milestones

The details are in `docs/milestone-NN.md`, written before the milestone starts.

1. **Foundation and Now**: build setup, server, the Now page.
2. **Entries**
3. **Calendar**
4. **Reports**
5. **Projects and templates**

## Out of scope

- Access from other computers, logins, several users.
- Editing the config file or templates in the browser.
- Translations; the interface is in English.
- New CLI commands for editing or deleting entries.

## Technology

- Frontend: Svelte 5 (runes only) and TypeScript, built with Vite, in
  `web/`. The build is embedded into the binary and not committed.
- Build and checks with Task: `go tool task build`, `go tool task check`.
- Installation only via the release downloads.
