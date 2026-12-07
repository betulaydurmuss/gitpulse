# Architecture

```
git log --numstat ──> gitlog ──> store ──> analyze ──> server ──> panel (SSE + JSON)
                         ^          |
   git rev-parse HEAD ───┘   Watch: re-read when HEAD moves
```

## Packages

| Package | Job |
|---|---|
| `internal/gitlog` | Runs `git log --no-merges --numstat -M` with a record-separated format and parses it, resolving rename notation such as `src/{old => new}/x.go`. |
| `internal/analyze` | Turns commits into files, authors, coupled pairs, weekly and daily activity, and per-file size snapshots. |
| `internal/store` | Holds the current analysis, re-reads the history when HEAD moves and fans updates out to subscribers. |
| `internal/report` | Table, Markdown and JSON output for `gitpulse analyze`. |
| `internal/server` | The JSON API, the event stream and the embedded panel. |
| `internal/demo` | A two-year invented history of a fictional service, plus live commits. |

## Measures

- **Size** is estimated by replaying added minus deleted lines, so no
  checkout is needed. A change that removes every line and adds none marks
  the file as deleted.
- **Renames** carry a file's history to its new path; the old names are kept
  for the detail sheet.
- **Hotspot** = `commits / max commits x sqrt(lines / max lines)`. The square
  root keeps one huge generated file from drowning everything else.
- **Ownership** is each author's share of a file's churn. The **knowers** of a
  file are the fewest authors who together cover 80% of it.
- **Bus factor** is the fewest owners who together own half of the files.
- **Orphaned** files belong to an owner with no commit inside `-stale`
  (120 days by default) of the newest commit.
- **Coupling** counts commits that touch both files. Commits touching more
  than 30 files are ignored, since mass renames and reformatting say nothing
  about design. A pair is kept with at least three shared commits and a
  degree (shared / average commits of the two) of 30% or more.
- **Snapshots** record every file's estimated size at 24 evenly spaced points;
  the code city's slider replays them.

## Panel

Six sheets plus file and person detail sheets, each with a title block whose
revision is the analysed HEAD. Drawings are hand-written SVG and canvas; the
city is an isometric projection drawn back to front on a 2D canvas, with hit
testing against each building's outline. Change notices arrive as `commit`
events on `/api/stream`.
