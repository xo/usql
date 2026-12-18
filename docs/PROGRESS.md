# Progress

This file says where the work in progress stands, so that a session that
stops can be picked up again. Update it at each checkpoint.

No work is in progress across sessions. W36, which this file followed, is
done, and [BACKLOG.md](BACKLOG.md) holds its record. Three items wait for a
maintainer. W90 waits until a maintainer confirms the choices in its Status.
W92 waits for the production certificate of SignPath Foundation and the
certificate of Apple. Signing is for v0.23.0, and v0.22.0 ships unsigned.
W10 waits for W92, because the maintainer submits usql to winget after a
release has a signed `usql.exe`. The items below wait on another
repository. Each is open in the item that it names.

## Work modes

The development machine crashed from resource exhaustion. Work in a
low-resource mode:

- Build one package at a time. Do not run the whole test suite, and run no
  more than one test package at once.
- Start no containers and no background jobs unless a maintainer asks.
- When a maintainer asks for a checkpoint before a long step, commit it on
  `main` with a proper message. The project takes no work branches and no WIP
  commits. Do not push unless a maintainer says so.

## Open in other repositories

- dburl: `Merge`, which merges a partial URL over the current one for `\c`
  (W69). The maintainer put it on hold.

## How to build

`go.mod` names the version of each sibling that usql requires, and
[RELEASE.md](RELEASE.md) lists them. usql builds with plain modules and no
`go.work`. A workspace is still how to build against a local checkout of a
sibling that has not tagged a change yet: write a `go.work` that uses `.` and
the checkouts, and do not commit it.

The tests against databases are in `drivers/dbrun_test.go`, with their
recordings in `drivers/testdata/dbrun` (W37). CI runs them through dbrun
(W38). CONTRIBUTING.md says how to run them.
