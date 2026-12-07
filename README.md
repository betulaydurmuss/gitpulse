<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="gitpulse" width="420">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/betulaydurmuss/gitpulse/actions/workflows/ci.yml"><img src="https://github.com/betulaydurmuss/gitpulse/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
  <a href="https://github.com/betulaydurmuss/gitpulse/actions/workflows/codeql.yml"><img src="https://github.com/betulaydurmuss/gitpulse/actions/workflows/codeql.yml/badge.svg" alt="codeql"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/go-1.25-00add8" alt="go 1.25"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT"></a>
</p>

gitpulse reads a repository's history and draws it as a set of technical
drawings: where change concentrates, who actually knows each part of the
code, which files cannot be changed without each other, and how the
codebase grew. It is a single binary with no dependencies beyond `git`
itself, and it only ever reads.

![Code city](docs/screenshots/code-city.png)

## What it answers

- **Where should we refactor first?** Hotspots are files that are both large
  and changed often. They are where bugs and slow reviews live.
- **What happens if someone leaves?** Ownership, knowers per file, the bus
  factor, and the files whose owner has already gone quiet.
- **Which files are secretly one file?** Change coupling finds pairs that keep
  landing in the same commits, even across directories and languages.
- **How did we get here?** Weekly activity, a year of daily commits, and the
  code city replayed through 24 points in its history.

## Quick start

```sh
go install github.com/betulaydurmuss/gitpulse/cmd/gitpulse@latest

gitpulse serve ~/src/my-project      # panel on http://127.0.0.1:8745/
gitpulse analyze ~/src/my-project    # the same findings in the terminal
gitpulse serve -demo                 # an invented repository with live commits
```

The panel follows the repository: when `HEAD` moves, the analysis is redone
and every open page receives a change notice.

## The sheets

The panel is laid out like a drawing set. Every sheet has a title block whose
revision is the analysed commit, and anything that needs attention is drawn
as a red redline. A **Whiteprint** button swaps the blueprint for a paper print.

| Sheet | Drawing |
|---|---|
| S-01 Site plan | General notes, the languages as a material schedule, directories as a floor plan, the latest commits as a revision schedule |
| S-02 Code city | Every file a building: footprint from change frequency, height from size, blocks from directories; a slider rebuilds the city at any point in time |
| S-03 Hotspots | A sortable, searchable schedule of files next to a log-log survey of commits against size |
| S-04 Coupling | A wiring diagram of files that change together, and the full circuit schedule |
| S-05 Knowledge | Bus factor, orphaned files, files only one person knows, and everyone's weekly output |
| S-06 Elevation | Weekly commits stacked by author, a year as a survey grid, commits by hour as a scale rule |
| D-01 / D-02 | A file's size through time, revisions, owners and wiring; a person's record, owned files and hours |

| | |
|---|---|
| ![Site plan](docs/screenshots/site-plan.png) | ![Hotspots](docs/screenshots/hotspots.png) |
| ![Coupling](docs/screenshots/coupling.png) | ![Knowledge](docs/screenshots/knowledge.png) |
| ![Elevation](docs/screenshots/elevation.png) | ![File detail](docs/screenshots/file-detail.png) |

![Code city, whiteprint](docs/screenshots/code-city-whiteprint.png)

## Command line

```
gitpulse analyze [flags] [repository]
  -format table|json|markdown     output format (default table)
  -section all|hotspots|coupling|owners|authors
  -top 15                         rows per section

gitpulse serve [flags] [repository]
  -addr 127.0.0.1:8745            panel address
  -interval 10s                   how often to check whether HEAD moved
  -token / $GITPULSE_TOKEN        require a token for the API
  -listen-any                     allow a non-loopback address (needs a token)
  -demo                           serve an invented history instead

shared:
  -since 90d | 2026-01-31         only recent history
  -max-commits N                  only the newest N commits
  -paths a,b                      limit to pathspecs
  -exclude x,y                    extra path prefixes or suffixes to skip
  -stale 2880h                    silence after which an owner counts as gone
  -coupling-min 3                 shared commits before a pair counts
```

`gitpulse analyze -format markdown` is meant for pasting into an issue or a
pull request; `-format json` feeds other tools.

```
$ gitpulse analyze -section hotspots -top 5 .
gitpulse: 1342 commits by 6 authors, 2024-12-07 to 2026-12-07
69 files, ~41000 lines, bus factor 3, 8 files owned by people who have gone quiet

HOTSPOT  FILE                           COMMITS  LINES  OWNER            KNOWERS
1.00     internal/api/handlers.go       196      3112   Mara Okafor 50%  3
0.89     internal/store/postgres.go     186      2470   Tomas Reyes 63%  2
...
```

## How the numbers are made

Everything comes from `git log --numstat`: no checkout, no blame, so even
large histories are read in seconds. Sizes are estimated by replaying added
and deleted lines, renames carry history to the new path, lock files and
vendored directories are skipped, and commits touching more than 30 files are
left out of coupling. The details are in
[docs/architecture.md](docs/architecture.md).

## Running it in a container

```sh
docker compose -f deploy/docker-compose.yml up --build
```

The image runs the demo; the panel is published on the host's loopback only.
To analyse a real repository, run the binary next to the repository instead:
the image deliberately contains no `git`.

## Security

gitpulse never writes to, fetches into or runs hooks in the repository, and
the panel stays on loopback unless you pass both `-listen-any` and a token.
See [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
