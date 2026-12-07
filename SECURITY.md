# Security policy

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub's
[security advisories](https://github.com/betulaydurmuss/gitpulse/security/advisories/new)
rather than a public issue.

## What gitpulse does with a repository

- It only reads. The single git command it runs is `git log` (plus
  `git rev-parse HEAD` to notice new commits), started directly without a
  shell, so paths and pathspecs are never interpreted as shell syntax.
- It never fetches, pulls, checks out or writes inside the repository, and
  it makes no network connections of its own.
- Repository hooks do not run: `git log` does not trigger any.

## The panel

- It listens on `127.0.0.1:8745`. Commit history carries names and email
  addresses, so an address outside loopback needs `-listen-any` **and** a
  token (`-token` or `$GITPULSE_TOKEN`); gitpulse refuses to start without
  one.
- API requests must carry the token as a bearer header or a `token` query
  parameter, compared in constant time. `/healthz` is the only open route.
- The page is served under a strict content security policy: scripts and
  styles come from the binary itself, nothing inline, no third-party hosts.
