# Progress

This file says where the work in progress stands, so that a session that
stops can be picked up again. Update it at each checkpoint.

No work is in progress across sessions. W36, which this file followed, is
done, and [BACKLOG.md](BACKLOG.md) holds its record. The items below wait on
another repository. Each is open in the item that it names.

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

- dbmeta: a fact for the kind of a date or time column (W60), a fact that
  says whether the user is a superuser, for `%#` (W3), the number of the
  server version, for `SERVER_VERSION_NUM` (W3), and which columns are
  binary on SQLite and DuckDB ("Known gaps" in [RELEASE.md](RELEASE.md)).
- dburl: an option that sets `application_name=usql` on PostgreSQL (W46),
  and `Merge`, which merges a partial URL over the current one for `\c`
  (W69). Both wait for the approval of dburl's maintainer.
- tblfmt: a release without consolesize-go, so that usql builds for
  `GOOS=js` (W84).
- transit: 16 meta commands of usql that its grammar lacks (W35).
- rline: a prompt for each row, so that `%R` shows the state of each row
  (W26, rline's backlog item 33).

## How to build

`go.mod` names the version of each sibling that usql requires, and
[RELEASE.md](RELEASE.md) lists them. usql builds with plain modules and no
`go.work`. A workspace is still how to build against a local checkout of a
sibling that has not tagged a change yet: write a `go.work` that uses `.` and
the checkouts, and do not commit it.

The tests against databases are in `drivers/dbrun_test.go`, with their
recordings in `drivers/testdata/dbrun` (W37). CI runs them through dbrun
(W38). CONTRIBUTING.md says how to run them.
