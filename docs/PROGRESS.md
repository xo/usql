# Progress

This file says where the work in progress stands, so that a session that
stops can be picked up again. Update it at each checkpoint.

No work is in progress across sessions. W36, which this file followed, is
done, and [BACKLOG.md](BACKLOG.md) holds its record. Two items wait for a
maintainer. W92 waits for the production certificate of SignPath Foundation
and the certificate of Apple. Signing is for v0.23.0. The next release is not
planned yet. W10 waits for W92, because the maintainer submits usql to winget after a
release has a signed `usql.exe`. The items below wait on another
repository. Each is open in the item that it names.

v0.22.2 was published on 2026-12-27, unsigned. It is the first release that the
workflow published and announced from its tag, with no step by hand (W110). Both
of its programs for Linux on amd64 ran on that day. The macOS workflow and the
Windows build passed on its commit.

v0.22.1 was published on 2026-12-26. Its programs for Linux on amd64 and for
macOS on Intel ran on that day, and the maintainer ran the universal program on
Apple silicon. The Windows program ran in the Release workflow only, and the
programs for Linux on arm and arm64 ran only there too.

## The checks of v0.22.0

On 2026-12-25, an agent ran these checks of [RELEASE.md](RELEASE.md) on Linux
for amd64:

- The tests of `drivers/dbrun_test.go` and `drivers/dump_test.go` pass on
  PostgreSQL 18 and 19, MySQL 26.7 and 26.10, MariaDB 13.1, SQL Server 2022
  and Oracle 26ai. The dump tests skip SQL Server and Oracle.
- The dump, the scripts, the pipes, the configuration, `\copy`, `\chart` and
  `\erd` were checked on SQLite and DuckDB. The line editor, the pager, the
  history, the completion and the colors were checked in tmux.
- The checks found that help, quit and exit worked only as the first entry of
  a session, that Tab did not offer the options of `\dump`, that Tab found no
  tables in a SQLite database in memory (W97), and that a nested block comment
  could end a statement (W96). All four are fixed.

On the same day, the build with every driver, `go vet`, the whole test suite and
the terminal tests ran on macOS 15 on Intel, at eeed6c2. Only `TestReadPassword`
failed, because its limit of 200 ms was too short for that machine, and its
limit is now longer. The checks of the command line and of the line editor pass
there too.

At 94842e8, on the same day, on Linux for amd64:

- usql connects to these databases at a terminal, shows the banner, runs a
  query, and prints an error: PostgreSQL, CockroachDB, CrateDB, MySQL, MariaDB,
  TiDB, SingleStore, SQL Server, Oracle, ClickHouse, Cassandra, Databend,
  Exasol, Vertica, Neo4j, InfluxDB 2 and 3, ArangoDB, SurrealDB, libSQL, rqlite,
  Firebird, Elasticsearch, OpenSearch, Solr, QuestDB, Trino, Presto, Drill,
  Druid, Pinot, Hive, Impala, Couchbase and DynamoDB. On DynamoDB, no query
  returned rows, because the test server has no table. On Solr, the rows of the
  query were not seen, but `\dt` works. On ArangoDB, a statement that ends in
  `;` failed, and works with dbmeta v0.55.14 (W99).
- A wrong password is an error on each of them, except on the test servers of
  CrateDB, Presto, Hive, Impala and DynamoDB, which accept any password.
- The prompt ends in `#` for an administrator and in `>` for another user, and
  `\c` changes it, on the seven databases that RELEASE.md names.
- `\password USER` works on the 14 databases that dbrun can start. `\password`
  for the current user failed on six of them, and works on them with dbmeta
  v0.55.14 (W98). SingleStore refuses it.
- `\copy` into a table of Hive and of Impala inserts each row.
- Restricted mode refuses each meta command that was added to a dump of pg_dump
  18, as psql 18 does, and `\unrestrict` ends it.

At d96a7e4, on the same day, on Linux for amd64:

- Kubernetes 1.37: `k://`, `k8s+postgres://` and `k+my://` open PostgreSQL 18
  and MySQL 26.7. `\k` with each option, `\c` between the two, and the error for
  a name that does not exist work. usql connects again after a restart of the
  pod. After more than two minutes with no pod, a statement reports the lost
  forward, and `\c` starts it again. No `kubectl` is left after `\q`.
- ODBC: the PostgreSQL Unicode driver in a build with no tags, and the SQLite
  driver in a build with `-tags libsqlite3`, run queries and print errors. A
  refused password gives a prompt for another one. usql does not know the
  database behind an ODBC driver, so a comment in a comment does not work there
  (W96).
- The archive of `build.sh` and the archive of `build.sh -s` build. The binary
  reports its version, lists no opt-in driver, and draws a chart, and the three
  man pages show with no warning. The static binary opens SQLite and DuckDB.

At cb7be0f, on 2026-12-26, both jobs of `macos.yml` passed on macOS 15 on Apple
silicon. The workflow uses an Intel image after that commit.

At 02c93e0, on the same day, `macos.yml` passed on the Intel image, with its build
for arm64.

On the same day, with pgx v5.14.0 and the other new modules, on Linux for amd64:

- The tests of `drivers/dbrun_test.go` and `drivers/dump_test.go` pass on
  PostgreSQL 18 and Oracle 26ai.
- Avatica 1.30 and Phoenix run a query and print an error. `\dt` works on
  Avatica and not on Phoenix, which has no `information_schema`. The BigQuery
  emulator runs a query, and has no answer for `\dt`.
- A dump of Trino and of InfluxDB with no `--target` is refused, and both can be
  written for PostgreSQL.
- A dump failed on every database with no transactions (W102, fixed), and the
  script was wrong on four databases, and works with dbmeta v0.55.15 (W103).
- `\chart spec=` draws each mark of Vega-Lite.
- `\chart` draws each type of W104 from DuckDB, with up to 731 rows of real
  weather data. The charts of the gallery of usql.app draw as before.

These checks are still open: Redshift, Snowflake, Athena, Databricks,
MaxCompute, Tablestore, Spanner and Cosmos DB, which need a service. Vitess does
not start on this machine. Graphics in a terminal, Windows, the archives for arm
and arm64, and the packages are open too.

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
