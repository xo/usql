# usql backlog

This file records planned work for usql and for the sibling repositories that
usql depends on. Each item names the files, workflows or issue numbers it
touches, so that the work can start without rediscovering the context.

This file is the source of truth for the roadmap. The repository takes no
issues and no pull requests since 2026-11-04. Reports, questions and proposals
go to GitHub Discussions. Anything recorded in both places drifts, so a
discussion that becomes work gets an item here, and the item names the
discussion.

## How to refer to an item

Every item has an identifier of the form `W` followed by a number. Three rules
govern it:

1. Identifiers are append only. A new item takes the next unused number.
2. An identifier is never reused. W1 is finished, and no later item becomes W1.
3. An identifier is never renumbered. Removing W6 does not turn W7 into W6.

An item that is finished or abandoned keeps its heading and gains a status in
that heading. It does not disappear. A citation that silently starts pointing
at different work is worse than one that points at nothing, because nothing
tells the reader it moved.

A heading with no status is open. The statuses in use are `Done`, `Dropped`
and `Superseded by Wn`. The status follows the title after a colon, as in
`## W8. Switch to xo/rline: Done`.

These rules exist because the items are cited. They are cited in this file, in
commit messages, and in conversation. Before these rules the numbers were
positional, so removing an item renumbered every item after it and quietly
invalidated every reference to them.

Use a separate series for anything that is not a work item. The sibling
repositories `dburl` and `dbmeta` number their design decisions `D1`, `D2` and
so on, and the two series must not be confused where both appear in one commit
message.

## Where the items came from

W2 to W9 are the work items of the maintainer, in the maintainer's order. W10 to
W15 were added from work that followed. W16 is the roadmap that used to live in
the GitHub issue tracker, and W17 came from it. W18 and after were added later,
and each says where it came from.

The last sections hold the GitHub working list, drivers that could be added,
and items that have been raised but have no priority yet.

## W1. Bring CI and CD up to date: Done

W1 was finished before this file kept a record of each item, so it has no
details.

## W2. Fix the unit tests: Done

Status: done, closed on 2026-11-29. Each part below is finished or gone:

- The tests that started their own containers are gone. W37 removed them in
  4a285a9 and put `drivers/dbrun_test.go` in their place. Those tests read
  `USQL_TEST_URL` and start no database.
- `drivers/drivers_test.go` went in the same commit, with its
  `log.SetOutput(os.Stderr)`. No Go file of usql calls `log.SetOutput`.
- The golden files below went with the old tests. W37 keeps its recordings in
  `drivers/testdata/dbrun`.
- clickhouse-go is out of `go.mod` (W42), and `drivers/clickhouse` with its
  skipped case is gone.
- CI runs the tests on Linux for amd64 and arm64, on macOS and on Windows. It
  runs the database tests against `postgres-18`, `sqlserver-2025`,
  `mysql-26.7`, `oracle-26ai`, `sqlite3` and `duckdb` (W38,
  `.github/workflows/test.yml`).

Decided on 2026-11-29: Oracle joins the database matrix of CI. The
maintainer decided it after this item closed.

Done on 2026-11-29. The database matrix of `.github/workflows/test.yml`
names `oracle-26ai`, which dbrun starts from the image
`gvenzl/oracle-free:23.26.4-slim`. `drivers/testdata/dbrun/oracle-26ai.txt`
is its recording. Oracle gives a constraint that a statement does not name
a name such as `SYS_C008924`. The number grows each time the fixture loads,
so `scrub` in `drivers/dbrun_test.go` replaces it. In dbmeta's CI, the setup
of this image fails now and then with ORA-65048 or ORA-04021 on
`ALTER USER SYSTEM`, and passes when it runs again. dbmeta's backlog holds
that fault.

The text below is from before the item closed.

Make the unit tests work on every system, and against the databases that can
run in GitHub workflows. PostgreSQL, SQLite3 and MySQL are the minimum.
Microsoft SQL Server and Oracle are worth adding if the runners can host them.

The suite passes as of 2026-09-21, serially, against podman. What follows is
what is left.

The container tests cannot run in parallel. `go test ./...` starts three SQL
Server containers at once, and they exhaust the memory of a normal machine.
Every run needs `-p 1`, which CI does.

Both of the other two are fixed. A failing test no longer leaks its containers:
`TestMain` is `os.Exit(run(m))` and `run` holds the deferred purge, so every
exit path reaches it.

The logging problem is fixed by removing the RamSQL driver. Its `engine/log`
called `slog.SetDefault` from `init` with a handler on `os.Stdout`, and a
default slog logger also redirects the standard `log` package, so every
`log.Print` and `slog` call vanished in any build that carried it. Writing to
stdout was the worse half, because stdout carries the query results.

A workaround in `package main` was written first and then reverted. It fixed
the binary but not usql's packages when imported elsewhere, nor any test binary
that does not link `main`. Gemini and DeepSeek were both asked whether the
driver was worth keeping and both said drop it, independently and without
hedging: mutating the process-wide logger from `init` is disqualifying for a
CLI whose stdout is the data channel, and `sqlite3://:memory:` and the pure-Go
`moderncsqlite` already cover every use for it.

`drivers/drivers_test.go` keeps its `log.SetOutput(os.Stderr)`. It is one line
and nothing stops the next driver doing the same thing.

Golden files record upstream drift rather than usql behavior. Four expected
files were regenerated because jOOQ changed the sakila column types and because
tblfmt changed where it puts blank lines. `sqlserver.listIndexes` also depended
on a table that `TestCopy` leaves behind. Consider generating these from a
pinned schema instead of the live one.

`drivers/clickhouse` skips one case. clickhouse-go truncates a parameter list
with the regular expression `\sVALUES\s.*$`, which is case sensitive and needs
whitespace after `VALUES`, so a lowercase `values(` reaches the server with its
placeholders and is rejected. Report it upstream and remove the skip when it is
fixed.

## W3. Close the gap against psql

Compare usql against the current psql command line tool, feature by feature,
and close the gaps that matter.

`\prompt` must work in a non-interactive script. Issue 53, which the maintainer
accepted in the thread after first closing it: psql allows `\prompt` in a
non-interactive terminal, so usql must allow it too, and "I will make it a point
to have this fixed in the next major release" is the commitment. The maintainer
also named the obstacle, which is that the readline package makes it hard to
enable on scripts, so this is entangled with W8. Without it a `-f` script cannot
ask for a value, and `--set NAME=VALUE` is the only way to pass one in.

The psql-compatible variables in `env/vars.go` are part of this. The prompt
substitution escapes are the visible gap. In `Prompt` in `handler/handler.go`,
`%~`, `%p`, `%x`, `%l`, `%:`, `%[`, `%]` and `%w` do nothing yet, and `%#`
does not test for a superuser. Issue 467 was the user-facing report for `%/`,
which showed the database named in the connection URL instead of the database
in use after a `\c` command or a `USE` statement. W73 fixed it.

Progress, 2026-11-29. These parts are done:

- psql's automatic variables. After each query, usql sets `ERROR`,
  `SQLSTATE`, `LAST_ERROR_MESSAGE` and `LAST_ERROR_SQLSTATE`. After `\!` and
  a backtick, it sets `SHELL_ERROR` and `SHELL_EXIT_CODE`. On connect, it
  sets `DBNAME`, `HOST`, `PORT`, `USER` and `SERVER_VERSION_NAME`, and it
  unsets them on disconnect. At start, it sets `VERSION`, `VERSION_NAME` and
  `VERSION_NUM`. `SQLSTATE` is empty for a driver that gives none, such as
  SQLite and SQL Server. `SERVER_VERSION_NUM` came on 2026-11-30, below.
- `\prompt` in a file of `\i`, `-f` or `init.sql` no longer reads the next
  line of the file as its answer. It reads the terminal, or standard input
  with `-f`, as in psql. This closes issue 53.
- The prompt escapes `%w`, `%~`, `%:name:`, `` %`command` ``, `%[` and `%]`
  work as in psql, and `%0xNN` gives the byte with the hexadecimal code NN
  (W26). `%x` was fixed before, while usql.app was written.

Open: `%p` shows the base name of the path of the URL, and not the process
ID of the server.

Progress, 2026-11-30. The tests of issues 165 and 166 are written. They are
`TestBackslashSeparator` and `TestQuotes` in `handler/quotes_test.go`,
`TestSourceSeparator` and `TestSourceDropLine` in `feed/feed_test.go`, and
`TestExpandShell` in `metacmd/metacmd_test.go`. No test starts a database, so
the expected output comes from `testdata/quotes.sql` and from the source of
psql 18: `psqlscanslash.l`, `psqlscan.l`, `HandleSlashCmds` in `command.c` and
`psql_get_variable` in `common.c`. The tests found three faults, and these are
fixed:

- A `\\` that does not follow a meta command on the same line did nothing.
  psql reads it as a meta command with no name and reports `invalid command
  \`. A `\\` at the start of a line, after a statement or after another `\\`
  is such a `\\`. usql now reports it.
- After a meta command that fails, psql drops the rest of the line. usql ran
  the meta commands and the statements after it. So `\x \\ select 1; \\
  select * from foo;` ran `select * from foo`, and `\foo \echo a` printed
  `a`. usql now drops the rest of the line, as psql does.
- In a command between backticks, `:'name'` with a value that holds a line
  feed or a carriage return was quoted for the shell. psql reports `shell
  command argument contains a newline or carriage return`, leaves `:'name'`
  as it is written, and runs the command. usql now does the same.

These differences from psql are still open. Each needs a decision of a
maintainer or a change in another repository:

- psql replaces `:'name'` with `PQescapeLiteral`, which writes a value that
  holds a backslash as an `E''` string with a space before it. For the value
  `bar\'`, psql writes ` E'bar\\'''` and usql writes `'bar\'''`. usql doubles
  each `'` and nothing else, on every database. On a database that reads a
  backslash in a string as an escape, such as MySQL, that literal is not the
  value. How to write a literal for each database belongs in dbmeta. psql
  needs a connection for `:'name'` and `:"name"`, and usql needs none.
- psql keeps the double quotes of an argument, so `\echo "a b"` prints `"a
  b"`. usql removes them and decodes the escapes of Go between them, so `\echo
  "a b"` prints `a b`, and `\echo "a""b"` is an error. The README says that a
  parameter can be quoted with `'` or `"`.
- In the argument of a meta command, psql replaces `:name` after any other
  character, also after a `:`. So `\echo x::foo` prints `x:bar` when `foo` is
  `bar`. transit's usql grammar reads `::` as a cast there too, as it does in
  a statement, so usql prints `x::foo`. This was read from `psqlscanslash.l`,
  and not run. A change would be in transit.
- An argument with a quote that is not closed, such as `\echo :'foo`, stops
  the meta command in usql. psql reports `unterminated quoted string` and runs
  the command with the arguments before it, so `\echo` prints an empty line.

Decided on 2026-11-30, for the four differences above:

1. `:'name'` and `:"name"` are to follow each database. usql asked dbmeta
   the same day for a fact for each dialect: how to write a string as a
   literal, and as a quoted identifier, that the server reads back as the
   same string. A database can read escapes in both, such as a backslash
   in MySQL. usql changes when dbmeta has the facts. Done on 2026-11-30,
   below.
2. usql keeps its own reading of double quotes in an argument, which the
   README documents.
3. `\echo x::foo` is to print `x:bar`, as in psql. usql asked transit the
   same day to read `::name` in the arguments of a meta command as `:` and
   the variable `:name`. A statement keeps `::` as a cast. Done on
   2026-11-30 with transit v0.7.11. `TestQuotes` checks `\echo x::q166`.
4. usql keeps its behavior for a quote that is not closed. It reports the
   error and does not run the command.

Done on 2026-11-30 with dbmeta v0.53.0 (its D311), for point 1 above:
`:'name'` and `:"name"` follow each database. `Quote` in
`handler/handler.go` writes them with dbmeta's `dump.QuoteLiteral` and
`dump.QuoteIdentifier`, with the dialect of the connection, for a statement
(`feed.Item.Expand`) and for the argument of a meta command
(`Params.value` in `metacmd/metacmd.go`). On PostgreSQL, a value with a
backslash is ` E'...'`, with the space that psql writes before it. On
MySQL and MariaDB, a value with a backslash needs `Dialect.Quoting`, which
`readQuoting` runs when usql connects and after `\c`, also outside a
terminal. Disconnecting forgets it. When its query fails, the state stays
unknown. When usql is not connected, or dbmeta writes no statements for the
database, usql doubles the quote, as before. psql refuses then, and usql
does not.

When dbmeta cannot write a value, such as a NUL, a double quote in an Oracle
name, or a backslash on MySQL with no `sql_mode`, usql reports the error and
leaves the variable as it is written, and the statement or the meta command
runs. This is what `psql_get_variable` in psql 18's `common.c` does when
`PQescapeLiteral` fails: it logs the error and returns NULL, and the lexer
emits the variable as written. The tests are `TestQuoteDialect`,
`TestQuoteStatement` and `TestQuotes` in `handler/quotes_test.go`, and
`TestExpandQuoteError` in `feed/feed_test.go`. `TestQuotes` runs on a
handler that has the dialect of PostgreSQL, because psql quotes only with a
connection. A file of `\i` or `-f` runs in a handler of its own, which takes
the state of the session from the handler that runs it. On 2026-11-30, a
script printed the same text as psql 18 on dbrun's postgres-18, and stored
the value whole on mysql-26.7, with and without `NO_BACKSLASH_ESCAPES` in
`sql_mode`.

Done on 2026-11-30: the prompt escape `%l` shows the number of the line in
the current statement, from 1, as psql's `%l` does (W26).

Done on 2026-11-30 with rline v0.15.2 (its D96): `%R` and `%l` in prompt2
show the state and the number of each row of an entry, as in psql (W26).

Decided on 2026-11-29: the prompt escape `%#` takes psql's meaning. It shows
`#` for a superuser and `>` otherwise. A fact of dbmeta says whether the user
is a superuser, and `%#` shows `>` until dbmeta has it.

Built on 2026-11-29: `%#` shows `>` always, also in a transaction. Before, it
showed `~` in a transaction that `\begin` started. It will show `#` for a
superuser when dbmeta has that fact. The one place that answers the question
is `superuser` in `handler/handler.go`.

Done on 2026-11-30 with dbmeta v0.52.0 (its D309): `%#` shows `#` for a
superuser and `>` otherwise. `readSuperuser` in `handler/handler.go` runs the
statement of `Dialect.SuperuserQuery` when usql connects and after `\c`, and
not for each prompt. `Dialect.ParseSuperuser` reads the answer. A database
with no statement, such as SQLite, shows `>`. An error and an answer that
dbmeta cannot read also show `>`, and usql prints no error for them. The
statement runs only at a terminal, because only the prompt reads the answer.
A `SET ROLE` after the connection does not change `%#`.

Done on 2026-11-30 with the same release: usql sets `SERVER_VERSION_NUM` on
connect from `Dialect.VersionNum`, such as 180006 for PostgreSQL 18.6. It
unsets it on disconnect, and does not set it for a database that has no such
number, such as SQLite.

Decided on 2026-11-29: psql's extended query protocol and its pipeline
commands, in point 9 below, are declined. They work only on PostgreSQL, as
`\lo_*` and `\encoding` were declined on 2026-11-08.

### The meta commands that usql lacks, against psql 18.6

Compared on 2026-11-08, from `psql --help=commands` and psql's long aliases,
against `metacmd/descs.go`. `\s` was added that day, with `\history`, which
numbers the entries as bash does. usql has every other command of psql's
General, Query Buffer, Input/Output, Conditional, Informational, Formatting,
Operating System and Variables sections, except these:

1. `\restrict KEY` and `\unrestrict KEY`. pg_dump 18 writes `\restrict` on the
   first line of a plain dump, and psql then refuses every meta command until
   `\unrestrict` with the same key. usql printed "Invalid command" for both
   lines of such a dump, and ran the rest with no restriction. Done on
   2026-11-08, and checked with a dump from pg_dump 18.6.
2. The modifier `x` of psql 18, which shows the result of one describe command
   in expanded mode, such as `\dtx`. psql has it on every `\d` command, `\l` and
   `\lo_list`. Done on 2026-11-08. usql takes the modifiers in the order `S`,
   `x`, `+`, and psql takes them in any order.
3. `\errverbose`, which shows the last error with every field that the driver
   gives. GitHub 160. Done on 2026-11-08 for pgx, lib/pq, MySQL, SQL Server and
   both SQLite drivers, through the driver hook `ErrVerbose`.
4. `\gdesc`, which shows the columns of a query's result without running it. The
   maintainer asked for it on 2026-11-08. database/sql cannot describe a
   statement without running it. dbmeta proposed `Dialect.DescribeResult` for
   SQL Server (`sp_describe_first_result_set`), and the type names of PostgreSQL
   for a description that pgx gives, in its v0.36.0. It waited for the
   maintainer's approval, and for a choice for the other databases: refuse, or
   run the query wrapped so that it returns no rows. Done on 2026-11-08 on
   dbmeta v0.36.0 (its D273), for PostgreSQL through pgx, and SQL Server. Every
   other database refuses, and output matched psql 18.
5. `\encoding [ENCODING]`, which shows or sets the client encoding of the
   server. usql's `encoding` setting is the encoding of input files, which is
   another thing. The maintainer decided on 2026-11-08 not to add it, because it
   is a setting of PostgreSQL alone.
6. `\h [NAME]` and `\help`, the syntax of SQL statements. The maintainer decided
   on 2026-11-08 not to add them, because the syntax differs for each database.
7. The long aliases `\list` for `\l` and `\html` for `\H`. Done on 2026-11-08.
8. `\lo_export`, `\lo_import` and `\lo_unlink`, for PostgreSQL's large objects.
   usql has `\lo_list`. The maintainer decided on 2026-11-08 not to add them,
   because large objects are PostgreSQL's alone.
9. The extended query protocol and pipelines of PostgreSQL: `\parse`,
   `\bind_named`, `\close_prepared`, `\startpipeline`, `\syncpipeline`,
   `\sendpipeline`, `\endpipeline`, `\flush`, `\flushrequest` and `\getresults`.
   usql has `\bind`. The maintainer decided on 2026-11-29 not to add them,
   because they work only on PostgreSQL.
10. Patterns after the first: `\df` takes argument types, as in `\df FUNCPTRN
    [TYPEPTRN ...]`, and `\do` takes operand types. usql reads one pattern for
    each. The maintainer asked for it on 2026-11-08. dbmeta proposed
    `Args.ArgTypes`, matched with PostgreSQL's aliases of type names, in its
    v0.36.0. Done on 2026-11-08 on dbmeta v0.36.0 (its D272), and output matched
    psql 18.
11. psql's form of `\c` with a database, a user, a host and a port, and `-` for
    a field to keep. That is W69.

## W4. Work through GitHub: Done

Status: done, closed on 2026-11-29. The repository takes no issues since
2026-11-04, and issues are switched off on `xo/usql`, so no tracker is left to
work through. W4k records the last sweep. Two parts were still open:

- W4b, which stops the scanner reports, moves to W87.
- 546, the busy loop, is dropped. It most likely involved `gohxs/readline`,
  which W8 removed from `go.mod`, and no reproduction of it exists.

The text below is from before the item closed.

93 issues and 24 pull requests are open, reviewed on 2026-09-23. Gemini and
DeepSeek were consulted on which are real. Where they disagreed, this file says
so.

### W4a. The nine scanner reports: close them

Issues 543, 556, 567, 568, 574, 575, 579, 580 and 581 are all dependency
scanner output from nine different users. `govulncheck` against the full build
reports that nothing reachable is affected: 0 vulnerabilities in usql's code,
0 in imported packages, and 3 in required modules that are never called, being
GO-2026-5932, GO-2022-0646 and GO-2022-0635.

They are not defects in usql, so close them. Both models agreed that a
shipped CLI is still operationally different from a library: enterprise
scanners read `go.mod` from the binary's build info and ignore reachability, so
a compliance gate can block the binary whatever `govulncheck` says. The reports
will therefore keep arriving, and closing them without changing anything is
only half an answer.

They disagreed on whether to keep one umbrella issue. Gemini said do not, it
attracts noise. DeepSeek said keep one for tracking. No umbrella issue is the
better call for a project this size.

### W4b. Stop the scanner reports recurring

Both models converged on the same four, in rough order of effect:

1. Run `govulncheck` in CI and publish its output, so the reachability answer
   is a build artifact rather than a claim in a comment.
2. Publish a VEX document with each release marking the unreachable findings
   `not_affected`. Modern scanners consume it and suppress the false alarm.
   This is the only mechanism that actually stops the reports at source.
3. Add `SECURITY.md` stating that usql tracks vulnerabilities through
   `govulncheck`, and that an unreachable transitive finding is ordinary
   dependency maintenance rather than a security incident.
4. Add an issue template for vulnerability reports that asks for `govulncheck`
   output showing a call path.

Keep taking the dependency bumps regardless. They are cheap and they clear most
scanners without any argument.

### W4c. Statement parsing

Issue 587 reports that a backtick-quoted identifier containing a single quote
flips the lexer quote state in the MySQL and MariaDB dialect. The next string
literal is unescaped a second time, and usql exits 0 after sending different
SQL than the user wrote. The same report names two silent no-ops: a statement
passed through `-f` with a trailing semicolon never runs, and any `-f` file
whose last statement lacks a trailing semicolon is discarded at end of file.
The code is `stmt/parse.go`. Pull request 591 fixes the backtick half only and
is rebased onto main locally as `pr-591`.

Issues 165, 166 and 505 are the same area: the `\\` separator, quoted string
processing, and a regression in quoted variable replacement. Fix them together
with W3 rather than piecemeal.

### W4d. Stability, which outranks everything else here

Issue 546, a busy loop at 100% CPU, and 464, a crash after executing a command.
Both models put these first and they are right: a CLI that spins or dies is
worse than one missing a feature. 546 is most likely the interactive loop
polling on EOF or an unexpectedly closed pipe.

Issue 371, high memory usage, has no heap profile attached. Ask for one and
close it if none arrives.

### W4e. `\copy`, which is the data path

Issues 254, 322, 397, 427, 458, 462 and 495. Gemini called this the top
priority after stability, on the grounds that a tool which mangles data or runs
out of memory on a large load gets dropped immediately. 397, 254 and 462 are
probably one fault, the NULL scan in `\copy`. See W14. 322 is a 500 MB file
failing, which suggests the copy reads a whole payload rather than streaming.

### W4f. Output faults, cheap and visible

Issue 448, numbers shown as `1.450817032e+`, is a formatting default and is
likely a small fix. Issue 509, control characters in a text field breaking the
output, needs the cell sanitised. Issue 504, `\dt` listing SQLite system
tables, is a missing `sqlite_%` filter. All three are quick and user facing.

Issue 516, csv disabling the pager, Gemini read as intended behaviour, since
csv is meant for redirection. Honour an explicitly set `\pset pager on` and
leave the default as it is.

### W4g. Driver-specific metadata: accept patches, do not write them

Issues 375, athena has no `\d`, and 440, no foreign keys on SQL Server. Gemini
was blunt and correct: one maintainer cannot write bespoke introspection for
fifty databases, most of which are not run locally. Label these for help and
merge contributions with tests. Do not spend core time on them.

### W4h. The terminal cluster belongs to W8

Issues 93, 122, 236, 483, 490, 508, 552 and 472 are all readline behaviour:
garbled input after alt-tab on Windows, DEL deleting a whole word, typing
switching to Ctrl, vi key bindings, the pager and prompt alternating. These do
not get fixed one at a time in usql. They close with the move to `xo/rline`.

### W4i. Questions, blocked on Discussions being enabled

Issues 263, 469 and 485 are questions, and pull request 360 is titled as one.
None can move, because Discussions is switched off for the repository.
Enabling it was a settings change for the maintainer. Discussions is enabled
now, and W4k says what became of these issues. Until then they stayed open,
because closing a question the author cannot re-ask elsewhere is worse than
leaving it.

475 was not an environment problem. gosnowflake printed a DBUS warning during
`--version`, which is a driver writing uninvited output. It no longer
reproduces: `--version` gives clean stdout and empty stderr with
`DBUS_SESSION_BUS_ADDRESS` unset, and gosnowflake is still linked. Closed as
fixed.

391 is usql running inside the Emacs shell on Windows, which is not a terminal,
so the prompt and the line editor are off. That is documented behaviour rather
than a defect, but W8 may change what is possible there, so it stays open
until the rline switch lands.

### W4j. Be ruthless with the rest

Both models said the same thing unprompted: for a project this size, close
anything over a year old that has no reproduction, no stack trace and no heap
profile, saying it can be reopened with one. Most will never be reopened. The
alternative is that the real bugs above stay buried under sixty that are not.

### W4k. The sweep of 2026-11-04

53 issues and 10 pull requests were open. Agents checked each one on main
2d674b7 against PostgreSQL 18, SQL Server 2025, SQLite and a Linux pty, and
Gemini and DeepSeek reviewed the findings. OpenAI could not answer, because its
API key was refused. The maintainer closed what was fixed or no longer applies:
the issues 595, 587, 552, 236, 516, 508, 504, 482, 472, 462, 440, 397, 320, 254,
172, 171, 412, 375, 72, 528, 505, 464, 176, 122, 93, 532 and 485, and the pull
requests 596, 524, 570, 360, 573 and 565. This corrects the subsections above:

- W4c: 587 is fixed by transit's grammar, and `-f` or a pipe now runs a last
  statement with no `;`, as psql does.
- W4d: 464 is gone with the old parser. 371 did have a profile: aligned output
  of 1.85 million rows took 1080 MB against psql's 228 MB. The setting
  `fetch_count`, psql's FETCH_COUNT, now shows a result in groups. 546 is
  being reproduced.
- W4e: usql streams `\copy`. In 322 the csvq driver holds the whole file,
  which W71 records. 427 is fixed: the copy passes each value as its
  `Value()`. 458 is W29.
- W4f: 504 and 516 are fixed. 448 is fixed on tblfmt v0.22.1: a float8
  prints as psql's float8out prints it.
- W4g: dbmeta now answers 375 and 440.
- W4h: closed with the move to rline. 490 and 483 did not reproduce, and
  rline v0.6.0 fixes 66, 414 and 215.
- W4i: 485 is answered. 263 has a README section on how input becomes
  statements. 469's unused `queries:` stub is gone from the sample.


## W5. `\echo -n` and `\warn -n` are erased by the line editor: Done

Status: fixed in rline v0.6.0 by its D67, with no change to usql. rline starts
the line in the column that the output left the cursor in. On 2026-11-29 a
run in a pseudo terminal showed `foo(not connected)=> ` with rline v0.14.0.
`TestEchoNoNewline` in `handler/handler_test.go` checks it. Issue 215 can be
closed.

Issue 215, which stays open as an issue because it is a defect rather than a
plan. Tier 1.

`\echo -n` and `\warn -n` suppress the trailing newline correctly, and then the
line editor clears the line before the next prompt is drawn, so the output is
never seen:

    (not connected)=> \echo -n foo
    (not connected)=>

psql leaves it in place and draws the prompt after it:

    postgres=# \echo -n foo
    foopostgres=#

The output is being written and then overwritten, so the fix is in how the
prompt is redrawn after a command that deliberately left the cursor mid-line.
That makes it a question for W8 as much as for the `\echo` implementation,
and it must be checked against `xo/rline` before being fixed in the current
in-tree editor.


## W6. Create a dbtest package: Dropped

Dropped on 2026-09-26. Do not start this work and do not reinstate it without
reading what follows.

The plan was to move the podman scripts in `contrib/` into a separate Go
repository that starts databases as containers, and to give that repository an
MCP tool so a caller could start a database for testing with a standard
configuration.

Most of what the package was for has been built in `dbmeta` instead. dbmeta
runs databases in containers across several versions and flavors of each
product, because it has to answer what each one supports, and that requires the
same container handling this item described. Building a second thing that
starts the same containers would leave two of them to keep working.

What this item wanted that dbmeta does not already provide is the MCP tool.
That is a small addition to dbmeta if it is still wanted, not a repository.

On 2026-09-27 the container configuration left `contrib/` as well. dbmeta's
`container` package and `dbrun` command replace `podman-run.sh`,
`podman-stop.sh`, `usql-test.sh` and every `podman-config` and `usql-config`
file. dbmeta records the products it does not model yet, with their images,
ports and setup steps, in its `docs/EVALUATION.md`. The sample `config.yaml`,
`usqlrc` and `usqlpass` files moved to `_samples/`.

## W7. Create a dbmeta package: Done

Done on 2026-10-02. W21 moved every metadata reader of usql to dbmeta, and
`go.mod` requires dbmeta since v0.1.0. `drivers/metadata` is gone. The text
below is from before the move.

Move the database metadata out of usql into its own repository, so that the
dbtpl project can share it. The code here is in `drivers/metadata/`.

The repository exists and is being built. As of 2026-09-26 it has models for
nine products and is working on SAP HANA. It records its design decisions in
`docs/PLAN.md` and its per product notes in `docs/DIALECT.md`, and it keeps a
`docs/USQL.md` describing how usql reads metadata today and what it would take
to read it from dbmeta instead.

Nothing has been removed from usql yet, and this item stays open until it is.
The migration plan is [DBMETA.md](DBMETA.md), and the work is W21.

Two facts about usql that the work needs, measured on 2026-09-26 against
`-tags all`:

Of 51 registered names, 21 have a metadata reader and 30 have none. Of the 21,
the gaps are only ever `\l` and `\dp`. See W18.

usql declares 19 interfaces in `drivers/metadata/metadata.go`. Fourteen are
leaf readers, aggregated by `ExtendedReader`. Seven of the fourteen decide
whether a command runs at all. The other seven decide how much `\d+` prints.

## W8. Switch to xo/rline: Done

Done on 2026-10-02, with W36. usql reads its input through
`github.com/xo/rline`, and `gohxs/readline` is out of `go.mod`. The text below
is from before the switch.

Replace the readline implementation with `github.com/xo/rline`. usql currently
depends on `github.com/gohxs/readline`, which has had no commits since 2017.
Issue 528 asks for this change and proposes `chzyer/readline`, which is the
upstream of `gohxs/readline`.

Several open issues point at the readline layer and can close with this work.
Issue 546 reports a busy loop at 100 percent CPU in static builds. Issue 508
reports input alternating between the pager and the prompt. Issue 552 asks for
vim mode. Issue 490 reports the delete key removing a whole word. Issue 483
reports the terminal behaving as though Control is held down. Issue 472 reports
that a tab character cannot be sent as input.


### Two replacement pull requests are closed

Both are closed rather than merged, because neither library is the
destination. 418 proposed `reeflective/readline` and 535 proposed
`chzyer/readline`, the upstream that `gohxs/readline` forked eight years ago.

535 was genuinely drop-in: the upstream's `AutoCompleter` is identical in shape
to the fork's. Taking it would have removed the unmaintained dependency today.
The cost is churn in a layer that is being replaced, which is the same
reasoning that froze `drivers/metadata`.

418 was mostly decoupling rather than a swap, and most of that work is already
done. `rline/rline.go:20` already declares an `IO` interface. The only
readline type that leaks outside `rline/` is `readline.AutoCompleter`, in
three places: `drivers/drivers.go:110`, `drivers/drivers.go:494` and
`drivers/completer/completer.go:113`. See W25.

usql stays on `gohxs/readline` until rline is ready. It has had no commits
since 2017.

### The readline label is the shared queue

Anything tagged `readline` on the tracker is rline's to plan for, and that
session has been told so. Thirteen issues carry it: 72, 93, 122, 215, 236, 320,
414, 472, 483, 490, 508, 528 and 552.

    https://github.com/xo/usql/issues?q=is%3Aissue+is%3Aopen+label%3Areadline

Deliberately not tagged, so the boundary is on record. 196 and 282 are about
which candidates autocomplete offers, which the metadata reader produces, not
how the editor behaves. 467 is prompt content and 516 is pager configuration.
422 and 342 are about where a password comes from rather than how it is read.

546, a busy loop at 100% CPU against `usql_static`, is tagged but unconfirmed.
The reporter's diagnosis, which they say came from an AI and nobody has
verified, is that the read loop stops blocking in a static build and returns
empty results. If that is right, it is rline's. If not, it is ours.

### What the rline session found, 2026-09-23

Two mechanisms behind the terminal cluster, worth recording because neither is
guessable from the issue titles.

The four-issue family, 93, 122, 483 and 490, where ordinary keys start acting
as if Ctrl were held. rline's escape decoder maps `CSI I` to Tab and `CSI O` to
F3. Those two sequences are focus-in and focus-out, which is what a terminal
sends on alt-tab, the trigger two of the four reporters named. A focus
notification therefore arrives as a keystroke, a spurious Tab opens the
completion menu, and the keys afterwards do something other than insert
themselves. The mis-decode is measured. That something else leaves focus
reporting enabled, and that this explains all four reports, are separate claims
and not yet shown.

508, the pager, is a different seam and not the other end of the same one.
dradtke reproduced it in twenty lines that import `usql/rline` directly with no
database and no usql, running `less` as a child while calling `Next`, and
confirmed with strace that `less` reads every other keypress. Two readers on
one terminal, with the kernel giving each input to whichever reads first. usql
starts the pager without suspending the line editor.

The rline session then reproduced it against its own port, with a control:
without a child holding the terminal the editor read 10 of 10 keys, and with
one it read 0 of 10. The child there was `cat` rather than `less`, and the
difference is the useful part. `cat` reads greedily in a loop and takes
everything. `less` reads one key and waits, which is why the report describes a
clean alternation rather than total starvation. **The split is a property of
the other reader, not of the bug.** So a fix that tunes the sharing rather than
ending it would behave differently against every program somebody sets `PAGER`
to.

rline needs an explicit contract for handing the terminal to a child and taking
it back. Two constraints on that design. The first pager invocation after
startup behaves and later ones do not, which the two-readers account does not
explain on its own, since two readers race the first time as readily as
the tenth. Either the first invocation differs, or it races and wins. And the
fix has to end the sharing rather than tune it, for the reason above.

472, sending a literal tab, is a feature request against rline rather than a
usql regression: `key.CtrlV` exists as a code with nothing implementing
literal-next, and bracketed paste is absent from the port and was absent from
isocline before it.

## W9. Clean up the documentation: Done

Status: done on 2026-11-29. The documentation site is https://usql.app. It is
built in the `xo/usql-site` repository, and GitHub Pages published it first on
2026-11-29. W33 holds the work to make the README shorter.

The text below is from before the item closed.

Create a friendly website and documentation site at usql.app.

`README.md` carries almost all of the documentation today, at roughly 64 KB in
a single file. Part of it is generated: `gen.go` rebuilds the driver table and
the link definitions from the build tags and from the dburl scheme registry, so
any new site must either keep that generation step or replace it.

## W10. Distribute through winget

Publish usql to the Windows Package Manager, so that Windows users install it
the way they install anything else:

    winget install usql

Windows is the platform with no first class route today. The release builds a
zip, and the README points Windows users at the release page or at `go install`.
Scoop was the previous answer and has been removed.

A winget submission is a manifest in `microsoft/winget-pkgs`, holding the
release URL, the SHA256 of the archive and the installer type. The release
workflow already produces both the archive and its checksum, so the manifest
can be generated and submitted from the same job that drafts the release.

This became more worthwhile once duckdb started building on Windows, because
the Windows binary now carries the same driver set as the others.

Decided on 2026-11-29: the identifier of the winget package is `usql.usql`. A
workflow submits each release to `microsoft/winget-pkgs`. It runs after the
maintainer forks `microsoft/winget-pkgs` and adds a token for it.

Built on 2026-11-29. `.github/workflows/winget.yml` runs komac 2.17.2 every 12
hours, at minute 13, and when it is run by hand. The workflow pins komac and
checks its SHA256. It adds each release to `usql.usql` with the zip of
windows-amd64. The workflow does nothing until the maintainer does these
steps:

1. Fork `microsoft/winget-pkgs`.
2. Store a classic token with the scope `public_repo` as the secret
   `WINGET_TOKEN`. A fine-grained token cannot open the pull request.
3. Submit the first version by hand, with `komac new usql.usql`: the
   InstallerType `zip`, the NestedInstallerType `portable`, and the
   NestedInstallerFiles `usql.exe` with the PortableCommandAlias `usql`. komac
   in the workflow changes the manifest of the last version, so it cannot add
   the first one.
4. Set the repository variable `WINGET_ENABLED` to `true`.

The README says that winget does not have usql yet.

Status on 2026-12-16: W10 waits for W92. The maintainer submits the first
version to `microsoft/winget-pkgs` after a release has a `usql.exe` that
SignPath Foundation signed. On 2026-12-18 that release became v0.23.0.


## W11. Report the three size defects upstream: Dropped

Dropped on 2026-12-16. Nothing is left to report. usql no longer uses go-ora
or the Dameng driver. The maintainer decided that the size of DuckDB is
acceptable, so `-rdynamic` of the DuckDB bindings is not reported upstream.

The text below is from before the item was dropped.

Measured on 2026-09-22 on linux/amd64, stripped with `-trimpath -ldflags "-s
-w"`. `docs/` holds no copy of the data. The numbers below are what the builds
reported.

### go-ora declares its character set tables as `int`

Update, 2026-11-29: this part is obsolete. go-ora is out of `go.mod` since
819ce83, on 2026-11-02, and the Oracle driver is `github.com/xo/oracle`. Its
module has no Go file larger than 1 MB, so nothing here is left to report. The
same commit removed `Build: !(linux && arm)` from the Oracle driver, and
4c8a5a4 later deleted `drivers/oracle/oracle.go`. Only `drivers/duckdb` keeps
that constraint now. The text below is from before the change.

`github.com/sijms/go-ora/v3/converters/string_conversion_new.go` is 11 MB of
generated Go in 78,264 lines. It holds one `NewStringConverter` with 236 case
arms, and each arm builds a converter from a `dBuffer []int` and an
`eBuffer map[int]int`. That is 789,555 numbers in the slices and 403,054 pairs
in the maps, 1,595,663 numbers in total.

The element type is `int`, which is 8 bytes, so the tables occupy 12.17 MB. The
binary reports 12.11 MB for them, so the two agree. No value in any table
exceeds 65535. As `uint16` the tables would be 3.04 MB, which is 9.1 MB smaller,
and usql carries Oracle in every default build, so that is 9.1 MB off every
binary usql ships.

The `eBuffer` maps cost again at run time. Go compiles a large map literal into
two static arrays and code that inserts every entry, so building one converter
allocates a map of up to tens of thousands of entries.

Report both to sijms, together with the separate `0x80000000` overflow that is
why `drivers/oracle/oracle.go` carries `Build: !(linux && arm)`.

### dburl v0.26.0 removes the Dameng schemes

Recorded because it changes what a user sees and arrives through a dependency
bump rather than through anything here. usql removed the Dameng driver on
2026-09-23 and left dburl alone, so `dameng://` currently reports that the
driver is not available. dburl is now removing the `dm` scheme and its `dm8`
and `dameng` aliases as well, in v0.26.0, after the same question was put to
that project separately. Once usql is on it the message becomes unknown
database scheme, which is more accurate.

usql is on v0.26.0, which removes them. The plan had been to pin to v0.25.4 and
keep the release boring, and the evidence went the other way. On v0.25.4 a
`dameng://` URL reports that the `dm` driver is not available and then prints
usql's rebuild hint:

    error: dm: driver not available

    try:

      go install -tags 'most dm' github.com/xo/usql@master

That hint is wrong. The `dm` build tag was deleted along with the driver, so
following it produces a binary that still cannot connect. v0.26.0 reports
`unknown database scheme` and prints nothing further, which is accurate.

**Put this in usql's release notes.** The error a user sees for a `dameng://`
URL changes, and it changes through a dependency bump rather than through
anything in usql's own history, so someone searching usql's changelog for it
would find nothing. All three forms are affected: `dameng://`, `dm://` and
`dm8://`. usql is clean either way, with no reference to `GenDameng` or to the
schemes outside this file.

`docs/RELEASE.md` says this since 2026-11-29, under "Removed drivers". On
dburl v0.59.0 all three forms print `error: unknown database scheme`.

### The duckdb promotion depends on dburl v0.25.4

Blocking, and not obvious from the diff. dburl's duckdb header matcher was
`regexp.MustCompile("^.{8}DUCK.{8}")`, and Go's `.` matches a rune rather than
a byte, so a checksum containing a newline or a valid multi-byte UTF-8 sequence
misaligns the magic. duckdb writes `DUCK` at offset 8 after an 8-byte checksum
that covers the fixed header block, so the value is constant per storage
version: detection is all-or-none per duckdb build, not per file.

Three constants have been seen. `67274d4c681e71c3` and `2eb427ecd613b61e` pass.
`06d76f27c2dab3b9` fails, and that is the one duckdb-go/v2 writes today, so
every database created by the version usql links is undetectable. Every form
fails once the file exists: `file:x.duckdb`, `x.duckdb`, `./x.duckdb` and an
absolute path, with three different error messages between them because `Parse`
reported any `SchemeType` failure as `ErrUnknownFileExtension`.

Fixed in dburl v0.25.4, which usql is on. Verified against the released module
with a file carrying the failing constant: all four forms, `file:x.duckdb`,
`x.duckdb`, `./x.duckdb` and an absolute path, open it and return the row.

dburl's own suite never caught it because `testdata/test.duckdb` has been
byte-identical since it was added in `95e9c5f`, and its checksum is one of the
passing ones. A real file was testing the matcher for its entire life and could
not vary.

duckdb is a base driver as of 2026-09-23, which makes the cost below apply to
the default build rather than only to `most`. `go build` with no tags went from
45.7 MB to 99.9 MB. Issue 446 asked for the promotion and had been declined
because duckdb was not available on Windows out of the box. That stopped being
true when the MinGW toolchain went into the release workflow. linux/arm still
excludes it through the `Build:` constraint, so the 32-bit arm build is
unaffected.

### duckdb-go-bindings passes -rdynamic

`github.com/duckdb/duckdb-go-bindings/lib/linux-amd64` passes `-rdynamic` in its
cgo LDFLAGS, which makes the linker export every symbol into the dynamic symbol
table. That table survives `-s -w`. duckdb costs 54.1 MB of a `most` build, and
almost all of it is that table.

Still true on 2026-10-31 with DuckDB v2.0.0. The flag moved to
`go.duckdb.org/libduckdb/linux-amd64` v0.20000.0, and duckdb now costs 72.8 MB
of a `most` build (W32).

### gorm-dameng imported the plugin package

Resolved by removing the driver on 2026-09-23, not by a report. It was the only
importer of Go's `plugin` package anywhere in the graph, and importing it has
the same effect as `-rdynamic`. Removing it took a build with every driver from
260.2 MB to 215.7 MB. duckdb still carries the same cost through `-rdynamic`.


## W12. `\chart file=NAME` should not need terminal graphics: Done

Status: done on 2026-11-29. `doExecChart` checks for graphics only when no
file is given, and prints `Wrote chart to file "NAME".` after it wrote the
file. `TestChartFile` and `TestChartErrors` in `handler/chart_test.go` check
it.

`doExecChart` in `handler/handler.go` returns `text.ErrGraphicsNotSupported`
before it reads its arguments. When `file` is set the chart is written to a file
as SVG and nothing is drawn in the terminal, so the check rejects a request it
could have served. Reproduce it by piping a statement into a build made with
`-tags charts`:

    printf 'select 1 as a, 2 as b \\chart type bar file=/tmp/out.svg\n' | usql sqlite3://:memory:

Move the check past the point where `cfg` is known, and apply it only when
`cfg.File` is empty. This is older than the charts build tag and is not caused
by it.


## W13. Shrink the charts stack: Done

Status: done, closed on 2026-11-29. ECharts, goja, echartsgoja and xo/resvg
are gone, and `go.mod` requires none of them. zuzu draws a chart and okage
draws its image, both in pure Go. The updates below give the sizes. Nothing
in the text below them applies any more, because each part names a library
that usql no longer links.

Update, 2026-11-11: zuzu draws a chart, in place of ECharts in goja, so
echartsgoja, goja and the embedded `echarts.min.js` below are gone. `\chart`
writes a Vega-Lite spec, and zuzu draws it in pure Go with okage. Measured on
linux/amd64 with `-trimpath -ldflags "-s -w"` and the tags of `build.sh -T`:

| build | bytes |
|---|---:|
| ECharts in goja, with okage | 199,261,576 |
| zuzu, with okage | 194,793,864 |
| `-tags no_charts` | 186,844,008 |

The change saves 4,467,712 bytes, 4.3 MiB. The renderer cost 12,417,568
bytes, 11.8 MiB, and now costs 7,949,856 bytes, 7.6 MiB. Of the code, okage's
`svg` package is the largest part at 0.57 MB, then zuzu's `vegalite` at
0.50 MB, the font tables and the shaping of go-text at 0.77 MB, and zuzu's
`dataflow` at 0.29 MB. The three IBM Plex Sans fonts that zuzu embeds are
0.61 MB. The rest is the tables of the runtime for that code.

Update, 2026-11-10: okage's `svg` package rasterizes a chart in place of
xo/resvg, so the row of `libresvg.a` below is gone, and so is the plan for a
lean build of it. Measured on linux/amd64 with `-trimpath -ldflags "-s -w"`,
a build with no tags is 12,114 KiB larger than a build with `-tags
no_charts`. The embedded `echarts.min.js` below still applies.

Update, 2026-11-05: usql has one build, and the chart renderer is in it, so
this now affects every build and every release. `no_charts` leaves it out, and
so does `no_drivers` unless the build names `charts`. The text below is from
before the change.

Charts are behind the `charts` build tag as of 2026-09-22, so this only affects
a build made with `-tags charts` or `-tags all`. Measured on linux/amd64 by
diffing a `-tags charts` build against a `-tags none` build, both stripped with
`-trimpath -ldflags "-s -w"`. The tag costs 12.4 MB, which splits as:

| part | cost |
|---|---:|
| `libresvg.a`, the Rust static library | 3.68 MB |
| `github.com/dop251/goja` | 1.69 MB |
| `golang.org/x/text` | 1.27 MB |
| `echarts.min.js`, embedded | 1.20 MB |
| Go standard library and runtime pulled in | 1.21 MB |
| `.gopclntab`, `.go.type`, `.eh_frame`, `.data.rel.ro` | 2.9 MB |
| `go:func` | 0.17 MB |

Two of those are usql's own modules and can move.

`echartsgoja.go:288` carries `//go:embed *.js`, which embeds `echarts.min.js`
verbatim at 0.98 MB. Minified JavaScript compresses about four to one, so
storing it gzipped and inflating it on first render would return roughly
0.75 MB. `compress/gzip` is already linked into most usql builds.

`libresvg.a` is the largest single piece. The xo/resvg session is designing this
and has confirmed the scope: keep the `text` and `system-fonts` Cargo features,
which are load-bearing, and drop `raster-images` and `svgz` for a lean variant
while leaving them on by default for other consumers. Do not scope work around
removing font shaping. A chart carries about ten `<text>` elements at
`font-family:sans-serif`, covering the axis labels, the title, the subtitle and
the legend, and `xo/resvg` sets `loadSystemFonts: true` at `resvg.go:89`.

`raster-images` is safe to drop for usql specifically, and that is a guarantee
rather than a sample: `metacmd/charts/charts.go` builds the option document from
a closed struct with five fields, Title, Legend, XAxis, YAxis and Series, none
of which can carry an image, a URL or a data URI. usql cannot emit `<image>`.

The 1.27 MB of `golang.org/x/text` is the collation tables that goja links for
locale-aware string comparison. It arrives through echartsgoja's dependency on
goja and is only avoidable by changing engines, which is not worth it.

That session has also split libresvg into one Go module per platform, released
in xo/resvg v0.9.1, with each `libresvg/<platform>` tagged v0.48.1 to match the
vendored resvg version. usql is on v0.10.0, which adds an embedded font for
that project's own tests and a `WithSansSerifFamily` option, and is the same
size. usql is on v0.13.0 now. Measured with an empty module cache, a
linux/amd64 build now downloads 11 MiB of archives rather than the 184 MiB of
the monolith, and each platform links only its own submodule. Note that
`go mod tidy` still records every platform module as an indirect require, so
`go mod download` with no arguments fetches all of them. A build does not.

That is a download win, not a binary size win: the charts build is 58.2 MB
either way, because it is the same archive. It does not resolve issue 494
either. See the resvg item under Lowest priority for what 494 actually needs.


## W14. NULL scan failures that remain: Done

Status: done, closed on 2026-11-29. Both places are fixed or gone:

- `\copy` takes a NULL since 690aca9, on 2026-10-11. `drivers/drivers.go`
  scans each source column into `destForScanType`, from `drivers/columns.go`,
  which takes a NULL.
- The pull requests for the metadata readers are moot. W21 deleted
  `drivers/metadata` in 7fd3d1f, and dbmeta reads all metadata.

The text below is from before the item closed.

The reported crash is fixed and released into main, and issues 307, 476 and 539
are closed. `drivers.NullSafeColumnType` chooses a destination that tolerates a
NULL while keeping the type information the alignment and time format need.
What is left is the same fault in two other places.

Pull requests 524, 526, 570 and 583 fix NULL scans in the metadata readers,
which build their own scan destinations rather than going through tblfmt.
Review and merge them, then decide whether a shared helper would serve them.

`\copy` has the identical fault at the `reflect.New(columnTypes[i].ScanType())`
near `drivers/drivers.go:595`. A NULL in a source column fails the copy. That
is issue 397, and issues 254 and 462 are probably the same fault. The
destination there is handed to `ExecContext` rather than printed, so the
mapping is not identical to `NullSafeColumnType`.


## W15. Output changes that came in with tblfmt v0.19.0: Done

Status: done on 2026-11-29. `docs/RELEASE.md` lists both changes under
"Drivers", next to the other changes of the output. tblfmt v0.24.0 still makes them: `floatString` and the decimal case
in `fmt.go` write `NaN`, `Infinity` and `-Infinity`, and `unsignedInt64`
makes a `uint` or a `uint64` a JSON string. JSON output is compact again
since then, and `docs/RELEASE.md` says so under `json_indent`.

The text below is from before the item closed.

Landed, recorded because they change what users see and may draw reports.

`NaN`, `+Inf` and `-Inf` now print as `NaN`, `Infinity` and `-Infinity`, which
is byte identical to psql 18.6. A uint64 is always a JSON string, so a MySQL
`BIGINT UNSIGNED` column is one JSON type for every row. json output is
indented rather than compact.

usql still passes `drivers.NullSafeColumnType` rather than
`tblfmt.WithUseColumnTypes`, and must keep doing so: the latter still builds
`reflect.New(ct.ScanType())`, which is the crash, and that is upstream of
anything tblfmt can fix.


## W16. Roadmap, moved here from GitHub issues

Eighteen issues that the maintainer filed, mostly in January 2021, as a roadmap
in issue form. They were never stale, only in the wrong place: a roadmap kept in
an issue tracker and a roadmap kept in this file are two roadmaps, and the
issue count then hides the real bug reports underneath them. Gemini and
DeepSeek were both asked where they belonged, and both said the duplication was
the problem. Gemini's answer, that this file is the source of truth and the
tracker is for defects and contributor-ready work, is the one taken.

They are closed on GitHub with a comment pointing here. Issue 215 stayed open
as a defect and is W5.

Anything below that is ready for someone else to pick up is to be filed again as
a narrow issue with acceptance criteria when that is true, rather than left
here with `help wanted` on it. That was the one real cost of the move, and it
is worth paying attention to: `is:issue label:"help wanted"` is how outside
contributors and aggregators find work, and this file is not indexed by any of
them.

### Already owned by another item

Four were closed because the work is described elsewhere in this file, not
because it was dropped.

137, a wrapper for the C readline library, wanted a standalone package with the
same interface as `rline`, selectable by build tag. W8 supersedes it. Done on
2026-10-02 with W8: usql reads its input through `github.com/xo/rline`, and
the old `rline` package is gone.

165, the special `\\` separator. psql accepts an escaped backslash as a
statement separator, and only the first one: `\x \\ select 1; \\ select * from
foo;` runs the first two and then reports `invalid command \`. W3. Since
2026-11-29, `\\` separates a meta command from what follows it on the line,
as in psql (W35). Since 2026-11-30, any other `\\` is an invalid command, and
a meta command that fails drops the rest of its line, as in psql. So the
example of the issue runs `\x` and `select 1`, reports `\\`, and drops `select *
from foo`. `TestBackslashSeparator` in `handler/quotes_test.go` checks it (W3).

166, quoted string processing and variable interpolation in metacmds. The
issue carries a full side-by-side of psql against usql covering `:{?name}`,
single and double quoted interpolation, standard escape decoding, `E''` style
escaping, and backtick interpolation. `testdata/quotes.sql` is in the tree and
is the reference. W3, and the largest single piece of it. Since 2026-11-30,
`TestQuotes` in `handler/quotes_test.go` checks each case of
`testdata/quotes.sql` with `\set` and `\echo`. usql matches psql in each case
but one: psql writes `:'name'` as an `E''` string when the value holds a
backslash, and usql does not. That case and three smaller differences are
open in W3. The first line of the file, `\set ECHO all`, is `\uset echo all`
in usql, by design.

217, additional variable types, evaluation and interpolation. A long proposal
that deliberately breaks from psql: extended variable types with their own
prefixes for connections and queries, plus shell and ruby style interpolation
and expression evaluation. W3 settles psql parity first, since this
builds on top of it.

### psql compatibility, still wanted

141 and 142, LaTeX and troff table output, both for psql parity. These belong
to tblfmt rather than usql. Done with tblfmt v0.21.0, which usql took on
2026-10-31 (11703d8). `\pset format` takes `latex`, `latex-longtable` and
`troff-ms`.

147, `\if`, `\elif`, `\else` and `\endif`. Done on 2026-11-05 as part of W36.
psql reads the expression as a boolean, and any other value is an error. An
earlier note here said that psql reads any string that is not empty as true.
That was wrong.

158, `\ef` and `\ev`, which need introspection in place first. Done on
2026-11-04 (2786cc2).

160, `\errverbose`, to show the detailed error information a driver can give
beyond the message. Done on 2026-11-08 (41e1991).

161, the `--echo-*` command line flags. Done on 2026-11-29. `-a` or
`--echo-all`, `-b` or `--echo-errors`, and `-e` or `--echo-queries` set the
new setting `echo` to `all`, `errors` or `queries`, as psql's `ECHO`. `all`
writes each line of a script or of `-c` before it runs. `queries` writes each
query before it runs. `errors` writes `STATEMENT:` and the failed query to
standard error. `\uset echo VALUE` sets it. `\set ECHO` is refused, as for
the other settings (D6).

374, document prompt formatting. The prompt escapes are W3. This is the
documentation half.

### Proposals, not scheduled

Decided on 2026-11-29: the proposals 144, 146, 154, 157, 162, 216, 217 and
267 move to GitHub Discussions. Each stays in this item until it is posted
there.

144, a shared buffer pool for table output. Recorded as needing a large
overhaul of tblfmt, which now has its own session, so this is a question to put
there rather than work to do here.

146, a `\copy` proposal, which predates the `\copy` that exists. The open
questions in it are still open, and item 4e holds the current `\copy` defects.

154, an expanded test suite covering SELECT, INSERT, UPDATE and DELETE against
each major database and syntax compatibility across all of them, plus the
popular non-major ones. W2 took the container half of this. The
per-database statement coverage is not done.

157, support for databases that have a Go API but no `database/sql` driver:
Redis, InfluxDB and IQL, Aerospike AQL, ArangoDB AQL, OrientDB SQL, Cypher and
SPARQL, JIRA JQL. Needs either a generic adapter or an overhaul of the drivers
package to admit non-SQL backends. Tier 3 holds the drivers that do have a
`database/sql` driver, and is the cheaper list.

162, `\j*` metacommands for processing fields with JavaScript in flight, with
`\jset` to define a function and `\j` to apply it to the current or last
statement buffer, composing with `\copy` for ETL. usql links no JavaScript
engine. The chart renderer used goja until zuzu replaced it (W13), so this
needs an engine of its own.

216, a `\values` command producing an ephemeral result set from expressions,
for testing, variable manipulation and named queries. Depends on 217's
evaluation syntax.

267, an `\import` proposal.


## W17. A password command hook: Done

Status: done on 2026-11-29. What was built:

- A named connection takes `password_command` in its map. The setting
  `usql.password_command` gives the command for every connection, and the
  command of the connection wins. The maintainer asked for a key at the top
  of `config.yaml`, but D6 gives every setting a section. So a
  `password_command` at the top of the file is an error that says to move it
  to `usql.password_command`. `\config`, `\uset` and `-O` set the setting.
- `handler.CommandPassword` runs the command when a URL has no password. It
  runs in `Open`, which `\c` and the start of usql use, for both
  connections of `\copy`, and for `-W`. `-W` asks for a password only when
  the command gives none.
- No command runs for a URL that has a password, for an opaque URL such as
  `sqlite3:file.db`, for a named connection of a driver and its parameters,
  or for a URL that dbfwd opens.
- `env.ReadPassword` runs the command through the shell of `env.Getshell`,
  with the environment of the section `env`. The standard input of the
  command is the protocol, the host, the port, the database and the username,
  as `KEY=VALUE` lines from `dburl.URL.Normalize`. When the URL names no
  user, the username is the user of the system.
- The first line of the standard output of the command is the password. Its
  standard error goes to the standard error of usql. A status other than 0,
  or no output, gives no password and no error.
- usql stops the command after a limit, with an error that names the
  command. `handler.passwordSeconds` holds the limit, and TestDocNumbers
  checks the README against it.
- usql does not print the password, log it, or put it in a variable.

The old text below says that usql resolves passwords through
`github.com/xo/dburl/passfile`, called from `env/env.go`. `env/env.go` only
ever called `passfile.Expand`, which expands a path. `handler/handler.go`
called `passfile.Match` to read a password from `.usqlpass`, until 8d944fe
removed that file on 2026-11-05. No code of usql reads a password through
`passfile` now.

Decided on 2026-11-29: the hook is a key `password_command` on a named
connection, with a global key as the fallback. usql gives the command the
protocol, host, port, database and username as `key=value` lines on standard
input. The first line of the output of the command is the
password.

The text below is from before the item closed.

Issue 422, accepted by the maintainer in the thread and moved here. Not started.

Let a user point usql at a command that returns a password, so a password
manager can be the source instead of a plaintext `.usqlpass`. The reporter has
twelve databases and keeps their passwords in KeePass. They explicitly did not
ask for KeePass support, only a hook, so that 1Password, Bitwarden, Vault,
`pass` and anything else can be wired up by the user.

The obvious design does not work. Making `.usqlpass` executable and running it
fails on Windows, which usql ships binaries for and where there is no execute
bit and a program needs an extension. The reporter noticed this themselves in
the thread and suggested naming the command in `.usqlrc` instead. Some setting
that names a command is therefore the shape to take, not a mode bit on the
existing file.

Open questions from the thread. What the command is given: the reporter
suggested the fields already used for a passfile lookup, meaning protocol,
host, port, database and user, with the driver name expanded to its full form
and the usual defaults filled in. And what the contract is: presumably the
password on stdout, a non-zero exit meaning no password rather than an error,
and a timeout so a hung helper does not hang usql.

Prior art worth reading before designing it. git's credential helpers solve the
same problem and have settled on a key-value protocol on stdin and stdout,
which is more extensible than positional arguments. psql has no equivalent, so
there is no compatibility constraint here and no reason to invent a
psql-shaped answer.

usql resolves passwords through `github.com/xo/dburl/passfile` today, called
from `env/env.go`. That package matches entries out of a file and has no notion
of running anything, so the hook belongs in usql above it rather than inside
dburl.


## W18. Two missing interfaces account for every metadata gap: Superseded by W21

Source: measured on 2026-09-26 while checking dbmeta's `docs/USQL.md`.

Superseded on 2026-09-27 by D3: no metadata reader is written in usql, so the
two interfaces are not added here. The measurement below stays, because it
says what W21 has to answer in `dbmeta`.

Of 51 registered names under `-tags all`, 21 have a metadata reader. Every one
of the 21 that fails a command fails on `\l`, on `\dp`, or on both. Nothing
fails `\d`, `\dt` or `\dn`.

    postgres pgx cockroachdb redshift sqlserver trino duckdb   11/11
    mysql mymysql memsql tidb vitess nzgo databend snowflake   10/11  no \l
    oracle godror                                              10/11  no \dp
    sqlite3 moderncsqlite                                       9/11  no \dp, no \l
    clickhouse                                                  8/11  no \di, \dp, \l
    impala                                                      6/11  no \da, \df, \di, \dp, \l

`\l` needs `CatalogReader`. `\dp` needs `PrivilegeSummaryReader`. So two
interfaces, implemented where the product supports them, take almost every
driver in usql to full coverage. That is a much smaller piece of work than a
ratio column suggests, and a ratio column is what hid it.

### Why the same gap appeared 21 times

The instruction was "implement the readers you can". That cannot be checked,
so it cannot fail, so it produced whatever happened. Naming the two interfaces
in prose is the weaker half of the fix.

The stronger half is a test over the driver registry: every registered name
either implements `CatalogReader` or has an entry in an exemption map giving
the reason it does not, and the same for `PrivilegeSummaryReader`. A
contributor cannot pass it by doing nothing, and a contributor who genuinely
cannot implement it writes one line saying why. The exemptions then become a
readable list of product facts instead of a silence.

Thirty of the 51 will need an entry on the first run. That is not the test
failing, it is the first time the gap has been written down. Expect a good
fraction of those entries to read "nobody tried" rather than "the product
cannot", because today the two are indistinguishable.

This shape is `TestEveryDialectIsMeasuredForParity` in dbmeta, which was
written for the same problem.

### One measurement artifact worth knowing

`drivers/metadata/impala/metadata.go:69` returns `struct{}{}`, commented as a
reader with no capabilities, when the handle is not a `*sql.DB`. It is
deliberate, but impala is the only driver that can lose all metadata support
without reporting anything.

## W19. Guard the numbers that documentation states: Done

Status: done on 2026-11-29. `TestDocNumbers` in `docs_test.go` checks 12
numbers that the documents state against the code. Each pattern holds the
unit of its number, and a pattern that matches no sentence fails the test.
It found three wrong figures:

- CONTRIBUTING.md said that there were four tests against a database. There
  are 5.
- RELEASE.md said that dbmeta records the types of 34 dialects. It records
  them for 35.
- RELEASE.md named the dialects that record no types. The list named Impala,
  which records them, and left out ArangoDB, Neo4j and SurrealDB.

The text below is from before the item closed.

Source: an exchange with the dbmeta session on 2026-09-26, in which four
separate figures across the two projects turned out to be wrong.

Prose decays silently. Four wrong numbers were found in one afternoon: four
open pull requests that were two, eight metadata commands that were eleven,
eight gating readers that were seven, and 47 drivers that were 51.

Every one of them was a right count of the wrong thing. So a test that checks
a number without also checking what is being counted catches none of them.

### Generate before testing

usql already solves this for its largest table. `gen.go` builds both README
driver tables from the dburl registry, so the table cannot drift, because there
is nothing for it to drift from. Generation is stronger than a test: a test
reports that prose is stale, generation means it never was.

Where a number can be generated, generate it. The test is for the residue.

### What the test looks like

Count the real thing, then search each document for a number claiming to be
it. Three details are load bearing:

1. Assert that every pattern still matches something. A pattern that stops
   matching is worse than a wrong number, because the test goes green and
   guards nothing.
2. Use one anchored pattern per claim. Two counts a sentence apart get read as
   each other otherwise.
3. Check the file the numbers are about, not only the files that cite it.
   dbmeta checked three files, skipped the one the numbers described, and that
   was the file that rotted.

Write the numbers as digits. A test cannot read "eleven".

Put the unit inside the sentence the test searches, so that changing the unit
breaks the test. Match `(\d+) registered names with a reader` rather than
`(\d+) drivers`.

## W20. Test that no driver writes global process state: Done

Status: done on 2026-11-29, with the cheap version at the end of this item.
`TestNoDriverWritesProcessState` in `globalstate_test.go` reads the global
process state after the init function of every driver has run. It fails when
any of these differs from what Go starts with: the defaults of slog and of
log, `flag.CommandLine`, `http.DefaultClient` and `http.DefaultTransport`,
`net.DefaultResolver`, `time.Local`, the standard descriptors, the
environment, the settings of the garbage collector, and the debug pages on
`http.DefaultServeMux`. It cannot see a call to `signal.Notify`.

It found five drivers that write global process state: voltdb, saphana,
chai, ydb and flightsql. W89 holds them.

The text below is from before the item closed.

Source: proposed by the dbmeta session on 2026-09-26, while writing
[DRIVER.md](DRIVER.md).

`docs/DRIVER.md` tells a contributor to read the upstream driver's `init()`
and to stop if it writes global process state. That is a question a person has
to remember to ask, which is the weaker form of the same check.

Make it a test. Walk the driver packages, resolve each imported upstream
driver module, and fail when package initialization calls any of:

    slog.SetDefault      log.SetOutput         log.SetFlags
    log.SetPrefix        flag.Parse            os.Setenv
    http.DefaultClient   http.DefaultTransport
    signal.Notify        rand.Seed             os.Exit

A driver may register itself with `database/sql` and do nothing else.

### Why this is worth building

It would have caught RamSQL before the merge rather than after. Its
`engine/log` called `slog.SetDefault` from `init` with a handler on
`os.Stdout`, and a default `slog` logger also redirects the standard `log`
package, so importing that one driver changed the output of the whole binary.
It was found by watching the test suite misbehave, which took far longer than
reading an import graph would have.

### The design questions to settle first

This is not a small test, and it is listed as an item rather than written into
the documentation change for that reason.

Deciding what counts as package initialization means following calls out of
`init()` rather than pattern matching a single file. `go/packages` or
`golang.org/x/tools/go/ssa` can do it. A cheap first version could search only
the direct `init()` bodies of the imported driver package, which would still
have caught RamSQL.

A second question is what to do about a legitimate hit. An exemption map with
a reason for each entry is the shape W18 already uses, and it keeps the test
from becoming something people delete.

A third is cost. Resolving every upstream module makes this slow, so it may
belong behind a build tag or in CI rather than in `go test ./...`.

### A cheaper version that is worth doing first

An empty `main` that imports one driver, and asserts that `slog.Default()`,
the standard `log` flags and prefix, `flag.CommandLine` and
`http.DefaultClient` are unchanged after the import. It answers the question
by observation rather than by analysis, and it needs no module resolution.

## W21. Migrate metadata to dbmeta: Done

Done on 2026-10-02. The move was committed on 2026-10-01, and `go.mod` requires
dbmeta from v0.1.0 on 2026-10-02. `docs/DBMETA.md` says what moved. The
sections below are the plan and the state before the commit.

Source: planned on 2026-09-26 with the dbmeta session, gemini and deepseek.

The plan is [DBMETA.md](DBMETA.md). This item exists so the work can be cited.
W7 is the dbmeta repository itself. W21 is usql's side of the move.

The boundary is that dbmeta reads, tblfmt renders, and usql decides what to
print. The writer does not move.

### The root cause this fixes

`drivers/metadata/metadata.go:120` declares `type Reader interface{}`. The base
reader is the empty interface, so every capability is a runtime type assertion,
and there are 52 of them outside tests. A driver that satisfies nothing
compiles, registers and passes the tests. That single line is why W18 exists.

### Order, which is not the order it was first described in

Two steps move earlier than first planned.

The formatter work comes before the reader swap. It is entirely internal, no
project outside usql imports `drivers/metadata`, and it is where the
psql-matching behavior lives.

Before even that, extract the psql-matching filtering out of `DefaultWriter`
with the current readers still in place, and confirm the output is unchanged.
dbmeta returns what the database says and does not shape results to match
somebody's output. Swapping a reader before that filtering moves changes usql's
output silently, as extra rows rather than as an error.

That step has no visible result, which is why it is the one most likely to be
skipped.

### The early win is not a native model

30 of 51 registered names have no reader. dbmeta's shared information schema
model answers 12 object kinds against any database with a standard
`information_schema`, with no per-driver query written. That adapter lands
coverage across a set of names at once, and it ships before any native model
moves.

MariaDB is the first native model to move. The command gain is one, `\l`,
because the mysql family lacks only `CatalogReader`. The gain worth having is
5 of 5 sections under `\d NAME` against the 4 answered today.

The largest gains are four products where usql answers nothing at all, because
their drivers register no reader: SAP HANA at 0 of 11 today against 11 of 11
and 5 of 5 with dbmeta, Firebird at 10 of 11, Cassandra at 10 of 11 and Presto
at 8 of 11. None can come early. SAP HANA has no `information_schema`, so it
needs a native model rather than the shared adapter.

### Two bugs this fixes rather than relocates

usql changes a password in seven drivers and escapes nothing. Each concatenates
the password into the statement, so a password holding a quote or a backslash
breaks it or sets the wrong thing. Correct escaping needs the server, because
the rule is `sql_mode` on MySQL and MariaDB and `standard_conforming_strings`
on PostgreSQL.

`drivers.Version` falls back to `SELECT version();` for any driver that
registers no version function. Oracle is not one of them: it registers one
through `orshared.Register`, which an earlier draft of this item missed.
Oracle's defect is different and is W22.

### Moving Oracle costs `\l` until dbmeta answers it

dbmeta's Oracle model registers no `Databases` query. Oracle is one of two
dialects there that cannot answer `\l`, recorded on the grounds that Oracle has
one database per instance and no list to read.

usql answers `\l` for Oracle today, for administrators only, through
`v$parameter`. So moving Oracle as things stand trades one command for
correctness everywhere else, going from 11 of 11 to 10 of 11 on that axis.

dbmeta will not write the query until somebody decides what `\l` means on a
multitenant Oracle server. `SYS_CONTEXT('USERENV', 'DB_NAME')` returns the
container name rather than the pluggable database name, and a listing that
names the container when the connection is to a pluggable database is worse
than no listing. If the answer is the pluggable databases visible to this
connection, there is a view for it. If the answer is the one database you are
attached to, it is a single row.

That decision is a dependency on dbmeta, not usql work. Pull request 570 pairs
`SYS_CONTEXT` with `all_db_links`, which lists links to other databases rather
than databases, which suggests usql's Oracle catalogs query is answering two
questions at once.

### The metadata layer is frozen

Decided on 2026-09-26. `drivers/metadata` takes no more changes before the
migration.

Small fixes are still worth having in principle, and both external reviews
argued for merging them, on the grounds that the migration has no date and main
ships to users today. The maintainer decided the other way: the layer is being
replaced, and churn in it costs merge pain for code that is going away.

So pull requests against the metadata readers are held rather than merged, and
the defects they report move to the migration instead. Held on this basis:

    524   oracle version query needs privileges an ordinary user lacks
    570   oracle catalogs query reads administrator-only views
    583   postgres catalog access privileges crash on NULL

A held pull request is not a closed one. Each defect has to survive the move,
which means W21 inherits them and the new readers have to answer for them.

### Implemented, waiting for a dbmeta tag

Implemented on 2026-09-30 and staged for review, following D4. usql reads all
of its metadata from dbmeta: the describe commands, tab completion, the
version, the current user and the change of a password. Every usql reader is
gone. `metacmd/describe` holds the commands, which print dbmeta's answers the
way psql prints them, and a small source of names for the completer.

It builds against a dbmeta checkout through a local `go.work`, and is not
committed until dbmeta has a tag for `go.mod` to require. The steps of
`docs/DBMETA.md` it covers are 0 to 2, 4 to 6, and the count of step 4.
Step 3, the information schema model for a database with no model of its own,
is dbmeta's to register, and the maintainer was deciding which databases get
one.

### Open decision

dbmeta has no release tag and its API is still moving. Whether usql depends on
an unreleased module, and whose cadence wins, was the maintainer's decision.
dbmeta tagged v0.1.0 on 2026-10-02, and `go.mod` requires it. The per-driver
shape of the move limits the exposure without removing it.

When usql calls dbmeta, choose the dialect from `u.Dialect`, which dburl
v0.32.0 sets, and never from `u.Driver`. Every PostgreSQL URL now has Driver
`pgx`, which is not a dbmeta dialect. `u.Dialect` is `postgres` for all of them,
`sqlite3` for moderncsqlite, `oracle` for godror, and `mysql` for TiDB,
SingleStore and Vitess. dbmeta's `docs/COMMANDS.md` says the same under "Wiring
usql up".

## W22. Metadata and version queries assume a privileged user: Superseded by W21

Source: found on 2026-09-26 while triaging pull requests 524 and 570. Answered
the same day.

usql's Oracle queries cannot be run by an ordinary user.
`drivers/oracle/orshared/orshared.go:38` reads the version from `v$instance`,
and the catalogs query reads `v$parameter` and `dba_db_links`. All three are
administrator objects. Pull requests 524 and 570 report this independently.

Nobody had asked usql's queries as anyone other than the administrator, because
the tests connect as a privileged user, so a query an ordinary user cannot run
passes every test here.

### Why this is superseded rather than open

dbmeta already solves it, measured rather than asserted. Its Oracle model
touches exactly one `v$` view in the whole model, which is the version query,
and uses `all_` views everywhere else. On Oracle 26ai as a user granted only
CREATE SESSION:

    SELECT version FROM v$instance                 ORA-00942, no such view
    SELECT banner FROM v$version WHERE ROWNUM = 1  answers

So usql prints a version for an administrator and nothing for anybody else, and
dbmeta prints one for both.

It is also not a one-off audit there. dbmeta runs `TestPrivilegeParity` in CI
on every push, asking every query as the administrator and as each lesser
principal the product has, with the results checked in. A query that starts
depending on who is asking fails their build.

The metadata layer here is frozen, so these queries move to dbmeta rather than
being fixed in place. The defect does not survive the migration. Pull requests
524 and 570 stay held.

### One caution that outlived the item

`SELECT banner FROM v$version` returns five rows on Oracle 11.2, one each for
the database, PL/SQL, CORE, TNS and NLSRTL. It became a single row in 18c.
dbmeta's query carries `WHERE ROWNUM = 1` and has since it was written. Pull
request 524 has no predicate and is nondeterministic on any server before 18c.

## W23. Variables need a scrub, and `\copy` does not resolve them: Done

Status: done, closed on 2026-11-29. `connURL` in `metacmd/cmds.go` resolves
each database of `\copy`: a named connection of `\cset` or of the
configuration file, a URL, or a path. It passes the result to `drivers.URL`,
so one code path handles every case (2cda776, on 2026-11-27). The cases
"copy cset", "copy config" and "copy url" in `connect_cli_test.go` test it.
The scrub of the variables happened in W61, which moved the settings to
`\uset`, and in W80, which made one configuration model.

The text below is from before the item closed.

Source: issue 495 and pull request 542, triaged 2026-09-26.

`\copy` goes straight to `dburl.Parse` on its source and destination, so a
connection variable set with `\cset` is not resolved. Issue 495 reports it:

    \cset MSSQL mssql://USER:PASS@HOST:PORT/DATABASE
    \copy MSSQL csvq://. 'YYY'
    error: invalid database scheme

`\c MSSQL` works, and `\copy` with the URL spelled out works. Only the
combination fails.

Pull request 542 is closed rather than merged. It resolved the variable but
then hand-built a `dburl.URL` from a driver and a DSN instead of going through
`dburl.Parse`, which leaves `Host`, `User`, `Path`, `RawQuery` and `GoDriver`
empty. `drivers.Open` passes the whole URL to any driver with its own `Open`,
and six have one: cassandra, moderncsqlite, pgx, postgres, sqlserver and
vertica. So it would have broken `\copy` for postgres and pgx, which are the
drivers most likely to be used with it.

The correct shape is to resolve the variable to a connection string and pass
that string to `dburl.Parse`, so that one code path handles both cases.

### This is part of a larger change

Variables in general are getting a clean up, and this fix belongs inside it
rather than ahead of it. Doing it piecemeal means touching `\copy` twice.

## W24. Read a command or a script from standard input: Done

Status: done on 2026-11-29. `usql -f -` reads the whole script from standard
input, as psql does. An error names the input `<stdin>`. A second `-f -`
runs nothing, because standard input is already read. `-c -` runs the text
`-`, as in psql, so the first line below asks for more than psql does.

The text below is from before the item closed.

Source: pull request 479, triaged 2026-09-26. Planned for the next major
release.

`usql -c -` and `usql -f -` are to read from standard input, which is what
psql does.

Pull request 479 is closed rather than merged. It called `scanner.Scan()`
exactly once on a `bufio.Scanner` with the default line splitter, so it read
only the first line and silently discarded the rest of a piped script. It also
deleted two imports that are still used, and it predates two years of changes
to `run.go`.

The feature is wanted. Read all of standard input rather than one line, and
decide what `-f -` does when it is given more than once.

## W25. Stop leaking `readline.AutoCompleter` out of the rline package: Done

Done on 2026-09-26. W8 later removed the `rline` package of usql and
`gohxs/readline`, so the files named below are gone.

Source: found on 2026-09-26 while triaging pull requests 418 and 535.

`rline/rline.go:20` already declares an `IO` interface, so usql is mostly
decoupled from its line editor already. One type escapes:

    drivers/drivers.go:110              NewCompleter field on drivers.Driver
    drivers/drivers.go:494              NewCompleter func
    drivers/completer/completer.go:113  NewDefaultCompleter func

`readline.AutoCompleter` is in the public `drivers.Driver` struct, so the line
editing library reaches into the driver API. Every driver that supplies its own
completer names the type.

Declare the interface in usql and change the three signatures. The interface
has one method, so this is not inventing an abstraction, it is naming one that
already exists under a different package.

This is deliberately not shaped for any particular library. It is the part of
pull request 418 that is worth having regardless of which editor wins, and it
means W8 does not have to change the driver API.

## W26. Prompt formatting: PROMPT2, PROMPT3 and the documentation: Done

Done on 2026-11-30 with rline v0.15.2 (its D96): each row of an entry after
a line end has its own prompt2, so `%R` and `%l` show the state and the
number of that row, as in psql. `RowPrompt` in `handler/handler.go` is the
function that rline's `WithRowPrompt` calls with the text before the row.
`%R` shows `'` in a string, `"` in a quoted name, `$` in a dollar quote, `*`
in a block comment, `(` in parentheses that are not closed, and `-`
otherwise. psql shows `@` only in prompt1, and so does usql. `feed.State`
finds the state in the parse of transit's usql grammar. The grammar has a
node for each string, quoted name, dollar quote and comment, and one that is
not closed runs to the end of the text. It has no node for a parenthesis,
so `feed.State` counts them in the SQL text of the open statement, as the
scanner of the grammar does. A MySQL name between backticks and a SQL
Server name between `[` and `]` are quoted names in the grammar, so they
show `"`. A block comment does not nest in the grammar, where it does in
psql. `%l` counts the lines of the statement that is open at the end of the
text before the row, with the text that the source holds and has not fed,
such as that of `\e`. A row that only wraps shows prompt2 with `-` for `%R`
and the number of the second row for `%l`. The tests are `TestState` in
`feed/state_test.go`, and `TestRowPrompt` and `TestRowPromptTyped` in
`handler/prompt_test.go`.

Progress, 2026-11-29: all of this item is done except two escapes. `%R`
cannot show the state of each row until rline has a prompt for each row
(rline's backlog item 33), and `%l` is not written. What is done:

- The new setting `prompt3`, with the default `>> ` as in psql, is the prompt
  for each row of a `COPY ... FROM STDIN` that is typed at a terminal. Its
  `%R` shows nothing.
- The escapes `%w`, `%~`, `%:name:`, `` %`command` ``, `%[` and `%]` work as
  in psql. `%w` counts terminal columns and not bytes, and does not count
  the text between `%[` and `%]`.
- `%0xNN` gives the byte with the hexadecimal code NN. Before, a code with a
  letter, such as `%0x1b`, did not work.
- The comment above `Prompt` in `handler/handler.go` lists every escape.

Progress, 2026-11-30: `%l` is done. It shows the number of the line in the
current statement, from 1, as in psql. The count starts again after a
statement is sent, after a meta command and after an interrupt, as psql's
`stmt_lineno` does. In prompt1 it is the number of the first row of the
entry. rline draws one prompt for all the rows after the first, so prompt2
shows the number of the second row on each of them. A number for each row
waits on rline's backlog item 33, as `%R` does. psql does not count a line
that ends inside parentheses, a string or a comment. usql counts each line
that is not empty, which is what psql's documentation says. `%R` is the one
escape that is still open.

Source: pull requests 577 and 578, closed 2026-09-26. To be done differently.

usql has `PROMPT1` and nothing else. `handler/handler.go` already documents
`%w` as "Whitespace of the same width as the most recent output of PROMPT1.
This can be used as a PROMPT2 setting", so the documentation already describes
a variable that does not exist.

Pull request 577 added `PROMPT2` with a default of two spaces and implemented
`%w` by tracking the last rendered prompt width on the handler. Pull request
578 added a prompt formatting section to the README and stated that `PROMPT2`
and `PROMPT3` use the same escape sequences. Neither adds `PROMPT3`, so 578
documented two variables that do not exist and one that another pull request
was adding.

Both are closed because this is being done differently and soon.

### What has to be true when it is done

`PROMPT2` is the continuation prompt for a statement spanning several lines.
`PROMPT3` is what psql prints while reading `COPY` input, so it needs the copy
input path rather than only a variable. Adding the variable without that path
makes it inert.

If `%w` is implemented, its width has to be measured in terminal columns rather
than bytes or runes, because a prompt usually carries colour escapes and may
carry wide characters.

Do not document a prompt variable before it works. That is how the current
state arose.

prompt2 done on 2026-10-30. It is the setting `prompt2` of `\uset` (W61), and
rline draws it on the rows after the first in an entry. Its default is the
same as prompt1's, and `%R` shows `-` in it. A row inside a string or a
comment still shows `-`, because rline draws one prompt for all the rows after
the first. prompt3 and `%w` are open. A prompt for each row, so that `%R`
shows the state of that row, waits on rline's backlog item 33. This point
moved here from W36 on 2026-11-29.

## W27. Retire, replace and regroup drivers: Done

Source: a review of every driver on 2026-09-27, with Gemini. DeepSeek was asked
five times and returned nothing each time. The maintainer made the decisions
below the same day. Module dates come from the Go proxy.

Remove these four. Each also drops its scheme from dburl, which has been told:

- mymysql, `github.com/ziutek/mymysql`, last released 2015-01-09.
  `go-sql-driver/mysql` covers the same database.
- adodb, `github.com/mattn/go-adodb`, last released 2018-05-15. odbc covers
  it. The `oleodbc` override goes with it.
- sapase, `github.com/thda/tds`, last released 2019-09-27. `SAP/go-ase` last
  changed on 2025-05-22 and is not a replacement.
- ignite, `github.com/amsokol/ignite-go-client`, last released 2019-01-04.

Switch these three to a maintained module:

- flightsql moves to `github.com/apache/arrow-go/v18`, v18.8.0. That module is
  already an indirect dependency, so this removes a second Arrow tree.
- maxcompute moves to `github.com/aliyun/aliyun-odps-go-sdk/sqldriver`,
  v0.4.26. It registers as `odps` and takes a different DSN, so dburl's
  generator changes with it. The SDK carries its own Arrow package, so check
  the dependency weight before merging.
- postgres moves from `github.com/lib/pq` to `github.com/jackc/pgx/v5/stdlib`.
  DSN handling, error text and type mapping change, so re-record the
  `cli_test.go` goldens and run it against a live database before release.

Regroup these two:

- csvq moves from `base` to `most`. It is finished rather than broken.
- h2 moves to `bad`, as triage before removal. `github.com/jmrobles/h2go` last
  released on 2020-11-14.

Keep these two, on forks that the maintainer started:

- cassandra. `github.com/MichaelS11/go-cql-driver` last released on
  2020-09-20 and wraps `gocql/gocql`, which has since moved to
  `github.com/apache/cassandra-gocql-driver/v2`.
- couchbase. `github.com/couchbase/go_n1ql` last changed on 2022-03-03.

Both forks bring the code up to modern Go. usql and dburl switch to them when
they exist.

As of 2026-09-27 the removals, both regroupings, and the flightsql and
maxcompute switches are done, on dburl v0.31.0. usql registers the odps driver
under `maxcompute` as well, because that is the name dburl gives the scheme.

The postgres switch is done too, on dburl v0.32.0, following dburl's D22.
`postgres://`, `cockroachdb://` and `redshift://` reach pgx, which is now in
`base` and also answers to the `postgres` build tag. lib/pq stays supported
as `drivers/libpq`, in `most`, and dburl sends `pq://` and `libpq://` to it.
It still registers as `postgres`, which is lib/pq's name in `database/sql`.

The Cassandra fork is done. The cassandra driver uses `github.com/xo/cql`
v0.1.0, which wraps `github.com/apache/cassandra-gocql-driver/v2`. It returns
the real connection error, so usql no longer captures the gocql log to find
it. A NULL now shows as empty rather than as a zero value.

The Couchbase driver is replaced by `github.com/xo/dbimp/couchbase` v0.1.0,
written in dbimp rather than forked from `go_n1ql`. It registers as
`couchbase` and takes only a `couchbase://user:pass@host:port/` URL. It
landed with dburl v0.33.0, which renamed the scheme from `n1ql` and keeps
`n1ql` and `n1` as aliases, following dburl's D25. usql adds
`txtimeout=30m` to a URL that has none, because the server ends a transaction
after 15 seconds by default. It does not set `durability_level`, and a
single-node server needs `durability_level=none` to commit a transaction.

Netezza was removed on 2026-09-29, and its scheme goes from dburl. The
maintainer decided it: the driver was never tested, nobody is known to use it,
and no copy of Netezza is available to test with.

Most driver packages under `drivers/` have no `Group:` line and fall to
`most` by default, which breaks rule 10 in `AGENTS.md`. Add the line to each
as they are touched.

Done on 2026-11-05. usql has one build, and the groups and the `Group:` line
are gone, so the paragraph above no longer applies. Rule 10 of `AGENTS.md`
now says that every driver is in the one build. h2, which went to `bad` as
triage, is removed, and so is gizmosql, the other driver in `bad`. dburl
v0.56.0 drops both schemes. Everything else above was already done.

## W28. Statement handling for ODBC, csvq, Athena and Cosmos: Done

Status: done on 2026-11-29. The maintainer decided the two parts that were
open:

- ODBC's `usql_trim` is dropped for good. usql ignores the key, and
  `dburl.OdbcIgnoreQueryPrefixes` still keeps it out of the DSN.
- csvq's `SHOW` prints nothing, because csvq prints its answer and returns
  no rows. usql does not change it, and RELEASE.md says so under "Known
  gaps".

Athena and Cosmos were done before. dbmeta sets `TerminatorStripped` in its
`athena` and `cosmos` models, and `drivers.Process` in `drivers/drivers.go`
removes the trailing semicolon for it, with no code for either database.

The text below is from before the item closed.

Source: requested on 2026-09-30, while dbmeta took over the grammar of each
database as its D143.

Four drivers changed a statement before usql ran it, through the `Process` field
of `drivers.Driver`. The maintainer removed those hooks. What a database does
with a statement belongs in dbmeta's syntax options, applied for every driver of
it, and that needs a larger design than D143. Each database is taken on its own.

What each hook did, and what is lost until this item is done:

- ODBC stripped a trailing semicolon, unless the statement ended with `END;`,
  when the URL set `usql_trim`. The key is now ignored.
  `dburl.OdbcIgnoreQueryPrefixes` still keeps `usql_` keys out of the DSN.
- csvq ran a `SHOW` statement as exec and pointed csvq's output at standard
  output, because csvq prints the answer to `SHOW` rather than returning rows.
  `SHOW` now prints nothing.
- Athena and Cosmos stripped a trailing semicolon.

The other `Process` hooks, in arangodb, influxdb, neo4j and surrealdb, did
nothing but run every statement as a query. That became the `AlwaysQuery`
field, and `Process` is no longer a field of `drivers.Driver`. W54 later moved
the fact to dbmeta, as `Info.EveryStatementIsAQuery`, and the field is gone.

### Open for discussion

The maintainer is thinking of removing ODBC, Athena and Cosmos, because none of
them can be tested against a server that CI can start. The maintainer wants to
keep csvq, and to discuss it with others first. Nothing is removed until that
discussion.

### What has to be true when it is done

- dbmeta holds the rule for each of the four that is kept, and usql applies it
  with no code for that database.
- No code in usql changes a statement's text for one database.

## W29. Move the SQL of \copy into dbmeta: Done

Done on 2026-11-30, on dbmeta v0.52.0 (its D310). `drivers.Copy` in
`drivers/copy.go` does these steps:

1. It refuses a target that `dump.Support` gives no `Source` or no `Load`, with
   `drivers.ErrCopyNotModeled`, which names the driver. csvq, Redshift,
   BigQuery, Couchbase, Neo4j and Pinot are refused today. Redshift and
   BigQuery have a model with no type functions.
2. It splits the target into the table and its list of columns at the commas
   outside quotes, and splits each name with `Dialect.SplitIdentifier`, which
   folds it. `dump.ResolveTable` finds the table as the database finds it,
   and `dump.ReadTable` reads it.
3. `dump.NewTargetLoader` takes the dialect of the source as `from`, and
   `Loader.WithColumns` takes the list of columns of the target.
4. It runs `Loader.SourceSession` on the connection of the source before the
   query, and `TargetSession`, `Prologue` and `Epilogue` on the connection of
   the target.
5. It converts each row with `Loader.Args`. The INSERT of `InsertArgs` takes
   `BatchSize` rows, and each batch commits alone.

The `Copy` hook of `drivers.Driver` now takes a `drivers.CopyTable` and a
`*drivers.CopyRows`, which gives the converted rows. pgx and lib/pq keep their
COPY. `drivers.CopyWithInsert`, `drivers.FlexibleCopyWithInsert`,
`drivers.CopyWithInsertNoTransaction` and `drivers.CopyTarget` are gone.
`TestCopyEmbedded` copies between SQLite, DuckDB and csvq. `TestCopyValues`
copies a MySQL `TIMESTAMP` and a SQL Server `UNIQUEIDENTIFIER` on dbrun's
servers. It passed on mysql-8.4 and sqlserver-2025 on 2026-11-30, with the
client in `TZ=Asia/Bangkok`.

Done on 2026-11-30 with dbmeta v0.53.0 (its D312): `copyTableName` in
`drivers/copy.go` splits the name of the table with `Dialect.SplitIdentifier`,
and so does `copyLoader` for each column. A name between brackets, such as
`[dbo].[t]` on SQL Server and SQLite, works again. The split of the target
into the table and its columns stays in usql, and it now also knows the
brackets of SQL Server and SQLite. A name with more than a schema and a table
is refused, as before. So is a name with an empty part, such as `.t` or SQL
Server's `db..t`, which names the default schema of a database. `\copy` took
no database before the schema, so it takes none now. The tests are
`TestCopyTableName` and `TestSplitCopyTarget` in `drivers/copy_test.go`, and
`TestCopyEmbedded`, which copies into `[main].[Odd.Name]([a,b], [name])` on
SQLite.

Decided on 2026-11-29: `\copy` builds its INSERT with the `Loader` of
dbmeta's package `dump`, from the target table. `\copy` refuses a database
that dbmeta does not model.

Held back on 2026-11-29. A change was built that day on dbmeta v0.51.1, and it
is not merged. `NewLoader` applies the session clock and the uuid byte order
of the target to values that another driver gives. With it, a MySQL
`TIMESTAMP` moves by the local offset, and a uuid copied into SQL Server gets
its bytes swapped. On 2026-11-29 usql asked dbmeta for these:

- `NewTargetLoader`, which takes the dialect of the source and its
  `SourceSession`.
- `Loader.WithColumns`.
- `Capability.Load`.
- A SQLite date bound as the text that the dump writes.
- `ReadTable`.
- `ResolveTable`, which usql can do without.

Source: requested on 2026-09-30. After the metadata readers went to dbmeta (D4),
the `Copy` hook of `drivers.Driver` holds the last SQL that usql writes for one
database or another. It needs a careful design, like W28. The maintainer set it
due before the next release, on 2026-10-02.

What `\copy` builds today:

- `drivers.CopyWithInsert` and `drivers.FlexibleCopyWithInsert`, in
  `drivers/drivers.go`, write `INSERT INTO table VALUES (...)`. Each driver
  passes the placeholder of its database: `$1` by default, `?` for ClickHouse,
  csvq, DuckDB, Exasol, MySQL, SQLite and Trino, `:1` for Oracle, and SQL
  Server's own. Impala runs the inserts outside a transaction.
- The same code, and the pgx and libpq drivers, find the columns of the target
  with `SELECT * FROM table WHERE 1=0`, or `SELECT cols FROM table WHERE 1=0`
  when the target names its columns.
- pgx and libpq then use the COPY protocol of their Go driver, through
  `CopyFrom` and `pq.CopyIn`. That is a feature of the driver, and D5 keeps it
  in the driver.

The placeholder, the insert statement and the query for the columns of a
table all describe the database, so by D5 they belong in dbmeta. The design
has to decide how a client asks dbmeta for them, and what happens for a
database that dbmeta has no model for.

### Other SQL that is still in usql

A search of every Go file outside the tests found no other statement that
reads metadata, runs DDL or changes a password. These remain:

- `Version` hooks for seven databases that dbmeta has no model for: Athena,
  csvq, ArangoDB, Neo4j and YDB run a query, and SurrealDB and InfluxDB call
  their client library.
- Two fallbacks in `drivers/drivers.go` for a database with no model:
  `SELECT version();` in `Version` and `SELECT current_user` in `User`.
- Text in `metacmd/describe` that is printed and never run: the
  `FOREIGN KEY ... REFERENCES` line built for SQLite, the `CHECK (...)` around
  an expression from information_schema, and the `CREATE OR REPLACE VIEW`
  line that `\sv` puts above a definition.
- The keyword tables in `drivers/qtype.go`, which decide whether a statement
  returns rows. They hold statements of PostgreSQL, MySQL and CQL.

A maintainer decides which of these move to dbmeta, and in which item.

## W30. Research an ODBC driver written on purego: Done

Done on 2026-10-07. `github.com/xo/odbc` v0.1.0 is that driver, pure Go on
purego, with no cgo, and usql uses it. The crash that it has in usql's default
build, and the question of its metadata, are in W40.

Source: requested on 2026-09-30.

Research a new ODBC driver for `database/sql`, written from the start on
`github.com/ebitengine/purego`. purego calls C functions from Go without cgo,
by loading the shared library at run time.

usql's `odbc` driver uses `github.com/alexbrainman/odbc`, and the README marks
it as needing cgo. So it is left out of a build without cgo, and CI installs
`unixodbc-dev` to build it. A driver on purego would load the ODBC driver
manager, such as `libodbc` from unixODBC, iODBC or `odbc32.dll`, when a
connection opens.

Questions for the research:

- Which platforms purego supports, and whether it can call every ODBC
  function the driver needs, including those that take callbacks or pass
  structs by value.
- How the driver finds the driver manager on each platform, and what error a
  user sees when there is none.
- How the data types of ODBC map to Go, and how that compares with
  `alexbrainman/odbc`.
- How to test it in CI against a real database through a real ODBC driver.
- Whether it lives in the xo family, and under which name.

This bears on W28, which asks whether ODBC stays in usql at all. A driver
without cgo could join the `most` group, and it could be tested.

## W31. The rest of psql's describe commands: Done

Status: done, closed on 2026-11-29. Two of the three differences at the end
of this item are fixed:

- A result with columns and no rows prints its header since tblfmt v0.21.0,
  which usql took on 2026-10-31 (11703d8).
- `\dP` takes the letters `i`, `t` and `n` since c74c6db, on 2026-10-09.

The third, the second pattern of `\dAc` and `\dAf`, moved to W46.

Source: requested on 2026-09-30, once W21 put all of usql's metadata on dbmeta.

Status: Implemented, and committed with W21 on 2026-10-01.

usql now answers every command in dbmeta's `docs/COMMANDS.md` that dbmeta has
a query for. `metacmd/describe/lists.go` holds one spec for each: the query,
psql's title, and psql's columns. `metacmd/cmds.go` routes the commands, and
`TestEveryListIsACommand` checks that each spec is reachable. The new commands
are `\dA`, `\dAc`, `\dAf`, `\dAo`, `\dAp`, `\db`, `\dc`, `\dconfig`,
`\dC`, `\dd`, `\dD`, `\ddp`, `\dE`, `\des`, `\det`, `\deu`, `\dew`,
`\df` with `anptw`, `\dF`, `\dFd`, `\dFp`, `\dFt`, `\dg`, `\dl`,
`\lo_list`, `\dL`, `\do`, `\dO`, `\dP`, `\drds`, `\drg`, `\dRp`,
`\dRs`, `\dT`, `\du`, `\dx`, `\dX`, `\dy`, `\sf`, `\sv` and `\z`.

Two fixes came with them. `\dS+`, `\dtS+` and every other form with both S
and + were unknown commands, because a command name expanded each letter in
brackets alone. And a pattern now shows the objects of the system, as psql
does, which checks `!showSystem && !pattern`.

### What is still different from psql

dbmeta added the fields these commands lacked as its D147: the whole
definition of a function for `\sf`, the value with its unit for `\dconfig`,
the size for `\dT+`, the storage type for `\dAc`, the applicable types for
`\dAf`, the ICU rules for `\dO`, psql's columns for `\dX`, and the token map
for `\dF+`. usql prints all of them. These differences remain:

- An empty result prints `(0 rows)` with no title and no header. tblfmt does
  this for every result, not only for describe commands.
- The second pattern of `\dAc` and `\dAf` matches the name of the class or
  family, where psql matches the input type. dbmeta takes a name.
- `\dP` takes no `itn` letters.

A describe command now reads a name between double quotes as it is written,
as psql does. Before, usql removed the quotes before the pattern was folded,
so `\d "Foo"` looked up `foo`.

## W32. Review the size that each driver adds to the binary: Dropped

Dropped on 2026-11-05. The maintainer decided that usql has one build, with
every driver, and that DuckDB stays in it. So the question of a group of its own
for DuckDB is closed, and no driver can move between groups. The measurement
below is the last one. `./size.sh`, which takes no `-g` now, still measures each
driver of the one build and the chart renderer, which is now in that build. A
driver whose share grows a lot is a question for a maintainer: keep it, or find
a smaller module. The steps below, with their groups and `-g`, are from before
that decision.

Source: requested on 2026-10-01. Measure again at each of these times:

- Before a release.
- After `update-deps.sh` moves the dependencies.
- When a driver is added or switched to another module.

Run `./size.sh -g most`, which measures the drivers that a release ships, and
replace the table below. CONTRIBUTING.md says how the script works. A driver
whose share grows a lot is a question for a maintainer: keep it in `most`, move
it to `all`, or find a smaller module.

### The measurement of 2026-11-02

`size.sh` divides by 1,048,576 but printed "MB" until 2026-11-02, so every
figure of this item, then and now, is in MiB. It now prints MiB.

A release build with every driver of `most` was 178.6 MiB, stripped, with
go1.27.2 on linux/amd64, against 185.2 MiB on 2026-10-31: 6.6 MiB less. Three
things moved it:

- Oracle moved from sijms/go-ora to xo/oracle (W66). Leaving it out now saves
  3.4 MiB, against 13.5 MiB with the character set tables of go-ora.
- transit v0.7.0 wrote the PostgreSQL, Oracle and SQL Server grammars again,
  and they are smaller. It also added grammars for SQLite, DuckDB, ClickHouse,
  Trino, Neo4j, SurrealDB and YDB, which usql maps (W58). The grammars are
  16.1 MiB of symbols, against 21.6 before. They are not a driver, so the
  table does not show them, and no build tag leaves them out.
- The dependencies moved with `update-deps.sh`. DuckDB stays at v2.0.0 and
  still saves 72.8 MiB.

The binary has 153 modules. DuckDB is 41% of it. `most` without DuckDB is
105.8 MiB.

| MiB saved | Driver left out | What it brings |
| ---: | --- | --- |
| 72.8 | duckdb | the C++ library of DuckDB v2.0.0 |
| 10.0 | chai | Pebble, the storage engine of CockroachDB |
| 7.4 | ydb | the YDB SDK and its gRPC protos |
| 6.9 | flightsql | Apache Arrow v18 |
| 3.8 | moderncsqlite | SQLite translated to Go |
| 3.5 | pgx | pgx v5. libpq takes its place for Redshift and the others |
| 3.4 | oracle | xo/oracle |
| 3.4 | sqlserver | go-mssqldb |
| 3.1 | csvq | the csvq engine |
| 1.7 | sqlite3 | the C library of SQLite |
| 1.4 | firebird | the Firebird driver |
| 1.4 | cassandra | gocql |
| 1.3 | hive | gohive and its Thrift code |
| 1.0 | impala and vertica | each |

The table has 56 drivers. The other 41 add 0.9 MiB or less, and 32 of them 0.2
MiB or less. The drivers of dbimp add 0.3 MiB or less each, and share the code
of dbimp (1.7 MiB in all). The aliases that import mysql, and the drivers that
use pgwire, show 0.0 or 0.1, because their driver stays for the others. The
grammar of a dialect stays when its driver is left out, so the table does not
show it.

The size by module, from the symbols of an unstripped build (115.7 MiB of
symbols that take room in the file): DuckDB's C++ code 51.0 MiB, the Go
standard library 6.9, DuckDB's data and other C code with no package name 5.2,
the Neo4j grammar 4.2, the table of functions of Go 3.9, dbmeta 3.6, xo/oracle
2.6, modernc's SQLite 2.1, the generic SQL grammar 2.0, the YDB SDK 2.0, Pebble
2.0, the Oracle grammar 1.9 and dbimp 1.7. The BSS holds 36.8 MiB, which takes
no room in the file. 32 MiB of it is the buffer of Go's FIPS random number
generator (`crypto/internal/fips140/drbg.memory`), which counts in the memory
of a running usql.

The grammars of transit, in MiB of symbols, on 2026-11-02. The gizmosql driver
went on 2026-11-05 (W27).

| MiB | Grammar | Dialects |
| ---: | --- | --- |
| 4.2 | neo4j | neo4j |
| 2.0 | sql | every dialect with no grammar of its own |
| 1.9 | oracle | oracle |
| 1.3 | postgres | postgres, cockroachdb, cratedb, redshift |
| 1.1 | sqlserver | sqlserver |
| 1.1 | ydb | ydb |
| 1.0 | clickhouse | clickhouse |
| 0.9 | duckdb | duckdb, gizmosql |
| 0.7 | trino | trino, presto, athena |
| 0.5 | mysql | mysql, tidb, memsql, vitess |
| 0.5 | surrealdb | surrealdb |
| 0.3 | sqlite3 | sqlite3, libsql, rqlite |
| 0.3 | transit | the runtime |
| 0.1 | cql | cassandra |
| 0.0 | usql | the input of usql |

Things to read the tables by:

- A number of the driver table is what leaving out that one driver saves. Two
  drivers that share a module each save only what the other does not use.
- `bad` drivers are not measured, because no release builds them.
- The largest savings are DuckDB (a decision for a maintainer: its own group),
  then Pebble for chai (10.0 MiB), then the YDB SDK (7.4 MiB) and Arrow (6.9
  MiB).
- The Neo4j grammar is the largest grammar, at 4.2 MiB, for a dialect that few
  use. A build tag for each grammar, or a grammar that follows the driver, is a
  question for a maintainer.

## W33. Make the README a landing page: Dropped

Dropped on 2026-11-29. The maintainer decided that the README stays full.
usql.app also documents usql (W9).

The text below is from before the item was dropped.

Source: requested on 2026-10-01, after a review with Gemini and DeepSeek.

README.md is 1662 lines. 714 of them are Features and Compatibility, and 184
are pasted output of `--help` and `\?`. Both reviewers proposed that the
README answers a visitor's first questions, and that docs/ holds the
reference. Their merged proposal is about 230 lines:

| Section | Lines |
| --- | ---: |
| Header, pitch and badges | 10 |
| Install commands | 25 |
| First five minutes: install, connect, query | 40 |
| Supported databases, a compact generated list | 25 |
| Common connection examples | 30 |
| Backslash commands, an overview | 25 |
| Features, each linked into docs/ | 50 |
| Documentation index | 15 |
| Contributing | 10 |

The reference moves under docs/, with the listings generated by gen.go: the
full driver table, the output of `--help`, the `\?` listing, and the
variables. The configuration, copying, terminal graphics, time formats and
troubleshooting become pages of their own. The two reviewers agreed that the
database names stay in the README, because a visitor and GitHub's search look
for them there.

Open for a maintainer: the names of the files under docs/, and whether one
generator writes the README sections, docs/ and the man pages of W34 from one
source.

## W34. Man pages for usql: Done

Status: done on 2026-11-30. usql writes its three pages, and each release
archive holds them. The Homebrew formula, the recipes of the AUR (W111)
and the packages for APT and RPM (W114) install the pages.

The maintainer decided on 2026-11-30 that usql-commands(1) and usqlrc(5) are
generated at release, as usql(1) is, and that nothing is committed under
`man/`. They are done:

- `usql __docs usql-commands` writes usql-commands(1). It lists the meta
  commands in the sections of `\?`, each alias too, from the table of
  `metacmd/help`, which gen.go writes from the same source as
  `metacmd/descs.go`. It lists the variables and the settings in the
  sections of `\? variables`, and the environment variables, from package
  env.
- `usql __docs usqlrc` writes usqlrc(5): the formats of `config.yaml` and of
  `init.sql`, and a note that usql no longer reads `.usqlpass`, with what
  replaces it. The prose of each section is in `manpage.go`. The names, the
  descriptions and the defaults of the settings come from package env.
  `env.DocDefaults` gives each default. A default that comes from the
  environment or from the terminal, such as the pager, says where it comes
  from, so the page is the same on each computer.
- ox's `metadoc` cannot add a page: its type `Format` has only unexported
  fields, and its man writer writes only the command tree. So usql adds the
  two pages as sub commands of the hidden command `__docs`, with
  `ox.Extend`. They take no bare word of the command line from a DSN, and
  `TestManPageKeepsTheDSN` checks `usqlrc` and `usql-commands` too. An option
  of metadoc that adds a page, and an exported roff escape, would remove the
  copy of the date and of the escape in `manpage.go`.
- Each backslash of the text is `\e` in the roff source, as metadoc writes it
  in usql(1). So `\dt` prints as `\dt`. `TestCommandsPage` and `TestRCPage`
  check the `.TH` lines, every meta command that is not an alias, every
  default, and that no backslash reaches roff unescaped.
- `build.sh` packs `usql-commands.1` and `usqlrc.5` beside `usql.1`, in the
  tar.bz2 and the zip, and on the macOS path that writes the pages with
  `go run -tags=no_drivers`. The macOS universal job of `release.yml` packs
  them again.
- The packages for APT and RPM hold the pages since W114.

Decided on 2026-11-29: W70 merges into this item. The release generates the
man page with the package `metadoc` of ox, and ships it in the archives.
Nothing is committed under `man/`. So the points below that commit the pages
under `man/`, test them against the generator, and set the date of a
committed page no longer apply.

Progress, 2026-11-29: usql(1) is done.

- `usql __docs man` writes it. `__docs` is the hidden metadoc command of ox,
  set in the options of `cmdline.go`.
- `build.sh` packs the page as `usql.1` in each release archive, the static
  ones too. The macOS universal job of `release.yml` packs it again.
- The date of the page is `SOURCE_DATE_EPOCH`, or else the time of the
  commit of the version tag. So each build of a version writes the same page.
- ox keeps `__docs` out of its suggestions, so usql reads a DSN on the
  command line as before. `TestManPageKeepsTheDSN` checks it.
- `TestManPage` checks the `.TH` line and every option that the help shows.

Open on 2026-11-29, before the status above: usql-commands(1) and usqlrc(5),
and the page in the Homebrew formula, the AUR packages and the apt package. `usql-bin` can install
`usql.1` from the tarball. A package that builds from source can run
`usql __docs man`.

Source: requested on 2026-10-01, after a review with Gemini and DeepSeek. The
man pages are generated from code, a person can edit their prose, and every
release package installs them.

The pages:

- usql(1): the command line, the environment and the files.
- usql-commands(1): the backslash commands and the variables. Both reviewers
  first said section 7, and then agreed that section 7 is for conventions,
  not for the use of a program.
- usqlrc(5): the formats of config.yaml, .usqlpass and the RC file.

How they are made:

- gen.go fills templates from the data that the code already holds: the ox
  definitions of the flags in cmdline/cmdline.go (W83), the descriptions in
  metacmd/descs.go, and env's variables. A person writes the prose of each page in the template.
- Both reviewers said that go-md2man cannot write the definition lists that
  120 commands need. That is wrong. go-md2man v2 turns a Markdown definition
  list into roff `.TP`, which is the list a man page uses. So the prose can be
  Markdown. Writing man(7) directly is the other choice, and it is harder for
  a contributor to edit.
- A backslash in the text is escaped for roff. Unescaped, `\d` is a roff
  command that moves the text down.
- The generated pages are committed under man/, and a test fails when they
  differ from what the generator writes.
- The date in `.TH` is set when a release is tagged, with SOURCE_DATE_EPOCH
  as an override for packagers. A date from the last commit would change the
  pages, and fail the test, on every commit.

How they are installed:

- The tarball and the zip of build.sh hold man/ next to the binary.
- The Homebrew formula in xo/homebrew-xo calls man1.install and man5.install.
- The AUR packages install them with `install -Dm644` under
  /usr/share/man.
- A hidden flag prints a page, for Docker and Windows, which have no man(1).
  It is a flag and not a subcommand, because a bare word on the command line
  is a DSN, such as a named connection. usql prints its completion scripts
  through flags too, such as `--completion-script-bash`.

Open for a maintainer: Markdown or man(7) for the prose, the name of the flag,
and how the version in `.TH` gets into a committed page.

## W35. Match usql to transit's usql grammar: Done

Status: done, closed on 2026-12-16. Both points below are done. `\\`
separates commands as in psql since 2026-11-29. transit v0.7.10 added the 16
meta commands that its grammar lacked on 2026-11-30, and
`TestGrammarCommands` checks every name.

Source: the maintainer decided the design of transit's usql grammar on
2026-10-01, as transit's D101 and D102. The grammar parses usql's input: the
meta commands, the variables, and the SQL that it hands to a SQL grammar for the
dialect. Nothing is due until usql uses the grammar. Two points touch usql:

- Outside a string, `\\` is psql's separator meta command. It ends the
  arguments of the meta command before it, and the rest of the line is SQL.
  usql's splitter reads `\\` as an escaped backslash today (stmt/stmt.go), so
  the two differ there until usql follows psql.
- The grammar splits a meta command's name into its base and its modifiers,
  such as `dtS+`, from usql's command list in metacmd/descs.go. So a new or
  renamed meta command in usql needs a change to the grammar too. Done on
  2026-11-30 with transit v0.7.10, which added the 16 commands that its table
  lacked and the modifiers that had drifted, such as the `x` of `\dtx+`.
  `TestGrammarCommands` in metacmd parses every name of every command, with
  each combination of its modifiers, and fails for a command that the
  grammar does not know. On v0.7.9 it reported 628 names. The grammar gives
  the letters of a kind of object, such as the `a` of `\dfa`, as modifier
  nodes, and usql's name keeps them, so the test checks only that the
  modifiers of usql end the modifier nodes.

The rest of the design is transit's. The grammar has one variant for each
family of dialects that usql's lexer options make: postgres, mysql, sqlite,
block comments only, cql, and no options. Variables reach the SQL grammar as
placeholders of the same length. Each meta command is one node, with a name
and typed arguments that usql maps to the kinds it completes. `\if` and its
branches are flat commands, as in psql.

Progress, 2026-11-29. The first point is done. `\\` separates a meta command
from a meta command or a statement after it on the same line, as in psql. So
`\echo a \\ \echo b` prints two lines. Before, usql printed `Invalid command
\`.

The second point was open until transit v0.7.10, on 2026-11-30. On
2026-11-29, transit's grammar lacked 16 of usql's meta commands: `\errverbose`, `\gdesc`, `\ef`, `\ev`, `\s`, `\hist`, `\history`,
`\list`, `\k`, `\kube`, `\config`, `\html`, `\uset`, `\dump`, `\restrict` and
`\unrestrict`. usql asked transit to add them.

## W36. Read input through rline and the usql grammar: Done

Status: done, closed on 2026-11-29. Items 1 to 5 of "What is left" in
[PROGRESS.md](PROGRESS.md) are done. PROGRESS.md no longer holds that list,
because W36 was the work that it followed. The `stmt` package and usql's own
`rline` package are deleted, and `gohxs/readline` and chroma are out of
`go.mod`. Of the three points that waited for rline:

- A prompt for each row, for `%R`, still waits on rline's backlog item 33.
  It moved to W26.
- Items 34 and 35 are no longer in rline's backlog at v0.14.0, and rline has
  `Session.ReadLineWith`. usql does not use it. `\e` puts the edited text in
  front of the input, so that it runs, and `Handler.Continue` knows when usql
  reads for `\prompt`. W85 holds a fault of how `\prompt` keeps its answer out
  of the history.

The text below is from before the item closed.

Source: requested on 2026-10-01. The usql grammar of transit replaces the stmt
package, and rline replaces gohxs/readline and usql's rline package. usql has
no API to keep, and it takes the API of rline and transit as they are. This
design came from transit, rline, Gemini and DeepSeek. Where they disagreed,
psql decides.

### What the grammar gives

The root of the tree is a list of statements and meta commands. A statement
ends at a `;` outside parentheses, at a meta command, or at the end of the
input. An open string, quoted identifier, dollar quote or block comment is one
token to the end of the input, never an ERROR node. A variable is a node with
a byte range. Each family of dialects is its own language, so a change of
family on `\c` parses the unfinished text again, with no old tree. The
grammar joins nothing across a `;`, so a PL/SQL or T-SQL block, a CQL batch,
Oracle's `/` and T-SQL's GO are usql's to handle, as today.

### The design

- The query buffer stays, with psql's meaning. It is the raw text of the
  statements that are not sent yet.
  - A statement that ends in `;` joins the buffer, the buffer runs, and it
    becomes the last query.
  - A statement with no `;` stays in the buffer.
  - `\g` sends the buffer once, or the last query when the buffer is
    empty. `\p`, `\r`, `\e` and `\w` act on the buffer, as in psql.
  - A first reviewer proposed to replace the buffer with the last statement.
    That runs `select 1 \g` twice, so it is not taken.
- An entry is finished when its last top-level node is a statement that ends
  in `;`, or a meta command. An open string, comment or parenthesis keeps it
  open. An entry of only white space or a comment is finished when the
  buffer is empty. rline's WithContinue asks this.
- The parse is kept with the text it came from, and is shared by
  WithContinue, the highlighter and the completer. A parse runs only when the
  text differs, after an edit of the old tree. rline calls the three in no
  promised order, and does not always give them the same text.
- With no terminal, rline reads plain lines and calls none of the three.
  usql collects the lines itself. It parses from the first byte that has not
  run, runs every complete node except the last, and counts the lines that
  ran, for the line numbers of errors. This covers pipes, `-f` files, `\i`
  and the RC file. A `-c` string is parsed whole.
- A variable is replaced when its node runs, by its byte range, so the value
  is never scanned again. That fixes the splicing of `:'x'` and the colon of
  `::`. `:'x'` and `:"x"` double the quote in the value, as psql does.
- `\if`, `\elif`, `\else` and `\endif` get psql's meaning: a stack, and
  an inactive branch runs nothing and expands nothing. Done on 2026-11-05.
  `handler/cond.go` holds the stack. The terminal, the text of `-c`, and each
  file of `-f` and `\i` have a stack of their own, and `%R` shows `@` in a
  branch that does not run.
- help, quit and exit are recognized when an entry is only that word.
- CQL batches keep the joining that usql does today, from dbmeta's Batches.
- The stmt package goes after a differential test passes. The test runs the
  old splitter and the new one over a corpus: the stmt tests, testdata and
  the grammar's corpus. The two known bugs of stmt are listed as expected
  differences.

### What waits for rline

These are rline's backlog items 33, 34 and 35, which wait for a maintainer:

- A prompt for each row of an entry, for `%R`. Until then, a fixed
  continuation marker.
- Text to start ReadLine with, for `\e`. Until then, the edited text goes
  into the query buffer and is printed.
- A way to change WithContinue for `\prompt`. Until then, the function
  knows when usql reads for `\prompt`. The answer is also taken out of the
  history.

### Decided

The maintainer decided on 2026-10-01 that the chroma lexer goes, with no
temporary highlighter in its place. Highlighting comes back from transit's
grammars, whose tag is due soon. Until then, input has no color.

The maintainer also decided that usql does not add T-SQL's GO. Taken as
defaults, which a maintainer can change: Oracle's `/` stays out too, as in psql,
and the package that replaces stmt is named `input`.

## W37. Bring back the tests against databases, and their recordings: Done

Source: requested on 2026-10-02. Due before the next release.

The tests of `drivers` and `drivers/clickhouse` started their own containers
through `ory/dockertest`, and loaded jOOQ's Sakila schema into PostgreSQL,
MySQL, SQL Server, Trino and ClickHouse. The maintainer had them removed on
2026-10-02,
with their recordings, because dbmeta owns every container setup. These went:

- TestWriter, which compared the output of the describe commands with the
  recordings in `drivers/testdata`
- the TestCopy of `drivers` and of `drivers/clickhouse`, which copied rows
  between databases with `\copy`
- the image definition, `gen-golden.sh`, and the fixtures in
  `drivers/testdata` and `drivers/clickhouse/testdata`
- `github.com/ory/dockertest/v4`, and the job of CI that ran them

Much of the output of the describe commands still needs fixing, and the rest
of usql's plumbing is updated first. Then:

- Write the tests again against servers that dbmeta's `dbrun` starts. A test
  takes the URL of its server from the environment, and skips when it is not
  set.
- Load a fixture of the test's own over the connection, rather than build an
  image.
- Record the output of the describe commands again, and the sessions of
  TestCLI in `testdata/cli`.
- Cover `\copy` between two databases again.

Done on 2026-11-05, on dbmeta v0.32.0. `drivers/dbrun_test.go` holds three
tests. Each reads the URL of the database from `USQL_TEST_URL`, which is the
field `url` of `dbrun dsn --json`, and skips when it is not set. dbrun's
variables such as `DBMETA_MYSQL` hold the connection string of the Go driver,
which is not a URL for MySQL or for an embedded database, and hard rule 2
keeps the parsing of one out of usql. `USQL_TEST_NAME` holds the dbrun name,
such as `postgres-18`, which names the recording.

- `TestConnect` connects and reads the version, on any database.
- `TestDescribe` runs `\dt`, `\d` and `\di` on the tables `authors` and
  `books`, and one query, and compares the output with
  `drivers/testdata/dbrun/NAME.txt`. A recording is per release, because the
  output differs between releases. A database with no recording runs the
  commands and compares nothing.
- `TestCopy` copies `books` with `\copy` into a new SQLite database, and back
  into a new table of the database.

The fixture is dbrun's `examples`, which `dbrun fixture examples` loads over
the connection. It is the fixture of the README examples, and dbrun has it for
PostgreSQL, MySQL, MariaDB, SQL Server, Oracle, SQLite and DuckDB. On another
database the two tests that need it skip. On a database that has a recording
they fail without it. The commands name the two tables, because a server or an
embedded file of dbrun can hold the objects of other tests.

Recorded on postgres-18, sqlserver-2025, mysql-26.7, sqlite3, moderncsqlite
and duckdb. The test replaces the password, and the hexadecimal end of the
names that SQL Server makes up for a constraint, with the same number of `X`,
so that the columns stay aligned. The sessions of TestCLI in `testdata/cli`
use SQLite in memory, need no server, and pass as they are recorded.

## W38. Run CI on every database, through dbmeta and dbrun: Done

Source: requested on 2026-10-02. Due before the next release.

Overhaul usql's workflows, so that they test usql against every database
that can run on GitHub's runners, through dbmeta's `dbrun`. usql writes no
container setup of its own.

dbmeta's `test.yml` shows the shape. One job builds `dbrun` and prints the
list of releases with `dbrun list --json --names tested`, and `nightly` for
the full list. A matrix runs one job for each release. Each job starts its
server with `dbrun`, takes the URL from `dbrun dsn`, and runs the tests. The
workflow names no database, so the list lives only in dbmeta.

- Choose which of dbmeta's selectors usql runs on each push, and which every
  night.
- Run W37's tests, TestCLI and the manual checks of `docs/RELEASE.md` that can
  be automated, such as changing passwords and the describe commands.
- Keep the jobs that build every driver, the static builds and the release
  archives.

Note from dburl, 2026-10-11, for the overhaul: a lint job that floats the Go
version and pins the linter, or the reverse, fails whenever one side releases
before the other. dburl suggests pinning both in the lint job, such as Go 1.27.1
and golangci-lint v2.14.0, bumping them together on purpose, and keeping the
test job on `stable` so that a new Go release still shows test breakage. usql
runs no linter today. The question waits for a maintainer.

Done on 2026-11-05, in `.github/workflows/test.yml`. It has not run on GitHub
yet, so its first run is the check. The jobs `test` and `terminal` stay as
they were, and `terminal` runs TestCLI. `release.yml` keeps the static builds
and the release archives. Two jobs are new:

- `databases` checks out dbmeta at the release that `go.mod` pins, and builds
  `dbrun`, `usql` and the test binary of `drivers` once. It chooses the
  databases. On a push, they are the names of the recordings in
  `drivers/testdata/dbrun`. At night and when run by hand, they are dbrun's
  tiers `tested` and `nightly`, 115 releases on dbmeta v0.32.0. The workflow
  names no database. dbrun fails on a name it does not know, so a recording of
  a release that dbmeta drops stops the job.
- `database` runs one job for each. dbrun starts the database and loads the
  fixture `examples`, and the job runs W37's tests. The password is masked in
  the log, and reaches the tests through `GITHUB_ENV`.

The push set is small on purpose: the newest PostgreSQL, SQL Server and MySQL,
and the three embedded databases, which start nothing. A database that has no
recording is still tested every night by `TestConnect`, and a fault there
shows in the nightly run.

Update, 2026-11-05, at the maintainer's request: the first nightly run passed on
116 of 120 releases and failed on Spanner, Presto and two of Vitess. CI does not
need to test every database. The workflow has no nightly run now, and its matrix
names the main databases: `postgres-18`, `sqlserver-2025`, `mysql-26.7`,
`sqlite3` and `duckdb`. Every other database is tested locally with dbrun.
On 2026-11-29 `oracle-26ai` joined the matrix (W2).

Not done: the manual checks of `docs/RELEASE.md` for changing passwords are
still manual, and the describe commands are automated only on the two tables
of the fixture. No lint job was added, because the note above waits for a
maintainer.

## W39. Move Avatica to dbimp's driver: Done

Source: dbimp, on 2026-10-07. dbimp released an Avatica driver in v0.10.0
(its W24), and asks usql to use it in place of
`github.com/apache/calcite-avatica-go/v5`. That drops protobuf, the Kerberos
library and the digest library from `go.mod`.

Done on 2026-10-07, on dburl v0.41.0 and dbimp v0.10.1. dburl's D47 made the
`avatica` scheme name `github.com/xo/dbimp/avatica`, with the DSN
`avatica://user:password@host:port`, no port added and no path, and the keys
`tls` and `auth`. phoenix stays an alias. The old DSN was `http://`, which
the new driver refuses. A driver registered under a scheme that dburl does
not know fails `TestRegistryIsKeyedByScheme`.

In `drivers/avatica/avatica.go`:

- It imports `github.com/xo/dbimp/avatica`. The Apache driver and the modules
  that only it needed, and some left over from earlier removals, are out of
  `go.mod`.
- `Err` reads `Code` and `Message` of `*avatica.Error`.
- `IsPasswordErr` takes HTTP 401, and also the error that the server gives a
  wrong password: HTTP 500 with the exception `SQLInvalidAuthorizationSpec`.
- `Version` runs `VALUES (DATABASE_VERSION())`, which works on the standalone
  server and returns the release of HSQLDB, not of Avatica. The Phoenix Query
  Server has no such statement, and the driver does not send
  `databaseProperties`, so there the banner says the release is unknown. A
  dbmeta model for Avatica would be the place for it.

Checked on 2026-10-07 with `dbrun`, on avatica-1.29.0 and phoenix-2.0-5.0:
the banner, a table of several types with NULLs, a syntax error, a missing
table, a duplicate key, a rollback and a commit, and a wrong password.
avatica-1.28.0 was not run.

## W40. Move ODBC, Trino and Presto to the drivers that dburl now names

Update, 2026-12-26: the formula of v0.22.1 is ready. The text below says that a
formula waits in `xo/homebrew-xo`, but it was in no branch, so it was written
again. `brew install --build-from-source` and `brew test` pass on it in
Homebrew's Linux container.

Update, 2026-11-05: the maintainer decided that the build is not changed for the
crash at the end of this item. The release keeps go-sqlite3 with its own SQLite,
and DuckDB, in its one build. The README has an ODBC FAQ that explains the
crash, links the explanation of the odbc project, and says to build with the tag
`libsqlite3`, or with `-tags 'no_drivers odbc libsqlite3'`. ODBC with the other
ODBC drivers works without the tag: the maintainer checked the PostgreSQL
Unicode driver against PostgreSQL 18. The crash no longer stops the release.
What is left of this item is the Homebrew formula in `xo/homebrew-xo` and the
README paragraph about `--with-odbc`, because ODBC is no longer an extra.

Status on 2026-12-18: the new formula waits in `xo/homebrew-xo` for review.
It builds with the tags that `build.sh -T` prints, and has no `with-odbc`
option and no dependency on `icu4c` or `unixodbc`. A caveat says that ODBC
needs a driver manager. It installs the three man pages, which the binary
writes with `__docs`. The README of the tap drops the options. The formula
cannot build v0.21.6, which has no `__docs`, so it goes in with v0.22.1.
W40 is done when it is in.

Progress on 2026-10-07, on dburl v0.44.0, dbimp v0.13.0 and xo/odbc v0.1.0.
Trino and Presto are moved and checked. ODBC is moved, and it crashes in the
default build. See the end of this item.

- Trino and Presto: both import `github.com/xo/dbimp/trino`, and each has its
  own hooks, so that `no_trino` leaves Presto alone. dburl writes the user
  `user` and `flavor=presto`, so `trino://host` and `presto://host` connect.
  `RowsAffected` is `drivers.RowsAffectedOrZero`, and `\copy` inserts without
  a transaction, because Trino's connectors take a write only with
  autocommit. Presto had no `\copy` before, and has one now. Checked on
  trino-483 and presto-0.299 with dbrun: the banners name the product and
  its release, types with NULLs, row counts, errors, `\copy` of three rows,
  and `\dt` and `\d`. The wrong password was not checked, because those
  servers take any user.
- `drivers.RowsAffectedOrZero` is new, for a server that gives no count. It
  replaces the copies in Databend and ClickHouse. The shared `\copy` code
  counts one row for an insert that gives no count, and still stops on any
  other error.

Source: dburl, on 2026-10-07. The maintainer decided three scheme moves in dburl
that day (its D49 and D50). They are staged there and not released. Do nothing
in usql until dburl sends the tag.

- ODBC moves to `github.com/xo/odbc`, which needs no cgo. The registered name
  stays `odbc`, and the connection string is passed on as it is. This bears
  on W30, which researched an ODBC driver on purego, and on W28, which asked
  whether to keep ODBC at all. Take both to a maintainer.

  xo/odbc v0.1.0 was released on 2026-10-07, so dburl's release no longer
  waits for it. It is a purego driver for Linux, macOS and Windows, with no
  cgo. Its data source name is a URL, `odbc+<driver>://user:pass@host:port/db`,
  or an ODBC connection string. A setting of the ODBC driver goes in the
  query, such as `INITSTMT` for ANSI SQL mode on MariaDB and MySQL. Its
  README has an FAQ for that. usql's old driver read the key `usql_trim`,
  which W28 removed.

  Its `sql.Conn.Raw` gives a connection with `GetInfoString`,
  `GetInfoUint16`, `GetInfoUint32`, `Tables`, `Columns` and `PrimaryKeys`,
  which read the metadata of any database that has an ODBC driver.
  `odbc.Drivers` and `odbc.DataSources` list what the driver manager knows.
  dbmeta decided on 2026-10-07 to build no model on them, and the sender says
  that the fallback for a database that dbmeta does not know belongs to the
  client. That would be a metadata reader in usql, which D3 forbids. It is
  a maintainer's decision whether ODBC is the exception, or whether its describe
  commands stay unsupported.
- Trino and Presto both move to `github.com/xo/dbimp/trino`, which registers
  `trino`. For `presto`, `URL.SchemeName` is `presto` and `URL.Driver` is
  `trino`, with the dialect `presto`. usql needs a registry entry keyed
  `presto` that opens the `trino` driver. It replaces `trino-go-client` and
  `presto-go-client`. The DSN
  `trino://user:password@host:port/catalog/schema` is a guess until dbimp
  tags the driver.
- The old ports 8080 and 8443, the forced user `user` and the default catalog
  are gone from both generators. Check what usql's Trino and Presto drivers
  assumed from them.

Checked on 2026-10-07: dbimp v0.12.0 has `github.com/xo/dbimp/trino`, for
Trino and Presto, with the key `flavor` (empty asks the server through
GET /v1/info). With dburl v0.43.0, a DSN with a user parses: `trino://u@host`,
`trino://u:p@host:8443/cat/sch` and `presto://u@host/cat`. A URL with no
user does not: `trino://host` and `presto://host` give `trino://host`, and
the driver refuses it with "no user, and both servers need one". dburl
v0.42.0 forced the user `user`.

The maintainer decided on 2026-10-07 that dburl writes the default user `user`
for a trino or presto URL that has none, and that the driver keeps its error.
dburl staged it in its D50, and also made the scheme set `flavor=trino` or
`flavor=presto` unless the URL names it, so `presto://u@host/cat` becomes
`trino://u@host/cat?flavor=presto` and the driver does not ask the server. It is
not released, because `xo/odbc` has no tag and D49 is in the same release. So
usql waits for that release, which comes after v0.43.0. Then it takes that
release, moves the drivers, and tests, in one commit. `Version` reads `SELECT
version()` on Trino, and /v1/info or nothing on Presto, which has no
`version()`.

ODBC, on 2026-10-07: `drivers/odbc` imports `github.com/xo/odbc` v0.1.0,
and `alexbrainman/odbc` is out of `go.mod`. It needs no cgo, so by the rule
for groups it moved from `all` to `most`. `IsPasswordErr` reads class 28 of
SQLSTATE, the failed authorization of every database. The metadata question
above is still open.

**Blocker, with its cause.** In a build that links both go-sqlite3 and DuckDB,
which is the default build and every `most` build, the first ODBC query
crashes the process with a SIGSEGV. The odbc project found the cause on
2026-10-07, and it is in how usql links, not in `xo/odbc`:

- DuckDB's bindings link with `-rdynamic`, which exports every global symbol of
  the usql executable. That includes the 268 `sqlite3_*` functions of the
  SQLite that go-sqlite3 carries. The SQLite ODBC driver is a shared library
  that needs `sqlite3_*` functions too, and the dynamic linker gives it the
  copies in the usql executable for most of them, and the system's
  `libsqlite3` for the few that go-sqlite3 leaves out. Two builds of SQLite
  then answer one connection. This holds for any ODBC driver that carries or
  loads SQLite, and only when both go-sqlite3 and DuckDB are linked.
- Checked on 2026-10-07: the default build exports 268 `sqlite3_*` symbols and
  crashes 6 of 6 times. The tag `libsqlite3`, which builds go-sqlite3 against
  the system SQLite, exports 0 and worked 6 of 6 times with DuckDB still
  linked. On that build ODBC gave data with NULLs, errors with their SQLSTATE,
  and a rollback that undid its insert.

The ways out were the maintainer's decision, because each changes a release:

1. Build with `-tags libsqlite3`. go-sqlite3 then uses the SQLite of the
   system, so the tags of `build.sh` (`sqlite_fts5`, `sqlite_json1` and the
   others) stop applying, the features of SQLite depend on the distribution,
   and the static builds need `libsqlite3.a`. Every installer who builds with
   `go install` needs the tag as well.
2. Leave ODBC out of the builds that link both, which makes it an extra
   again, with a README note.
3. Make `moderncsqlite`, which needs no cgo, the `sqlite3` driver of the
   release builds, and keep go-sqlite3 behind a tag.
4. Ask the DuckDB bindings to stop exporting symbols.

Decided on 2026-11-05: the release build does not change, and the README tells
a user of ODBC to build with the tag `libsqlite3`. See the update at the start
of this item.

Two limits of the drivers, not usql's: the SQLite ODBC driver fails on
`values (1)` with HY010, because it returns no data from the execute, and
`select * from (values (1))` works. And `xo/odbc` v0.1.0 fails on a statement
that returns no result set when it goes through `QueryContext`, such as
`create table`, with "fetching: return code -1". usql runs `create table`
through `ExecContext`, so it does not meet that today. The odbc project has the
fix in its working tree, and the maintainer was to decide about a v0.1.1.
usql is on xo/odbc v0.4.1 now.

The Homebrew formula in `xo/homebrew-xo` and the README paragraph about
`--with-odbc` need a look at the same time, because ODBC is no longer an extra.

Update, 2026-11-29: the README no longer names `--with-odbc`. It says that
usql includes the ODBC driver, and that the driver needs the ODBC driver
manager of the system. The formula `Formula/usql.rb` in `xo/homebrew-xo`
still declares `option "with-odbc"`, and with it adds the tag `odbc` and
depends on `unixodbc`. It also builds with the tags `most` and `no_adodb`,
which name a build group and a driver that are gone. `homebrew.yml` changes
only the URL and the checksum of the formula. So the formula must be fixed in
`xo/homebrew-xo` before the next release, not here.

## W41. Follow dburl's removal of TLS by scheme: Done

Done on 2026-10-07 on dburl v0.44.0. The MaxCompute example of the README now
uses `tls=false`, and the generated table lost `yds`, `ydbs`, `trs` and
`trinos`.

Source: dburl, on 2026-10-07. The maintainer decided that no scheme chooses TLS
by its scheme or transport any more, because the dbimp drivers read `tls=true`
(dburl's D51). dburl released it in v0.43.0, together with D49 and D50 of W40.

usql cannot take v0.43.0 yet. Checked on 2026-10-07, with usql's own drivers:
`trino://u:p@host:8443/cat/sch` generated the DSN
`http://u:p@host:8443?catalog=cat&schema=sch` in v0.42.0, which
`trino-go-client` reads, and generates `trino://u:p@host:8443/cat/sch` in
v0.43.0, which it does not. `presto://` changes its driver from `presto` to
`trino` the same way. So a bump breaks both drivers until dbimp's Trino driver
exists, and usql moves them in the same change (W40). usql stays on dburl
v0.42.0 until then, unless a maintainer asks dburl for a release that holds D51
alone.

- ydb: the aliases `yds` and `ydbs` go, and return an unknown scheme error.
  `ydb://host?tls=true` writes grpcs on port 2135, and `ydb://` stays grpc on
  port 2136. `yd` stays.
- maxcompute and ots (alias `tablestore`): the `+http` and `+https`
  transports go, so `mc+https://` is an invalid transport. TLS is on by
  default, because they are hosted services, and `tls=false` writes http.
- dburl removes the `tls` key from the query, because the drivers do not
  know it.
- clickhouse keeps `+http` and `+https` until dbimp writes its driver.

What usql has to change when it bumps:

- README.md: the MaxCompute example `mc+http://accessid:accesskey@host/api`.
  Write it with `?tls=false` in its place. Check the line above it and the
  note below it.
- The row of YDB in the generated table loses `yds` and `ydbs` when
  `gen.go` runs again. Do not edit it by hand.
- No test, sample or other document of usql uses a scheme that goes. A
  search on 2026-10-07 found only the two places above.

## W42. Decide whether ClickHouse moves to dbimp's driver: Done

Done on 2026-10-07. The maintainer decided to move (dburl's D53), and usql took
it on dburl v0.44.0 and dbimp v0.13.0. The ClickHouse driver is dbimp's, over
HTTP only, and `clickhouse-go` is out of `go.mod`. Its `RowsAffected` is the
shared `drivers.RowsAffectedOrZero`, its `Err` and `IsPasswordErr` read the
codes 194 and 516 of `*clickhouse.Error`, and `\copy` inserts without a
transaction, because the server has none. Checked on clickhouse-26.9 with dbrun:
the banner, types with NULLs, a count, errors, a wrong password, `\copy` of
three rows, and `\dt` and `\d`.

Source: dbimp, on 2026-10-07. dbimp v0.13.0 has `github.com/xo/dbimp/clickhouse`,
for ClickHouse over HTTP. It could replace `ClickHouse/clickhouse-go/v2` in
`drivers/clickhouse`. dbimp asks usql to wait for dburl and for the maintainer,
because the choice is the maintainer's. Nothing is done.

What the move changes:

- The driver speaks HTTP only, on port 8123. `clickhouse-go` also speaks the
  native protocol. A user who connects to the native port loses that.
  dburl's `clickhouse` scheme still names `clickhouse-go`, and still has the
  transports `+http` and `+https`, which dburl keeps until dbimp's driver is
  in (its D51).
- Both register the name `clickhouse`, so a program can link one of the two.
  The driver is in the `base` group, so it is in the default build.
- `RowsAffected` goes. usql's hook returns 0 because `clickhouse-go` has no
  count. dbimp's driver returns `dbimp.ErrNotSupported`, and usql would keep
  the hook that turns that into 0, as it does for Databend.
- `Err` reads the `Exception` of `clickhouse-go`. dbimp's driver gives a
  `clickhouse.Error`, and a wrong password has the code 194 or 516. usql's
  `IsPasswordErr` takes only 516 today.
- `SELECT version()` gives the version, which dbmeta already reads.
- The tests that started ClickHouse in a container are gone. W37's
  `TestConnect` runs on ClickHouse locally on `dbrun`. dbrun has no
  fixture `examples` for it, so `TestDescribe` and `TestCopy` skip.

Size, from W32: `clickhouse-go` adds 4.8 MB to a release build, with ch-go.
dbimp's driver would drop most of that, and the answer depends on what it
imports.

Open for the maintainer until the decision above: whether to move at all, and
whether to keep the native protocol. If it moves, dburl moves its scheme first,
and usql follows in one commit, as with Avatica (W39).

## Tier 2: GitHub issues and pull requests

W2 to W15 are the programme, and W4 holds the issue triage. This section
is the remaining working list, reviewed on 2026-09-21 and updated on
2026-09-23, when 93 issues and 24 pull requests were open.

### Add the official Oracle driver

Add `github.com/oracle/go-oracledb`, Oracle's own driver for Go, as an
additional Oracle driver. This does not replace `github.com/xo/oracle`, which
replaced `github.com/sijms/go-ora/v3` on 2026-11-02 (W66).

### Released defects

Both are resolved and both issues are closed. 590 broke `go install` on 0.21.5
and was fixed by replacing the `exclude` directive with an ordinary pin of
`github.com/uber-go/tally v3.5.10+incompatible`, since `go install
module@version` refuses any `exclude` or `replace`. 589 reported the Dameng
driver failing. The driver was removed later, so it was closed as not
planned.

### Make the completion test comprehensive

`completion_test.go` drives a real tab keypress through a pseudo-terminal and
asserts the table name is offered. It covers duckdb alone. Widen it.

Completion is per database. It reads names from dbmeta's model of each one,
so a pass for one says nothing about the others.
The duckdb bug this test was written for proves the point: the driver was
registered with MySQL's completer, so every completion ran a MySQL function
against duckdb, and it reached a release because nothing tested completion for
any driver at all.

What a comprehensive version needs. One case per driver that has a metadata
reader, sharing a single recorded session shape rather than one test each. The
containerised drivers need the same fixtures `drivers_test.go` already starts,
so it probably belongs beside that rather than in the root package, and it must
not start a second set of containers. The file-backed drivers, sqlite3,
moderncsqlite, duckdb and csvq, need no container and are the cheap half.

Two things to assert, because they fail differently. That the expected name is
offered, and that the completer logged no metadata error: it swallows a failed
query and carries on with no candidates, so a broken completer and a database
with nothing to complete look identical on screen.

It is slow. Recording a session takes seconds and the duckdb build needs cgo,
so this wants its own CI job rather than a place in the matrix.


### Pull requests to merge

These are one-file fixes from repeat contributors, most of them for NULL scan
errors in driver metadata: 524 and 570 for Oracle, 526 and 583 for catalog and
function metadata, 572 for Snowflake `$$` strings, 573 for Impala `SET`, 577
for PROMPT2, 578 for prompt documentation, which closes issue 374, 521 for a
manual page, 538 for config file locations, and 479 for stdin support.

### Pull requests to review carefully

591 fixes the backtick lexer bug in issue 587, but only one of the three
failures that issue reports, and the branch is rebased onto main locally as
`pr-591`. 565 rewrites metacmd tokenization for psql compatibility in 431 lines
of one file, and its description reads as a specification handed to a model
rather than a report of work done, so read the diff before trusting it. 501
adds bulk load for MySQL and 542 adds connection variables to `\copy`.

### Pull requests to close

418 and 535 both replace the readline layer and conflict with W8. 571, 582
and 584 duplicate dependency and action work that is already done. 585 adds a
Dameng driver, which usql removed on 2026-09-23. 360 belongs in Discussions.

### Issues to close rather than fix

Done on 2026-09-23. The nine scanner reports 543, 556, 567, 568, 574, 575, 579,
580 and 581 are closed as not planned, on the govulncheck evidence in item 4a.
470 and 475 are closed as fixed, each reproduced against main first. 589 and
590 were closed earlier, and 476 and 539 with the NULL fix.

Still open and waiting on something. W8 subsumes the terminal cluster, so
122, 137, 236, 483, 490, 528 and 552 close when the rline switch lands, not
before. 263, 469 and 485 needed Discussions enabled. See W4i.

### The theme being underweighted

NULL scan failures in driver metadata. Issues 476 and 539, and pull requests
524, 526, 570 and 583, are all the same shape: a `\d` or catalog query panics
or errors on a NULL column, across Oracle, SQL Server and MySQL. Four of the
open pull requests already fix parts of it.

## Tier 3: drivers that could be added

Verified on 2026-09-21. Every module below resolves on the proxy and calls
`sql.Register` in non-test code. Gemini and DeepSeek proposed others that do
not, and those were discarded.

| Database            | Module                                             | Latest                | Released   |
| ------------------- | -------------------------------------------------- | --------------------- | ---------- |
| libSQL and Turso    | `github.com/tursodatabase/libsql-client-go/libsql` | v0.0.0-20260528064733 | 2026-05-28 |
| Dolt                | `github.com/dolthub/driver`                        | v1.88.1               | 2026-05-07 |
| MonetDB             | `github.com/MonetDB/MonetDB-Go/v2`                 | v2.0.3                | 2025-08-24 |
| rqlite              | `github.com/rqlite/gorqlite/stdlib`                | v0.0.0-20260504155303 | 2026-05-04 |
| openGauss and MogDB | `gitee.com/opengauss/openGauss-connector-go-pq`    | v1.0.8                | 2025-08-20 |

IBM Db2 is out of scope. The maintainer decided on 2026-09-29 that it cannot be
tested here, so usql removed its Db2 client setup from `contrib/` and does not
add a Db2 driver. dbmeta records the decision as its D130.

TDengine is dropped as well. dbimp writes no TDengine driver (its D127), and
dburl v0.38.0 removed the provisional scheme (its D41).

`github.com/ncruces/go-sqlite3/driver` v0.35.5 also qualifies, but usql already
links two SQLite drivers, so it is the weakest of these.

### Replace the retired Arrow module

`github.com/apache/arrow/go/v17` is frozen at v17.0.0 from 2024-07-11 and is
the only version that line ever published. The flightsql driver moved to
`github.com/apache/arrow-go/v18`, now v18.8.0 from 2026-09-04, which is already
an indirect dependency, so usql carries two Arrow trees today.

### Drivers whose upstream is dead

None of these has a maintained replacement that implements `database/sql`, so
removing one means dropping that database.

| Driver     | Module                                              | Latest          | Released   |
| ---------- | --------------------------------------------------- | --------------- | ---------- |
| mymysql    | `github.com/ziutek/mymysql`                         | v1.5.4          | 2015-01-09 |
| adodb      | `github.com/mattn/go-adodb`                         | v0.0.1          | 2018-05-15 |
| sapase     | `github.com/thda/tds`                               | v0.1.7          | 2019-09-27 |
| ignite     | `github.com/amsokol/ignite-go-client`               | v0.12.2         | 2019-01-04 |
| h2         | `github.com/jmrobles/h2go`                          | v0.5.0          | 2020-11-14 |
| cassandra  | `github.com/MichaelS11/go-cql-driver`               | v0.1.1          | 2020-09-20 |
| maxcompute | `sqlflow.org/gomaxcompute`                          | v0.0.0-20210805 | 2021-08-05 |
| couchbase  | `github.com/couchbase/go_n1ql`                      | v0.0.0-20220303 | 2022-03-03 |
| ots        | `github.com/aliyun/aliyun-tablestore-go-sql-driver` | v0.0.0-20220418 | 2022-04-18 |

mymysql is the clearest drop, because `go-sql-driver/mysql` covers the same
database and shipped v1.10.1 on 2026-09-02. adodb is next, because `internal`
already aliases odbc to adodb only on Windows and odbc covers it.

### The Vertica container is gone

Resolved on 2026-09-27. usql's `contrib/vertica/podman-config` pointed at
`docker.io/vertica/vertica-ce`, which no longer exists. That file is gone along
with the rest of the container configuration. dbmeta now models Vertica and
starts releases 7.2, 9.1, 10.1 and 25.1 through `dbrun`. dbmeta's D88 records
how.

### vertica-sql-go splits a statement at every semicolon

`github.com/vertica/vertica-sql-go` splits each statement at its semicolons
before it sends it. It does not know that the `BEGIN ... END` body of a SQL
function contains them. `CREATE FUNCTION ... BEGIN RETURN ...; END` therefore
cannot be sent through usql at all, and the semicolon cannot be left out. A
PL/vSQL procedure works, because its body is dollar quoted and survives the
split. dbmeta found this while building its Vertica model, and its D88 has the
details. Report it upstream.

## Lowest priority

### Confirm that the non-Windows, non-macOS, non-Linux builds now work

Update, 2026-11-10: the maintainer asked for okage's `svg` package in place of
xo/resvg. okage is pure Go, so usql links no `libresvg.a`, and the undefined
`resvg_` symbols of issue 494 cannot happen. A build with `CGO_ENABLED=0` and
`-tags 'no_drivers charts'` succeeds on linux/amd64, and so does a cross build
of it for freebsd/arm64. Charts on FreeBSD, NetBSD and OmniOS are still to be
confirmed on the machines below. A driver that
needs cgo, such as DuckDB, can still need its `no_` tag there. The text below
is from before the change.

Update, 2026-11-05: usql has one build, and the chart renderer is in it, so a
default build links resvg again on every platform. On a platform that resvg has
no library for, the build needs `-tags no_charts`, or a `Build` constraint on
the charts feature in `gen.go` that names the platforms of resvg. That is a
question for a maintainer. DuckDB has been in the default build since
2026-09-23, so such a platform can need `no_duckdb` as well. The text below is
from before the change.

Charts are behind the `charts` build tag as of this change, so resvg is linked
only by `go build -tags charts` and `go build -tags all`. A default build and a
`most` build no longer reference it at all.

`github.com/xo/resvg` ships prebuilt static Rust artifacts instead of building
from source. Version 0.8.0 contains six copies of `libresvg.a`, for
`darwin_amd64`, `darwin_arm64`, `linux_amd64`, `linux_arm`, `linux_arm64` and
`windows_amd64`. The cgo preamble in `resvg.go` names those same six pairs in
its `#cgo <goos>,<goarch> LDFLAGS` lines. The file carries no build constraint,
so no other platform can compile the package. On any other platform the C code
compiles, because `CFLAGS` still points at `libresvg/resvg.h`, but no `LDFLAGS`
line matches. The linker therefore receives no `-L` and no `-lresvg`, and every
`resvg_` symbol is undefined. Issue 494 is this failure on the FreeBSD port for
arm64, armv7 and i386.

That failure is now expected only with the `charts` tag, so a default build and
a `most` build are expected to work on those platforms. Build usql on the
freebsd-rline, netbsd-rline and omnios-rline machines to confirm it. Note that
resvg may not be the only package those platforms cannot build, so a failure
there is not by itself a sign that this gating is wrong.

Gating does not close issue 494. The xo/resvg session established that a
per-platform module split does not close it either, because the `#cgo CFLAGS`
line in `resvg.go` carries no build constraint: the C still compiles on an
unsupported platform and the link still fails on undefined `resvg_*` symbols,
from a different set of files. Closing 494 needs an explicit build-tag-gated
stub in xo/resvg that fails to build with a message naming the platform, or
that compiles to a renderer which reports that it is unavailable. That work is
recorded in xo/resvg's `libresvg/README.md`.

Fixing charts on those platforms is a separate job and costs more. resvg can
learn to link a system `libresvg` when the platform provides one, which is what
the FreeBSD port needs. The Rust crate can also be cross-built for more targets
and the artifacts vendored, which grows the module and needs a Rust toolchain
for each platform.

## Not yet scheduled

Apply the `update-deps.sh` report fix to `release-21`. The `REMAINING:` report
on that branch uses the module list from before the update. `go list -m -u`
then fails on a module that `go mod tidy` removed, and the report claims that
nothing is outdated. The branch also still carries an obsolete
`github.com/opencontainers/runc` entry in `SKIP`. The fix is in a stash on that
branch named `release-21: update-deps.sh REMAINING report fix`.

## W43. Take the Drill, Solr, Elasticsearch, OpenSearch and DynamoDB drivers: Done

Done on 2026-10-07 on dburl v0.46.0 and dbimp v0.14.0. The five drivers are
dbimp's, pure Go over HTTP, and all are in the group `most`. DynamoDB replaces
`btnguyen2k/godynamo`, so the scheme `godynamo` goes, the aliases are `dy`,
`dyn` and `dynamo`, and the URL is
`dynamodb://key:secret@host:port?region=us-east-1`. `go.mod` loses godynamo and
the AWS modules that only it needed. Each driver reports no count of rows
affected through `drivers.RowsAffectedOrZero`, and none has a metadata model
in dbmeta, so the describe commands report that they are not supported (D3).

Checked through usql on drill-1.22.0, solr-10.0.0, elasticsearch-9.5.3,
opensearch-3.9.0, dynamodb-3.3.1 and alternator-2026.3 from dbrun: a query,
NULLs, an error with its name, and a wrong password (HTTP 401 for Solr,
Elasticsearch and OpenSearch, the login page for Drill, and
`UnrecognizedClientException` for Alternator, which is the one flavor that
checks the signature). Drill also ran `CREATE TABLE AS` and `DROP TABLE`.
Solr needs the collection in the URL path.

The gap, closed on 2026-10-08: Drill, Solr and Elasticsearch refuse a
statement that ends in `;`, and dbmeta v0.4.0 holds a model for each, with
`TerminatorStripped`. usql took v0.4.0, dropped their `noModel` entries and
their Version hooks, and checked a piped `select 1 as a;` and `\dt` on all
three. Drill's banner reads `Apache Drill 1.22.0` from dbmeta, and Solr and
Elasticsearch print only their driver name, because dbmeta reads no version
for them yet. OpenSearch takes `;` already and has no model, and DynamoDB has
no model either, so both keep `noModel` entries.

Not checked: Drill 1.21.2, the other Solr, Elasticsearch, OpenSearch and
DynamoDB releases, and a write to DynamoDB, because DynamoDB Local refuses
`CREATE TABLE` as PartiQL.

`TestRegistryIsKeyedByScheme` fails in the default build with "found 16
registered drivers, expected at least 20". It failed before W43, and it passes
with `-tags most`.

Fixed on 2026-11-01. The test no longer expects a fixed number of drivers. It
reads the build tags of the test binary, finds each file in `internal` whose
build constraint the tags satisfy, and expects the driver of each such file to
be registered. It passes in the default build and with `most`, `no_base mysql`,
`no_pgx` and `no_base redshift`.

## W44. Take the Druid driver: Done

Done on 2026-10-08 on dburl v0.46.0 and dbimp v0.14.0. The driver is dbimp's,
pure Go over HTTP, read only, in the group `most`. dbmeta has a Druid model, so
the version and the describe commands come from it and usql adds no reader
(D3), and a trailing `;` is stripped by the model's Terminator.

Checked through usql on druid-38.0.0 from dbrun: the banner (`Apache Druid
38.0.0`), a query with NULLs, an error with its code, the refusal of an
`INSERT`, a wrong password (HTTP 401), the ordinary user, and `\dtS`. Not
checked: druid-37.0.0, and `\d` of a table with data, because the server held
none.

## W45. Move Cassandra from xo/cql to xo/cassandra: Done

Waits on dburl and xo/cassandra. The maintainer said on 2026-10-08 that the
Cassandra driver moves from `github.com/xo/cql` to `github.com/xo/cassandra`,
and drops the CQL name, so that it is consistent with the other drivers. Checked
the same day: the checkout of `xo/cassandra` still has the module path
`github.com/xo/cql` and the tag v0.1.0, and dburl v0.46.0 still names the scheme
`cql`, with the aliases `ca`, `cassandra`, `datastax`, `scy` and `scylla`.
Nothing has been released under the new name.

What usql changes when dburl and the driver release it:

- `go.mod` takes the new module, and `drivers/cassandra` imports it, in place of
  `github.com/xo/cql`, and registers under the scheme name that dburl then
  gives, which is `cassandra` in place of `cql`. The `See:` and `// DRIVER`
  lines follow, and `gen.go` rewrites the README tables, the `internal` build
  tags and the link bar.
- `CQL_DEBUG` and its log line are renamed. Check whether the old name stays as
  a spelling that is still read, which a maintainer decides.
- The scheme `cql` goes from dburl, or stays as an alias. That is dburl's and
  the maintainer's decision, and usql adds no alias of its own (rule 12). The
  README example `usql cql://host/` and the tag `cql` change with it.
- dbmeta names its dialect `cql`, and `drivers.Language` and the version and
  metadata reads go through it. Ask dbmeta whether the dialect keeps its name,
  because the language is still CQL.
- `docs/RELEASE.md` names `cql` in the password-change list and the table of
  dialects, and says "Cassandra moves to `github.com/xo/cql`". Fix all three.
  The batches of CQL stay, because that is the name of the language.
- Check on a server from dbrun: the banner, a query, `BEGIN BATCH` to `APPLY
  BATCH`, a wrong password, `\dt` and `\copy`.

Update, 2026-10-08: the cassandra project says the module is now
`github.com/xo/cassandra` and the driver registers as `cassandra`, but it has
no tag, and its repository holds the change uncommitted. dburl has no release
that names it either, and `gen.go` reads dburl's registry from `go.mod`, so
usql cannot move with a `replace` alone: the README tables, the build tags and
`internal/internal.go` would still say `cql`. usql waits for both tags. The
peer's note about `LexerName` does not apply, because the chroma lexer is gone
(W36).

What the cassandra project says changes in the driver, 2026-10-08. `ParseDSN`
and `NewConnector` keep their signatures. `ParseDSN` reads only a
`cassandra://` URL, with one host in the host part and more hosts as repeated
`host` keys, so it must get the URL that dburl writes after dburl moves, and
usql's `Open` hook passes the DSN that usql builds from that URL. Value types
change: decimal is `*apd.Decimal`, varint `*big.Int`, date `dbimp.Date`, time
`dbimp.LocalTime`, duration `dbimp.Interval`, inet `netip.Addr`, list, set and
tuple `[]any`, a map with a text key and a UDT `map[string]any`, and a vector
`dbimp.Vector[T]`. `BeginTx` and named arguments fail with an error that wraps
`dbimp.ErrNotSupported`. The option types become functions, such as
`WithConsistency` and `WithPageSize`.

usql has no code for the types or the options, because `drivers/cassandra`
only opens the connection and reads errors. Check these on a server when it
moves: `\copy` into and out of Cassandra, because the shared copy code starts
a transaction and `BeginTx` now fails (it needs `FlexibleCopyWithInsert` with
no transaction, as for rqlite), a `BEGIN`, and the printing of each value type
above, which `tblfmt` formats.


Update, 2026-10-08, later: usql took dburl v0.47.0 and `github.com/xo/cassandra`
v0.1.0, which pulled dbimp to v0.15.0. `drivers/cassandra` imports the new
module and registers `cassandra`. The debug variable `CQL_DEBUG` is gone with the
logger it switched on (W51). The README and
`docs/RELEASE.md` follow. Open: dburl's dialect for Cassandra is now
`cassandra`, and dbmeta v0.4.0 and its main branch still name it `cql`, so
dbmeta has no model for the dialect and `TestEveryDriverReadsThroughDbmeta`
fails. dbmeta has been asked to rename it. Do not commit this move before that
release. The `cql` rows of the password and statement-form lists in
`docs/RELEASE.md` are dbmeta's dialect names, and change with it. Not yet
checked on a server: the banner, a query, `BEGIN BATCH`, a wrong password,
`\dt`, `\copy` (the `BeginTx` problem above) and the new value types.

Done on 2026-10-08. dbmeta v0.7.0 names the dialect `cassandra`, and usql took it,
so `TestEveryDriverReadsThroughDbmeta` passes again. Checked through usql on
cassandra-5.0 from dbrun: the banner (`Cassandra 5.0.9, CQL 3.4.7, Protocol
v5`), a query with NULLs, and the types decimal, varint, date, time, inet,
list, map and duration, `BEGIN BATCH` with a `$$x;y$$` string, a wrong
password, and `\dt` and `\d`. `\copy` says that the driver does not support it,
as it never did, because the driver has no Copy hook. Open: dbmeta's Cassandra
model ignores the schema and name filters, and the formatter does not narrow
the result, so `\dt ks.*` also lists the system keyspaces. dbmeta has been
asked for one shared helper. Not checked: scylla.

## W46. Bring the describe output back to psql and to v0.21.6, PostgreSQL first

The maintainer asked on 2026-10-08 for the describe commands to give at least
the information of the last release (v0.21.6), with the columns and names of
psql, and the same column names where it is the same column. Extra columns and
extra commands are fine. psql's style and names win over the old usql's. The
databases follow PostgreSQL one at a time, with v0.21.6 as the baseline where
there is no psql.

The harness is `testdata/describe`. `fixture.sql` builds a database with every
kind of PostgreSQL object, `commands.txt` lists 179 commands in their forms, and
`run.sh` runs them on psql, the old usql and the new one, as csv.
`compare.py` lists the columns that psql has and usql lacks, `values.py` lists
the cells that differ for columns both have, and `sections.py` compares the
sections of `\d+ NAME`. It starts no database, so it is not a test (rule 6).
W37 records a smaller set of describe commands as goldens, in
`drivers/testdata/dbrun`, and this harness stays the comparison with psql.

First run, 2026-10-08, on postgres-18 with dbmeta v0.4.0:

- Three commands fail with a NULL scan error in dbmeta: `\d` of a table with
  an INCLUDE or expression index (`descending`), `\ddp` (`schema`) and `\drds`
  (`database`).
- The relation lists lack Owner, Persistence, Access method and Size (and
  v0.21.6's Rows). `\di` lacks Owner, Persistence and Size, and v0.21.6's
  Primary? and Unique?. `\d+` lacks Collation, Storage, Compression and Stats
  target for columns, and almost every footer section of psql: partitions,
  inheritance, policies, publications, not-null constraints, rules, statistics
  objects, view definitions, options, access method, and the server of a
  foreign table.
- Other lists differ by one or two columns, such as `\dn+`, `\dx`, `\l`, `\dRp`,
  `\dRs+`, `\dFp+`, `\do+`, `\dC+`, `\df+`, and `\dD`.
- Commands that new usql does not know: `\da+`, `\dPt`, `\dPi`, `\dPn`.
- v0.21.6 had far fewer sections than psql. Only Indexes, Check constraints,
  Foreign-key constraints, Referenced by and Triggers match.

The report went to dbmeta on 2026-10-08, which owns the fields. usql's
formatter owns the layout, the names and the order.


Progress, 2026-10-08, on dbmeta v0.8.0 (D197 and D198). The three scan
failures are gone. The formatter now prints the Owner, Persistence, Access
method, Size and Rows of relations, the Owner, Persistence and Size of
indexes, the Collation, Storage, Compression and Stats target of columns, the
identity and generated defaults, the partial-index WHERE and the index flags
(INVALID, CLUSTER, DEFERRABLE, INITIALLY DEFERRED, REPLICA IDENTITY), the
Leakproof? and Source code of functions, psql's titles for each class, the
`Unlogged` prefix of a title, `\da+` and `\dP[itn]`. A column that no row has a
value for is left out, so databases that give none keep their output. Left, and
asked of dbmeta: the sections of `\d+ NAME` (D199), the fields and text forms
listed in the report of the same day (`\dP` sizes, FDW options, `\dT+`
elements, privileges and policies, `\dn+`, `\dx`, `\l`, `\dRp`, `\dRs+`,
`\dFp+`, `\dAo+`, sequence cache), and the values of `\dD`, `\dFd+` and the
`\dA` family. After that, the other databases follow, with v0.21.6 as the
baseline.

Progress, 2026-10-09, on dbmeta v0.9.0 (D199, D200 and D201). The formatter now
also prints the sections of `\d+ NAME`: the partition key, the partitions and
their bounds, `Partition of`, the inheritance of a table, policies, rules,
statistics objects, publications, not-null constraints, view definitions,
options, access method, and the server and options of a foreign table. The
lines of an index come from the definition of the database, with `UNIQUE
CONSTRAINT` and `EXCLUDE`. Names of related tables are written without a schema
where the database says they resolve without one. `\dn+`, `\dx`, `\l`, `\dRp`,
`\dRs+`, `\do+`, `\dAo+`, `\dP`, the FDW options, `\dT+` elements, and the
column privileges and policies of `\dp` follow psql. The harness shows these
differences left: `\d` of an index lacks the Storage and Stats target of its
columns and the type of an expression, `\dFp+` prints no per-parser table,
`\dC+` gives no Leakproof? (the cast has none), the column options of a
foreign table are empty, and `\dRs+` cannot be compared on a database with no
subscriptions.

The maintainer changed the goal on 2026-11-04: the describe output of usql must
be the same as psql's, not psql's with extras. The maintainer dropped the Rows
column of the
relation lists and the Source code column of `\df+`, which this item kept
from v0.21.6. psql 18 has neither, and `\sf` prints the source.

Progress, 2026-11-04, on dbmeta v0.27.0, against psql 18.6 and dbmeta's
`northwind` fixture on PostgreSQL 18. 124 of the 184 commands of
`testdata/describe/commands.txt` print what psql prints, byte for byte in the
aligned format, where 28 did before. 120 of the 196 `\d NAME` and `\d+
NAME` commands on the relations of the fixture do. The formatter now ends a
table with psql's blank line, names the kind in its "Did not find" lines,
lists indexes as one more class of `\d`, shows the definition of a view,
the constraint of a partition and the not-null constraints only for `+`, and
follows psql's columns for `\dP`, `\dRs+`, `\dAp`, `\du` and `\dx+`. Left,
and asked of dbmeta the same day: the visibility of an object on the search
path (41 commands), the order of the rows, the name and type of an index
column, its Storage and Stats target, a partitioned index, an identity
sequence, the pretty form of a generated column, the non-default settings of
`\dconfig`, the languages of `\dLS`, the system roles of `\drg`, the kinds
of `\dd`, the case of `\dA`, the `*` of `\da`, and the token types of
`\dFp+`. The formatter drops its own sort once dbmeta orders the rows as
psql does.

Progress, 2026-11-04, on dbmeta v0.29.2 (its D262). 180 of the 184 commands
and all 196 of the `\d NAME` and `\d+ NAME` commands print what psql 18.6
prints on northwind. The formatter applies psql's rule for the search path,
keeps the order of dbmeta's queries, and prints the columns, partitions and
access method of an index, identity sequences, `\dd`, `\dconfig` and `\dFp+`
as psql does. Left: psql sets `application_name` to `psql`, which
`\dconfig` lists. And usql writes an error as `error:` where psql writes
`ERROR:`, with the same text.

Decided on 2026-11-29: usql sets `application_name=usql` on PostgreSQL. A
dburl option sets it, and applies only when the URL names no
`application_name`. The prefix of an error stays `error:`.

Done on 2026-11-29 with dburl v0.59.1. `drivers.ParseURL` parses every URL
of a connection with `dburl.WithApplicationName("usql")`, which adds
`application_name=usql` to the DSN of postgres, pgx, pq, cockroachdb,
cratedb and redshift when the URL names none. `TestURLApplicationName`
checks it. dburl leaves out questdb, because its server was not checked.

Moved here from W31 on 2026-11-29: the second pattern of `\dAc` and `\dAf`
matches the name of the class or family, where psql matches the input type.
It needs a field of `dbmeta.Args` that dbmeta binds to the `type` parameter of
the query, and `byAccessMethod` in `metacmd/describe/lists.go` then passes
the pattern in that field.

Done on 2026-11-30 with dbmeta v0.52.0 (its D309): `byAccessMethod` passes
the second pattern of `\dAc` and `\dAf` as `dbmeta.Args.Type`. It matches the
input type of an operator class, and the types of the classes of an operator
family, as in psql. `\?` names it `TYPEPTRN`, as psql's help does. `\dAo`
and `\dAp` still pass the second pattern as the name of the operator family.


## W47. Remove the godror driver: Done

Done on 2026-10-09 at the maintainer's request: godror is not needed, because
the oracle driver is pure Go. The driver, its generated file and its modules are
gone, and the README and the samples use `oracle`. No driver is in the group
`all` now. dburl v0.48.0 dropped the scheme `godror` and its alias `gr`, and
usql took it, as AGENTS.md asks. Also stale in `_samples/usqlpass`: the lines
for `cql`, `ignite` and `mymysql`, schemes that went in earlier changes.

## W48. Fold orshared into the oracle driver: Done

Done on 2026-10-09 at the maintainer's request. `drivers/oracle/orshared` held
the registration that the oracle and godror drivers shared. godror is gone, so
the registration is in `drivers/oracle/oracle.go` and the package is removed.

## W49. Move Snowflake to dbimp's driver: Done

Waits on dburl and on the maintainer. dbimp v0.16.0 (2026-10-10) has
`github.com/xo/dbimp/snowflake`, a driver over the SQL REST API with no Arrow,
which could replace `gosnowflake` in `drivers/snowflake`. dbimp asks usql to
wait until dburl writes the key as the password of the URL, and until the
maintainer decides. What it says the move changes: `RowsAffected` wraps
`dbimp.ErrNotSupported` when the server gives no count, which
`drivers.RowsAffectedOrZero` already handles. The version statement is
`SELECT CURRENT_VERSION()`, and dbmeta's Snowflake model gives it already.
`BeginTx` fails with `dbimp.ErrNotSupported`, so `\copy` must copy without a
transaction, as ClickHouse does. dbimp verified it on a trial account, and its CI
replays recordings only. usql cannot test it, because the Snowflake credentials
are dbmeta's. Nothing is done.

Done on 2026-10-10, on dburl v0.49.0 and dbimp v0.16.0, which dburl needed
before usql could move: both drivers register `snowflake`, so usql links one,
and dburl now writes the URL for the dbimp driver. `drivers/snowflake` imports
`github.com/xo/dbimp/snowflake`, reads its error code and HTTP 401 for a wrong
key, counts no row for a statement with no count, and copies without a
transaction. `gosnowflake` and the modules that only it needed are out of
`go.mod`. It builds and the tests pass, but nothing has run it against
Snowflake, because the credentials are dbmeta's. A maintainer decides whether
dbmeta tests it, or runs it by hand.


## W50. Move BigQuery, Cosmos DB, Athena, Databricks and Spanner to dbimp's drivers: Done

Waits on dbimp and dburl. The maintainer decided on 2026-10-10 (told by dbmeta)
that dbimp writes drivers for BigQuery, Cosmos DB and Athena, and dburl renames
the schemes to name them. usql will then import them in place of
`gorm.io/driver/bigquery`, `gocosmos` and `athenadriver`. dbmeta has no model
for the three (its D194), so usql keeps their `noModel` entries.

What usql holds for them, and told dbimp on 2026-10-10: BigQuery has no hook.
Cosmos DB has none, and stripped a trailing semicolon until the `Process` hooks
went (W28). Athena has a Version hook, `SELECT node_version FROM
system.runtime.nodes LIMIT 1`, and stripped the semicolon too. When they
move, the Athena hook goes if dbmeta or the driver gives the version, and the
rest follows the move of ClickHouse (W42): the error type, the wrong password,
`drivers.RowsAffectedOrZero`, and `\copy` without a transaction if `BeginTx`
fails. usql has no account for any of the three, so the checks are by hand or
through dbmeta. Nothing is done.

Update, 2026-10-11. The maintainer said that all five are dbimp implementations
now, and dburl moved the five schemes (athena, bigquery, cosmos, databricks and
spanner). usql wrote the five drivers against the local checkouts of dburl,
dbimp and dbmeta through `go.work`, which is not committed: each reads the error
type of its package, takes a wrong credential from HTTP 401 (BigQuery, Cosmos DB
and Spanner), from the signature error (Athena) and from the message "Invalid
access token" (Databricks, which answers 403), and counts no row for a statement
with no count. Athena, BigQuery and Databricks copy without a transaction,
because `BeginTx` fails. Cosmos DB reads only, and Spanner has transactions. The
Athena Version hook is gone, because dbmeta has a model. `go.mod` still names
released versions, so the commit waits for the tags of dburl and dbimp, and for
dbmeta to rename its Athena dialect from `awsathena` to `athena`, which
`TestEveryDriverReadsThroughDbmeta` needs. Not checked on any server: usql has
no account for any of the five.


Update, 2026-10-11, from dbimp v0.17.0 (it holds the five packages, and dburl
has not tagged the schemes yet):

- Version: BigQuery, Databricks, Athena and Spanner answer no `SELECT
  version()`, so the usql drivers carry no hook, and the version is what
  dbmeta's model gives.
- Cosmos DB: the new driver reads only, and every `Exec` fails with
  `dbimp.ErrNotSupported`. A user who writes documents loses that, because
  `gocosmos` could write. A maintainer decides whether that stays, since usql
  has no other way to write to Cosmos DB.
- Credentials: BigQuery and Spanner take the PATH of a service account key file
  in the query (`credential_file`), never the key text. Databricks takes the
  token as the password, Athena takes the key and the secret as the user and the
  password, and Cosmos DB takes the master key as the password. The README and
  the samples name none of the five today.
- Statements: Spanner and Athena refuse several statements in one request, and
  BigQuery returns the last result. Cosmos DB strips one trailing semicolon, and
  Athena and Databricks accept one.
- Types to check by hand when a server is there: what usql prints for a DECIMAL
  (`*apd.Decimal`), a UUID, an interval (`dbimp.Interval`) and JSON. Cosmos DB
  columns are the keys of the first row, and Databricks returns an error for a
  cut or chunked result.

Done on 2026-10-11 on dburl v0.50.0, dbimp v0.17.0 and dbmeta v0.13.0. The five
drivers are in, `go.mod` names the released versions, and `gocosmos`,
`databricks-sql-go`, `go-sql-spanner`, `athenadriver`, `gorm.io/driver/bigquery`
and the modules that only they needed are out. `go.mod` is fully
tidy, since rline v0.1.0 is tagged. Built and tested, and checked
by no server.

## W51. Keep a batch of CQL as one statement, through the grammar: Done

Done on 2026-10-11 on transit v0.4.0. The grammar has the option `Batches`,
which keeps a batch from `BEGIN BATCH`, `BEGIN UNLOGGED BATCH` or `BEGIN COUNTER
BATCH` to `APPLY BATCH` as one statement. `drivers.Language` turns it on for a
dialect that dbmeta gives batches, so no code names Cassandra. The handler no
longer collects the statements of a batch itself: its fields, the check
`drivers.IsBatchQueryPrefix` and the `\g` rule for a batch are gone, and the
interactive prompt no longer changes inside a batch. The Cassandra driver is
rewritten to the two things usql still adds: a timeout of five minutes for a
request when the URL has no `timeout` key, which the maintainer kept on
2026-10-11 after trying without it, and the check for a wrong password, because
the driver has no type for it. Its errors, row counts and value types come from
`github.com/xo/cassandra`, and the debug logger, the error regexps, the row
count and the JSON conversion are gone. Checked on cassandra-5.0: a batch with a
`$$x;y$$` string, an unlogged batch on one line, a `decimal`, a list, a map, a
`varint`, an `inet` and a `duration`, and the errors of a bad statement and a
bad password. The tag printed for a batch is `BEGIN BATCH` where it was `APPLY
BATCH`, and an unfinished batch sent with `\g` fails at the server.


## W52. Scrub the drivers of dbimp down to what only usql knows: Done

Done on 2026-10-11 at the maintainer's request, after the Cassandra rewrite
(W51). A dbimp driver reports its own errors and counts, so usql's generic code
does what the hooks did:

- `drivers.IsPasswordErr` takes an HTTP 401 as a wrong credential for every
  driver, so a hook for 401 alone is gone.
- `drivers.RowsAffected` counts zero for an error that wraps
  `dbimp.ErrNotSupported`, so `drivers.RowsAffectedOrZero` and the field
  `Driver.RowsAffected` are gone.
- `\copy` takes each insert alone when `BeginTx` fails with
  `dbimp.ErrNotSupported`, so ClickHouse, rqlite, Snowflake and the others need no
  special `Copy`: it is `drivers.CopyWithInsert(drivers.QuestionMark)`. Trino and
  Presto begin a transaction and then refuse the write, so they keep
  `drivers.CopyWithInsertNoTransaction`.
- The `Err` hooks of every dbimp driver are gone. Each error prints as its own
  `Error()` says, such as `clickhouse: UNKNOWN_TABLE (60): ...` and `druid:
  INVALID_INPUT: ...`, which names the code of the server and sometimes the HTTP
  status.

What is left in the 26 drivers is what usql cannot take from the driver: the
registration, the check for a wrong password where it is not a 401 (Athena,
Avatica, ClickHouse, Databricks, Drill, DynamoDB and Neo4j), `AlwaysQuery` for
ArangoDB, InfluxDB, Neo4j and SurrealDB, the Version of DynamoDB, InfluxDB and
Pinot, the `Copy` placeholder, and `ForceParams` for Couchbase. Six drivers
(Cosmos DB, Druid, Elasticsearch, OpenSearch, Solr and Spanner) are a bare
registration. Those hooks are database facts, which belong in dbmeta (D3), or
in dbimp for the wrong password: dbimp has been asked for one way to say that an
error is an authentication failure. Checked on clickhouse-26.9 (an unknown table,
`\copy` of two rows, a count) and druid-38.0.0 (an error, a 401). Not checked on
the other servers.

Update, 2026-10-11, on dbimp's `ErrAuthentication` (its D197, after v0.17.1):
every dbimp error matches `errors.Is(err, dbimp.ErrAuthentication)` when the server
refused the credential and not when it refused a permission, so
`drivers.IsPasswordErr` asks that one question and the wrong-password hooks of
Athena, Avatica, ClickHouse, Databricks, Drill, DynamoDB and Neo4j are gone.
`drivers/avatica/avatica_test.go` now checks the classification through
`drivers.IsPasswordErr`. usql builds against the local dbimp checkout through a
`go.work` that is not committed. dbimp tagged it in v0.18.0 on 2026-10-11, and
`go.mod` names that release.

Next reduction, for the maintainer to decide: eight drivers (Avatica, Cosmos DB,
Drill, Druid, Elasticsearch, OpenSearch, Solr and Spanner) are now a
registration and nothing else. `drivers.Available` could list every dburl scheme
whose driver database/sql has registered, and `gen.go` could write the blank
import of the dbimp package into `internal/` for a scheme with no hooks, so that
no `drivers/<name>` package exists for it.

Update, 2026-11-05: the next reduction is done, at the maintainer's request,
together with the move to one build. Every driver whose package held only a
blank import and `drivers.Register(name, drivers.Driver{})` lost its package.
That was 36 drivers, the eight above and also the drivers of dbimp, Oracle,
Cassandra, ODBC, DuckDB, ChaiSQL, Firebird, FlightSQL, Hive and VoltDB. Each is
an entry in `plainDrivers` in `gen.go`, which holds its build tag, a build
constraint where it needs one, and in a comment what usql knows of it. `gen.go`
takes the package to import and the name to register from the dburl scheme of
the tag, and writes both into `internal/<tag>.go`, so `\drivers` and
`drivers.Available` list the same drivers as before. The tests of Avatica,
Cassandra, ODBC and Oracle moved to `drivers/refused_test.go`. A driver with a
hook keeps its package, and so do the drivers that register another driver under
their own scheme, such as tidb and cockroachdb.


## W53. Move the configuration facts of the drivers into dbmeta: Done

Done on 2026-10-11, on dbmeta v0.14.0 and dburl v0.51.0. The update of
2026-10-11 in W54 says what moved.

Waits on dbmeta. The maintainer asked on 2026-10-11 that the common facts that
drivers set by hand come from dbmeta's `Info`, so that usql applies them for
every driver and no code names a database (D3). usql told dbmeta the inventory
the same day:

- The placeholder of `\copy`'s `INSERT` (`?`, `:1`, `@p1` or `$1`) from
  `Info.Placeholder`, and a flag for Trino and Presto, which refuse a write inside
  a transaction. libpq and pgx keep their native COPY.
- `AlwaysQuery` for ArangoDB, InfluxDB, InfluxQL, Neo4j and SurrealDB.
- A static version for a product with no statement for it: DynamoDB and Pinot.
- Defaults of the DSN when the key is absent (Cassandra `timeout=300s`,
  Couchbase `txtimeout=30m`, Hive `auth=NONE`) and forced values (the MySQL family
  `parseTime`, `loc` and `sql_mode`, and SQLite `loc=auto`). Oracle's `ORACLE_SID`
  stays, because it reads usql's environment.
- `UseColumnTypes` for the MySQL family and Databend.

When dbmeta releases them, the hooks go and `drivers.Driver` keeps only what is Go
code: `Open`, `ColumnTypes`, the converters, native copies and the check for a
wrong password that is not a dbimp error. Then the drivers with no code left have no
package (see W52).

## W54. Share the native COPY of lib/pq and pgx: Done

Done on 2026-10-11 at the maintainer's request. lib/pq has deprecated
`pq.CopyIn` and `pq.CopyInSchema`, which the `libpq` driver used, and the `pgx`
driver repeated the code that finds the columns of the target table. Both now
use `drivers.CopyTarget`, which reads the schema, the name and the columns of
the target, and `drivers.CopyRows`, which scans the source rows for a copy. The
`libpq` driver writes `COPY "schema"."table" (columns) FROM STDIN` itself, with
`pq.QuoteIdentifier`, and reads the bytes that lib/pq returns for a numeric as
text, which it did not before (a numeric failed with `invalid input syntax`).
`pgx` closes its connection and its statements, which it did not. A name may be
quoted (`"Mixed Case"` and `public."Odd.Table"`), and a name with no quotes
keeps the case of its letters. Both drivers dropped the path for a copy whose
target is an `INSERT` statement, which failed in lib/pq and was never in pgx.
Checked on postgres-18 through `postgres://` (pgx) and `pq://`: 2,501 rows with
NULLs, numeric, timestamptz, bytea and jsonb, a schema-qualified table, a list
of columns and a quoted name. CockroachDB, Redshift, CrateDB and QuestDB share
the pgx copy and are not checked.

Update, 2026-10-11. The maintainer decided that the copy placeholder (with the
flag for Trino and Presto), the rule that every statement is a query, the static
product string and the scan by the driver's type live in dbmeta, and that the
DSN defaults live in dburl, which released them in v0.51.0. usql read them:
`drivers.Copy` writes the INSERT of a database that has a placeholder, and takes
each row alone for one that needs autocommit. `drivers.Process` runs each
statement of such a database as a query. `drivers.Version` prints the product
string. `drivers.UseColumnTypes` asks the dialect. The `Copy`, `AlwaysQuery`,
`UseColumnTypes` and `ForceParams` hooks, the static `Version` hooks of DynamoDB
and Pinot, and the helpers they used are gone, except Oracle's `ORACLE_SID`, the
native copies of libpq and pgx, and InfluxDB's and csvq's version. A MySQL or
SQLite URL that writes `loc=UTC` now keeps it, because dburl sets `loc` only
when the URL has none, where usql forced it. A driver with a placeholder in
dbmeta and no `Copy` hook now tries the INSERT, where it said that copy is not
supported. dbmeta tagged the facts in v0.14.0 on 2026-10-11, and `go.mod` names
it, so the build needs no `go.work`.


## W55. Run usql against the hosted services: Done

Done on 2026-10-11 at the maintainer's request, with the accounts that dbsetup
made for usql (a user or a scratch schema of its own on each service, files in
`~/.config/dbmeta/usql`, read into the process only). Each service got the
banner, a query with NULLs and the common types, an error, a wrong credential
where it can be built, `\dt` and `\d`, a table of `usql_*` with rows with NULLs,
`\copy` of them into a second table, and a trailing semicolon. The tables are
dropped.

- Snowflake, BigQuery, Spanner, Athena (an Iceberg table), Databricks and
  Redshift Serverless worked, with the exceptions below. Cosmos DB reads only: a
  query on the partition key and `\dt` worked, `\d` says that it is not supported
  (the model has no columns), a write is refused as designed (D190), and a wrong
  key is `401 Unauthorized`.
- Fixed in usql: the generic `\copy` failed on any row with a NULL for a driver
  that reports a string, number or time as the scan type (it scanned into the type
  and not into a type that takes a NULL), so it now uses the same null-safe
  destination as the result table. Redshift has no COPY FROM STDIN, so it copies
  by INSERT, where it used the native copy of pgx and failed. Redshift answers a
  wrong password with `28000` and not `28P01`, so the pgx driver takes the class
  28 as a wrong password, which it did not, and Redshift never asked for it again.
- Open, and told to the owner: dbmeta's Redshift model reads `SVV_TABLE_INFO`,
  which an ordinary user may not, so `\dt`, `\d` and `\dv` fail for a user who is
  not a superuser. dbimp types a NULL parameter as STRING, so a copied NULL into a
  BigQuery column that is not a string is refused. The wrong credential could not
  be tried on Snowflake, because a key that is not valid PKCS8 fails before it
  reaches the server.
- Not checked: CrateDB, QuestDB and CockroachDB share the native copy of pgx,
  which may fail as Redshift's did.

## W56. Move Exasol to dbimp's driver: Done

Waits on dburl and the tags of dbimp. The maintainer said on 2026-10-11 that
Exasol is moving to a dbimp implementation. dbimp has
`github.com/xo/dbimp/exasol` (its W44) in its repository, over the WebSocket API
with no cgo, and has not tagged it. dburl still names
`github.com/exasol/exasol-driver-go` and writes the DSN of that driver
(`host:port?user=...`), so the move needs dburl to name the new package and to
write the form that dbimp reads
(`exasol://user:password@host:8563/schema?tls=...`).

usql wrote its side against the local checkout of dbimp (not committed, through a
`go.work`): `drivers/exasol` is a bare registration, because dbimp's errors, row
counts and refused credentials are generic here (W52), and the Exasol model of dbmeta
gives the metadata, the placeholder of `\copy` and the version. The old error
regexp is gone. `go.mod` still names `exasol-driver-go`, and
`TestDriverSeeMatchesDburl` fails until dburl moves, because it compares the `See:`
line with dburl's. Not run against a server: the new driver cannot read the DSN
that dburl writes today. Checks for after the tags: a query, a wrong password, `\dt`,
`\d` and `\copy` on `exasol-2026.2.0`, which dbrun starts.

Update, 2026-10-11. dburl has the change staged and not released (its D66): the scheme
names `github.com/xo/dbimp/exasol` and writes `exasol://user:password@host:port/schema?key=value`.
With the local checkouts of dbimp and dburl in `go.work`, the registry checks pass and
the README row follows dburl. Checked on `exasol-2026.2.0` from dbrun: the banner
(`Exasol 2026.2.0-nano.6`), types with NULLs, an error (`42000`), a wrong password
(`08004`), `\dt` and `\d`, `\copy` of rows with NULLs and with a list of columns, and a
trailing semicolon. A decimal prints without its trailing zero (`1.5` for
`decimal(10,2)`), where the other drivers keep the scale. `go.mod` waits for the tags
of dbimp and dburl.

Done on 2026-10-11 on dbimp v0.20.0 and dburl v0.52.0, both tagged. `go.mod` names
them, `exasol-driver-go` and the modules that only it needed are out, and the build
needs no `go.work`. dbimp v0.20.0 also writes a NULL argument of BigQuery as the literal
NULL, which fixes the copied NULL into a column that is not a string (W55).

Update, 2026-10-11, on dbmeta v0.15.0: Redshift's tables statement no longer reads
`SVV_TABLE_INFO`, so `\dt`, `\d` and `\dv` work for an ordinary user, and `Args.WithTableInfo`
asks for the size, the rows and the options. The verbose list (`\dt+` and its
forms) sets it only for a model that takes `with_table_info`, and runs again without
it when the read fails, so an ordinary user sees the other columns with no size and
rows. No code names Redshift. Checked on PostgreSQL (`\dt+` still has Size and
Rows). Not rerun on Redshift, because the account that dbsetup made for usql is
gone.


## W57. Sweep the documents and the code for what the refactoring left: Done

Done on 2026-10-11 at the maintainer's request. The sweep found and fixed:

- The README said that interactive queries are syntax highlighted with Chroma,
  and listed the Chroma variables. Highlighting is not part of this release, so
  the README, the feature list and the descriptions of the `SYNTAX_*` variables
  now say that they do nothing yet.
- The completer logged an error to standard output on every failure to list
  objects, through a logger that nothing could change. It stays silent now, and
  the four options that nothing used are gone.
- Dead code: the `adodb` fallback of `internal/z.go`, `env.Untick`,
  `env.GetPrint`, `indexCols.all` and the placeholder of the SQL Server driver.
- Package comments of the drivers named the drivers that they replaced, and said
  that usql has not tested the hosted services, which it has (W55). Spanner said
  that dbmeta has no model for it. The Spanner, Cosmos DB and Exasol comments
  are current. Five package comments had lost the `See:` and `Group:` lines to a
  blank line before `package`, which `TestDriverSeeMatchesDburl` caught.
- `docs/DRIVER.md` quoted the size of an all-driver binary (215 MB) and a scheme
  that differed from its tag (DynamoDB) that no longer exist, and now says what
  a dbimp driver needs. `docs/PLAN.md` lists the questions that are open for a
  maintainer, where it said none. `docs/DBMETA.md` says that the migration is
  done and no longer describes a `go.work`. `docs/PROGRESS.md` and
  `docs/RELEASE.md` follow the hosted runs, the facts that moved to dbmeta and
  dburl, and the removed hooks. AGENTS.md lists dbimp, transit, cassandra and
  odbc as siblings.
- The samples no longer name `cql`, `mymysql` or `ignite`.

What the sweep left alone, as history: BACKLOG.md and the decisions, and the
accounts of removed drivers in CONTRIBUTING.md.

## W58. Put the highlighting documentation back when highlighting returns: Done

Done on 2026-10-14 at the maintainer's request. The new `highlight` package
draws the input as it is typed. It parses the text with the usql grammar of
transit, parses each statement with the SQL grammar of the dialect, and runs the
highlight queries of both. The colors come from transit's `styles` module, which
has the styles of Chroma, and the line editor draws them at the depth that the
terminal allows. The README, `env/list.go`, `docs/RELEASE.md` and
`docs/PROGRESS.md` say so again.

The settings keep their names and their defaults:

- `syntax_hl` turns highlighting on. It starts off for a terminal with no color
  and when `NO_COLOR` is set.
- `syntax_hl_format` is a Chroma formatter name that now sets the number of colors:
  `noop` draws none, and `terminal`, `terminal256` and `terminal16m` draw 16, 256
  and 24 bits. A name outside these is an error.
- `syntax_hl_style` is the name of a style of transit. A name that is not one is
  an error.
- `syntax_hl_override_bg` keeps the background of the terminal when it is true.
  When it is false, the background of the style is drawn.

The match of a dialect to a SQL grammar is in `highlight/dialect.go`. PostgreSQL,
CockroachDB, CrateDB and Redshift use the PostgreSQL grammar, MySQL, TiDB, MemSQL
and Vitess use the MySQL grammar, and SQL Server, Oracle and Cassandra use their
own. Every other dialect uses the generic SQL grammar. Before a connection,
PostgreSQL applies, as in psql.

On 2026-11-02, on transit v0.7.0, more dialects got a grammar of their own:
SQLite for sqlite3, libsql and rqlite, DuckDB for duckdb and gizmosql (gizmosql
went with its driver on 2026-11-05, see W27), ClickHouse, Trino for trino,
presto and athena, Neo4j (Cypher), SurrealDB and YDB. `TestCapture` checks each,
with a Cypher statement for Neo4j. W32 has the size of each grammar.

The cost is in the binary. The grammars add about 23 MB to the default build,
and 15 MB of that is the PostgreSQL grammar. A maintainer can choose to give
PostgreSQL the generic grammar, which is 2.7 MB, and to keep the PostgreSQL
grammar for the completer.

Update, 2026-11-02, on transit v0.7.0: xo wrote the PostgreSQL grammar again,
and it is 1.3 MiB. All the grammars are 16.1 MiB, and the Neo4j grammar is the
largest, at 4.2 MiB. W32 has the size of each.

What is left: the highlighter parses the text a second time, because the input
and the highlighter keep a tree each (W36 wants one shared tree). The statements
of MySQL, SQL Server and Oracle stored programs split at each `;`, because the
input does not turn on `BeginEndBlocks` yet, and so each part is highlighted
alone.

Done on 2026-11-02 at the maintainer's request: `\p` prints the query buffer in
color, and `\sv` and `\sf` print the definition in color, as before the move to
transit. `Highlighter.Text` writes the colors as escape sequences of the
terminal. It parses the text with a tree of its own, so the tree of the line
editor stays. The text is in color only when the input is highlighted, the
output is the terminal, and `\o` is not set.

## W59. Record the terminal sessions again: Done

Done on 2026-10-11 at the maintainer's request, after the CI job "Terminal
sessions" failed on `4a11b57` on Ubuntu and macOS. All nine sessions of
`testdata/cli` held the output of the old line editor and its highlighting, so
each failed on the first line (rline writes `\e[m` before the banner, and draws
the prompt in green). They are recorded again, and the diff was read: no color
of highlighting, the prompt row by row as rline redraws it, and `describe` with
the output of `metacmd/describe`. The session `line-editing` could never end,
because the old script pressed Enter on an open entry and Ctrl-U to throw it
away, which rline keeps as rows, so `\q` was typed into the entry and the
session ran to its limit of 30 seconds. It now types a finished statement,
corrects it with Backspace, goes to the start of the line with Ctrl-A, adds a
statement there, and Enter runs both, in 2.8 seconds.


## W60. Make the two SQLite drivers and MySQL print the same

Source: requested on 2026-10-11. usql compared go-sqlite3 (`sqlite3`),
modernc.org/sqlite (`moderncsqlite`) and MySQL 26.7 on one set of values:
integers up to the largest int64, reals, decimals, text with accents and a tab,
blobs, NULLs, timestamps with and without an offset, dates and booleans, under
UTC and under America/Los_Angeles.

Same in both SQLite drivers: every integer, real, text, blob, NULL and timestamp,
the declared types, the arithmetic, and the aggregates. What differed:

- The text of an error: `integer overflow` from go-sqlite3 and `SQL logic error:
  integer overflow (1)` from modernc. Fixed in usql: the modernc driver takes off the
  name of the code and the number, so a syntax error and an overflow read the same.
- A column declared BOOLEAN prints `true` and `false` with go-sqlite3 and `1` and
  `0` with modernc, and MySQL prints `1` and `0`. Not changed: the drivers decide it.
- A DATE of `2026-02-29` prints as `0001-01-01T00:00:00Z` with go-sqlite3, which
  turns a value that does not parse into the zero time without a word, and as the
  text with modernc. Not changed.
- Time zones: both SQLite drivers printed UTC (`...Z`) and MySQL printed the
  local zone, because the MySQL family has the default `loc=Local`. dburl v0.53.0
  writes `_loc=auto` for `sqlite3` and `_timezone=Local` for `moderncsqlite`, and
  usql takes it. Both drivers now print the local zone, and the Open hook of
  moderncsqlite is gone. Replaced on 2026-11-30: dburl v0.59.2 removes both
  defaults (its D79), and both drivers read each value as SQLite stores it.

MySQL and SQLite also differ, and this is the database and not the driver: a
DECIMAL keeps its scale (`-5.00`, and left aligned as text) where SQLite stores
`-5` as a number, `1.0` is a decimal in MySQL and an integer in SQLite, a JSON
column is written with spaces, and `1/2` is `0.5000` in MySQL and `0` in SQLite.
A DATE prints as a timestamp at midnight (`2026-10-10T00:00:00Z`) in all three,
where psql prints `2026-10-10`: tblfmt or the driver formats it, and the goal
is that a date column prints as a date.

Decided on 2026-11-29. This item holds three changes to how a date and a
time print. Each is the default on every database where it applies, and none
waits for a mode:

1. A DATE column prints as a bare date, such as `2026-11-29`.
2. A timestamp prints with no `T` and no `Z`, such as `2026-11-29 14:48:35`,
   as psql prints it. This moved here from W62.
3. A timestamptz prints in the time zone of the session, with its offset, as
   psql prints it. This moved here from W62. W62 records how pgx and libpq
   differ for it today.

usql cannot tell a date from a timestamp by the Go value, because a driver
gives a `time.Time` for both. usql asked dbmeta for a fact that gives the
kind of a column: a date, a time, or a timestamp, each with or without a
time zone.

Done on 2026-11-30, for the three changes. dbmeta v0.52.0 gives the kind of
a column from the name of its type (`Dialect.TimeKind`, dbmeta's D309), for
PostgreSQL, CockroachDB, CrateDB, the MySQL family, SQL Server, Oracle,
SQLite and DuckDB. usql holds no list of type names. tblfmt has no hook that
formats a value by its column, so usql does the work before tblfmt sees the
value. The rows of a query scan a date or a time of a column that has a kind
into a `*any`, and put the text in the form of psql in its place
(`handler/timefmt.go`). A destination that the driver chose itself stays,
such as the time of day of PostgreSQL. `\gset` and `\gexec` write the same
text.

- `\pset time` is unset by default. A Go layout in it prints every date and
  time with that layout, as before.
- A fraction of a second keeps each digit of the value, with no zeros at its
  end. PostgreSQL holds 6 digits, and SQL Server, Oracle and DuckDB can hold
  more, which usql does not cut. The maintainer decided on 2026-11-30 to keep
  up to 9 digits, where psql stops at 6, so that SQL Server, Oracle and
  DuckDB keep their digits.
- A timestamp with a time zone prints in the zone of `\pset timezone`. When
  that is not set, it prints in the zone that the driver gives the value.
  dbmeta has no fact for the zone of the session. lib/pq gives the zone of
  the session, pgx gave the zone of the machine, and the DuckDB driver
  gives UTC.
- `\pset timezone` moves only a column that dbmeta gives the kind timestamp
  with a time zone. dbmeta gives no SQLite type a time zone, so a TIMESTAMP
  of SQLite no longer moves.
- Fixed on 2026-11-30 with dburl v0.59.2. With the `sqlite3` driver, dburl's
  `_loc=auto` made go-sqlite3 read a date or a timestamp with no offset as
  UTC and move it to the zone of the machine. West of UTC, a DATE printed
  the day before. moderncsqlite, with `_timezone=Local`, read the same value
  as local time and kept it, so the two drivers disagreed. The maintainer
  decided on 2026-11-30 to remove both defaults (dburl's D79, which
  replaces D67). Both SQLite drivers now read each value as SQLite stores
  it, as the `sqlite3` command line prints it. A URL that names `_loc=auto`
  or `_timezone=Local` still gets it.

A column of a type that dbmeta gives no kind, and the data of `\chart`,
still print in RFC 3339.

Decided on 2026-11-30: the pgx driver reads the `TimeZone` of the server,
and usql prints a timestamp with a time zone in that zone, as psql does.
`\pset timezone` still wins.

Done on 2026-11-30. The driver hook `SessionZone` returns the name of the
time zone of a connection. The server of PostgreSQL sends its `TimeZone`
when the connection starts, and again after each `SET TIME ZONE`, and pgx
keeps it. usql reads the zone on the connection of the session after each
query, so it follows `SET TIME ZONE` and `SET LOCAL TIME ZONE`
(`drivers/zone.go`). lib/pq needs no hook, and usql holds no SQL for it.

- Go reads a name of the IANA database, such as `Asia/Kolkata`. usql reads
  a POSIX zone with no daylight saving time, such as `<+07>-07` for `SET
  TIME ZONE 7`, or `UTC+3`. A POSIX offset is west of UTC, so `UTC+3`
  prints `-03`.
- A zone that neither reads, such as a POSIX zone with a rule for daylight
  saving time, leaves the value in the zone of the machine, with no error.
- `\gset` and `\gexec` move a timestamp with a time zone to the same zone
  as the table, the zone of `\pset timezone` included. They did not move it
  before. When `\pset time` gives a layout, they still do not move it.

On PostgreSQL 18, with the machine in America/Los_Angeles, pgx, lib/pq and
psql 18.7 print the same text after `SET TIME ZONE 'Asia/Kolkata'`, `SET
TIME ZONE 7`, `SET TIME ZONE 'UTC+3'` and a `SET LOCAL TIME ZONE` in a
transaction. `select timestamptz '2026-10-10 12:34:56+00'` prints
`2026-10-10 18:04:56+05:30` after the first.


## W61. Move the settings of usql from \set to \uset: Done

Done on 2026-10-11 at the maintainer's request. psql keeps its own settings and
its script variables in one place, and usql diverges from it: the settings that
usql adds (echo_hidden, editor, on_error_stop, pager, prompt1, prompt2, quiet,
show_host_information, sslmode, syntax_hl, syntax_hl_format,
syntax_hl_override_bg, syntax_hl_style and term_graphics) belong to `\uset`, and
`\set` is for scripts.

The names are lower case, as the names of `\pset` are and as the maintainer
asked, and they are not the names of environment variables, which are upper
case.

The name: the maintainer asked whether to name it `\uset` or `\eset`, then also
named `\env` and `\config`. Gemini 3.1 Pro and DeepSeek V4 Pro both chose
`\uset`: it follows `\pset` (print) and `\cset` (connection), it matches the
flag `--uset`, and `\eset` and `\env` read like `\setenv`, which sets operating
system environment variables. `\config` breaks the pattern and fills `\c<Tab>`
with a second command. The models split on one point: Gemini advised against
toggling a boolean when only the name is given, as `\pset` does. usql shows the
setting, and does not toggle it, which a maintainer can change.

How it works: `\uset` with no arguments prints the settings as a table of names
and values, as `\pset` does. `\uset NAME` shows one, and `\uset NAME VALUE` sets it
and says `NAME is VALUE`. The arguments follow the rules of every meta command: quotes,
`:name` interpolation and backticks. `\set` and `\unset` refuse the name of a
setting and say to use `\uset`. `env.Variables` keeps the settings apart from the
script variables, and `env.Setting` reads them. The command line has `--uset`, and
`-q` is `--uset quiet=on`. The completer completes the names and the values, `\?
variables` lists the settings apart, and the README, the samples and the contrib
scripts follow. A session of `testdata/cli` records `\uset`.

What a setting is not: it is not a variable, so `:pager` no longer interpolates.
`ROW_COUNT` stays a script variable, because usql sets it for scripts.

## W62. A compatibility mode for the output of psql and of the old usql: Dropped

Dropped on 2026-11-29. The maintainer decided that usql has no compatibility
mode. An output style of psql becomes the default of usql only where the
maintainer approves it:

- Approved: a timestamp prints with no `T` and no `Z`, and a timestamptz
  prints in the time zone of the session with its offset, as psql prints
  them. Both moved to W60, which holds all three changes to dates and times.
- Not approved: a bool as `t` and `f`, and `ERROR:` before an error of the
  database. usql keeps `true` and `false`, and `error:`.

The text below is from before the item was dropped.

Source: requested on 2026-10-22, from the comparison of W63. When the overhaul
of the input (rline, transit) is done, a setting of `\uset` turns on a strict
compatibility mode, so that usql prints as psql does, or as the usql before this
release did. The default stays as it is.

What the mode changes, from the comparison with psql 18.6:

- A bool prints as `t` and `f`, as psql prints it. usql prints `true` and
  `false`, and keeps that by default.
- A date prints as `2012-10-28`. usql prints `2012-10-28T00:00:00Z`.
- A timestamp prints as `2012-10-28 10:00:00`, and a year before 1 AD as
  `4713-01-01 BC`. usql prints RFC 3339 and a negative year, such as
  `-4712-01-01T00:00:00Z`.
- A timestamptz prints in the `TimeZone` of the session, as psql does. With pgx,
  usql converts it to the zone of the machine, such as `+07:00`. With libpq it
  stays in the zone of the session, so the two drivers differ today. For an old
  date, the zone has an offset with seconds, such as `+07:07:12`, and RFC 3339
  drops the seconds of the offset.

The mode never changes the alignment. psql counts each code point alone, so
its columns break on an emoji, and usql keeps its own alignment in the mode.

CSV does not change in the mode. usql quotes every field that holds a space,
and psql quotes a field only when it must. Both are valid CSV, and CSV is read by
a program and not by a person, so the maintainer keeps the quoting of Go.

## W63. Print every PostgreSQL type as psql prints it: Done

Status: done, closed on 2026-11-29. Every open point below is fixed, except
xid8 through lib/pq:

- numeric and money align to the right, because dbmeta v0.18.0 says how each
  type aligns (its D245).
- tblfmt v0.21.0 to v0.24.0 and rline v0.14.0 fix the rest. A control
  character prints as an escape and is not dropped. bytea prints as `\x` and
  hex. The last column has no padding, a tab becomes spaces, and a character
  of zero width prints as it is. BEL and DEL print as `\x07` and `\x7F`, with
  the hexadecimal digits in upper case. rline's item 42 is no longer in its
  backlog, and rline writes the output as it is when it does not go to a
  terminal.

On 2026-11-29 a build of usql printed U+0001, BEL, DEL, a tab, U+200D and the
last column from SQLite to a pipe as psql does. lib/pq still gives an xid8 column no database type name, so libpq
aligns it to the left. That point moved to "Known gaps" in
[RELEASE.md](RELEASE.md).

The text below is from before the item closed.

Source: requested on 2026-10-22. `internal/cmd/pgcompare` runs values of every
built-in type of PostgreSQL through psql and through usql with pgx and libpq,
and compares the aligned, unaligned and CSV output. CONTRIBUTING.md says how to
run it.

Fixed on 2026-10-22, in `drivers/pgwire/pgshared`, which both drivers use:

- float4 scans into a float32. pgx read it as a float64, which printed with the
  digits of a float64, such as `4.25285925287433e+37` for `4.2528593e+37`.
- oid, xid and cid scan into a uint32, and xid8 into a uint64, so that libpq
  aligns them to the right.
- time and timetz print as psql prints them with libpq too. lib/pq reads them as
  a time.Time, which printed as `0000-01-01T06:35:11Z`.

Open:

- numeric and money align to the left, and psql aligns them to the right. Their
  text holds more digits than a Go number, so usql cannot scan them into one.
  The tblfmt session was asked on 2026-10-22 for a type of tblfmt that is text,
  aligned to the right, and a string in JSON. When tblfmt releases it,
  `pgshared.Dest` scans NUMERIC, MONEY and 790 (the OID that pgx gives for
  money) into it.
- usql drops the control characters U+0000 to U+0006 and U+000E to U+001A from
  every value that it prints, in every format, also to a pipe. `-o FILE` keeps
  them. rline drops them in `term.appendBuf`, because usql writes its output
  through the line editor. With color off, as on a pipe, rline's
  `term.appendEsc` also drops an SGR escape sequence whole, so `a\x1b[31mb`
  prints as `ab`. It is a loss of data. The rule comes from isocline, and rline
  keeps it on purpose (rline's D4). rline records it as its item 42, and a
  maintainer decides the fix. usql does not work around it in the meantime.
- bytea prints as raw bytes with both drivers. Pull request 596 fixes it with a
  `sql.Null` of a named type that prints in the hex format of psql.
- lib/pq names an xid8 column with the empty string, so libpq cannot find it,
  and it stays aligned to the left.
- The aligned table. A maintainer decides each of these:
  - usql pads the last column with a space where psql does not (tblfmt's D28).
  - usql escapes a character of zero width, such as U+200D, U+200B, U+FEFF and
    U+202E, as `\u200d`. psql prints it as it is. An emoji that joins people
    with U+200D then shows its escapes.
  - usql writes BEL as `\a` and DEL as `\u007f`, where psql writes `\x07` and
    `\x7F`. psql writes the hexadecimal digits of an escape in upper case, such
    as `\x1B` and `\u009B`, and usql in lower case.
  - psql expands a tab in a cell to the next multiple of eight columns. usql
    writes the tab, and tblfmt counts the columns to the next tab stop, so the
    table is aligned in a terminal. It is not aligned where a tab has another
    width, such as in Markdown.
- Fixed on 2026-10-28 by tblfmt v0.19.2, which usql takes: tblfmt measured a
  cell by code point, so an emoji broke the column. `👍🏽` (U+1F44D U+1F3FD)
  counted as 4 and a terminal draws it as 2. tblfmt now measures by grapheme
  cluster, and counts a narrow base with U+FE0F, such as `❤️` and `1️⃣`, as 2
  (tblfmt's D39 and D41). psql has the same fault, and the maintainer wants the
  alignment right and not as psql has it. The width that a terminal draws
  differs between terminals: Ghostty, kitty, WezTerm and iTerm2 draw a cluster
  as one, and xterm and some tmux setups count each code point.
- pg_ndistinct, pg_dependencies, pg_mcv_list, the pg_brin types and gtsvector
  are not compared, because PostgreSQL takes no literal of them.
- JSON is not compared, because psql has no JSON output.

## W64. Page all output through usql's own pager: Done

Status: done on 2026-11-29. The point that was open at the end of this item
is fixed. When the shell cannot run the pager command, usql writes the output
of the entry to the terminal and reports the error of the pager once. The
shell exits with 127 when it does not find the command and with 126 when the
command is not executable, and `pager/pager.go` reads both. Before, the
output was lost.

The text below is from before the item closed.

Source: requested on 2026-10-28 and 2026-10-29. The pager did not work. tblfmt
started it with `exec.Command(pagerCmd)`, so `PAGER="less -S"` failed. Its
output went through the line editor and not to the terminal, so less acted like
cat. Only the aligned and unaligned formats paged, and the decision used one
batch of rows. `\?` and `\drivers` paged with a helper of their own that
ignored `\pset pager off` and the size of the terminal. Gemini Pro and DeepSeek
Pro both said that paging does not belong in tblfmt, and the maintainer chose a
package of usql.

Done in usql on 2026-10-29: the package `pager`, and every entry writes through
`Handler.Stdout`. RELEASE.md lists what changed. tblfmt v0.20.0 removed its
pager on 2026-10-29 (tblfmt's D42), and usql takes it.

Done on 2026-10-30 in usql, on rline v0.2.0: the pager runs inside
`Session.Release`, usql measures the terminal with `Session.Size`, and usql no
longer imports x/term. Ctrl-C in the pager and during a query no longer ends
usql, because rline watches the signals only while the terminal is in raw
mode (rline's D48).

Open:

- When the shell cannot find the pager, the output of that entry is lost, and
  usql prints the error of the shell and the exit status. When the shell itself
  does not start, the output goes to the terminal.

## W65. Keep a stored program in one statement: Done

Source: the transit session, on 2026-11-01, while it wrote the SQLite grammar.
usql splits the input at each `;`, and it does not know that the `BEGIN ...
END` body of a stored program contains them. It sends each piece to the server
as a statement of its own, so a stored program cannot be created through usql.
Checked with `feed.Parser` on transit v0.6.0. Each of these splits into three
statements:

- `CREATE TRIGGER ... BEGIN ... END` on SQLite
- `CREATE PROCEDURE p() BEGIN ... END` on MySQL
- `CREATE PROCEDURE p AS BEGIN ... END` on SQL Server
- `CREATE OR REPLACE PROCEDURE p AS BEGIN ... END` on Oracle

The usql grammar of transit has the option `BeginEndBlocks` (transit's D112),
which keeps each of these in one statement. It leaves `BEGIN; ...; END;`, a
transaction, split. usql never turns it on. W58 records the same split for
highlighting.

The maintainer decided on 2026-11-01 that dbmeta records which dialects have
such bodies, as `Info.Batches` records the batches of CQL. usql then sets
`BeginEndBlocks` from it, as it sets `Batches`. usql keeps no list of dialects.
The request went to dbmeta on 2026-11-01.

Progress on 2026-11-01. dbmeta built the field `Syntax.BeginEndBlocks` (its
D249), and held each model to a live server. It is not released. The field is
true for sqlite3, libsql, rqlite, mysql, mariadb, memsql, vitess, sqlserver,
oracle, postgres (`BEGIN ATOMIC`, from release 14), cockroachdb, firebird,
exasol, hdb and trino. It is also true for bigquery, snowflake and databricks,
from their documentation only. tidb is false, because it refuses `CREATE
PROCEDURE`.

On transit v0.6.0 with `BeginEndBlocks` on, these each split as they must:

- PostgreSQL: a trigger with no `BEGIN`, `BEGIN ATOMIC` with `CASE ... END`
  inside, a dollar-quoted body, `RETURN` with no body, and a transaction
- MySQL: a trigger of one statement, `END IF`, `END WHILE` and `END CASE`,
  a nested `BEGIN ... END`, `RETURN` with no body, and `end;` in a string
- SQL Server: a trigger, a procedure with no `BEGIN`, and `BEGIN TRY` with
  `BEGIN CATCH`
- SQLite: a trigger with `CASE ... END`, and a transaction after a view

Done on 2026-11-01 on dbmeta v0.22.0. `feed.Language` sets `BeginEndBlocks`
from `Syntax.BeginEndBlocks`. `TestLanguageBeginEndBlocks` in `drivers` parses
a stored program with `drivers.Language` for each dialect above, and checks
that a transaction and the dialects without such bodies still split. A
`CREATE TRIGGER` with two inserts in its body was created through usql on
SQLite and fired both. Before, SQLite refused it with "incomplete input".

Open:

- An Oracle anonymous block, `BEGIN ... END` or `DECLARE ... BEGIN ... END` with
  no `CREATE`, still splits with `BeginEndBlocks`. It is question 103 in
  transit's docs/PLAN.md, and needs a separate option. The maintainer decided it
  on 2026-11-01 (transit's D128). The usql grammar gets the option
  `AnonymousBlocks`, for Oracle only. With it, a statement that starts with
  `BEGIN` or `DECLARE` ends at the `;` after its last `END`, or at a line that
  holds only `/`. usql takes it from a flag of dbmeta, as it takes
  `BeginEndBlocks`. The flag was asked of dbmeta on 2026-11-01. Both wait on
  their releases.
- Firebird's `EXECUTE BLOCK ... AS ... BEGIN ... END` and SAP HANA's `DO BEGIN
  ... END` still split, although `CREATE PROCEDURE` stays whole on both. dbmeta
  measured both forms on live servers. The request went to transit on
  2026-11-01: `BeginEndBlocks` treats both openers as it treats `CREATE ...
  PROCEDURE`. dbmeta already sets `BeginEndBlocks` for both dialects.
- Progress on 2026-11-02. transit built both fixes, and will release them after
  its ClickHouse and Trino grammars. `AnonymousBlocks` is transit's D128 and
  D131, and the openers `EXECUTE BLOCK` and `DO BEGIN` are its D130. dbmeta adds
  `Syntax.AnonymousBlocks`, true for Oracle only. Then `feed.Language` passes
  it, and `TestLanguageBeginEndBlocks` gains the three forms. dbmeta v0.24.0 has
  the field, measured on Oracle 19c, and usql takes it. Done on 2026-11-02 on
  transit v0.7.0: `feed.Language` passes `AnonymousBlocks`, and
  `TestLanguageBeginEndBlocks` checks an Oracle block with `BEGIN` and with
  `DECLARE`, Firebird's `EXECUTE BLOCK`, SAP HANA's `DO BEGIN` and Trino's `WITH
  FUNCTION`, and that SQL Server's `DECLARE @x int;` stays a statement of its
  own. On Oracle 26ai a block and the select after it ran.
- On Oracle, a line with only `/` after a block or a statement starts the next
  statement, so usql sends `/` and the statement after it, and Oracle answers
  ORA-00900. `CREATE PROCEDURE ... END;` and `/` does the same. The maintainer
  decided it on 2026-11-02 (transit's D135): with `AnonymousBlocks`, a `/` line
  after a statement that ended with `;` is a node of its own that feed drops,
  and a `/` line after a statement with no `;` ends it, outside its text. It
  waits for the release of transit. Then feed drops the node, and the test gains
  the `/` cases. Done on 2026-11-04 on transit v0.7.1: a statement whose last
  child is the node `slash` is terminated, and its text stops before the `/`. A
  `slash` between statements is skipped. Inside parentheses, a `/` line stays in
  the statement (transit's D136). `TestLanguageOracleSlash` and
  `TestSourceMatchesParse` check it, and on Oracle 26ai a `DECLARE` block, a
  `BEGIN` block and a select with no `;`, each ended by `/`, ran. Reversed on
  2026-11-04: the maintainer decided that usql works like psql, not like the
  client of each database, so a line with only `/` is statement text again
  (transit's D138, which replaces D135 and D136). Inside a package, or in the
  declarations of a unit before its `BEGIN`, a script writes each `;` as `\;`,
  as in psql, and usql keeps the `;` after `END name;`. Done on 2026-11-04 on
  transit v0.7.2: feed has no slash handling, `TestLanguageOracleSlash` checks
  that a `/` line stays in the text, and `TestOracleEscapedUnits` checks the
  units of dbmeta's `oracle-hr.sql` and a trigger that uses `:new`.
- On ClickHouse, a `$tag$ ... $tag$` or `$$ ... $$` string can hold a `;`. Done
  on 2026-11-02 on dbmeta v0.24.0, which sets `DollarQuotes` (its D251).
  `TestLanguageClickHouse` covers both forms.

## W66. Drivers say themselves that the server refused the credential: Done

Done on 2026-11-02. Each point under Open below is done, and no driver of usql
has a hook for a wrong password.

Update, 2026-11-05: Oracle, Cassandra and ODBC have no package under `drivers`
now (W52). The tests named below that check the prompt, and the one of
Avatica, are in `drivers/refused_test.go`.

Source: requested on 2026-11-02. usql prompts for a password when the server
refuses the credential, and `drivers.IsPasswordErr` decides it. A dbimp driver
matches `dbimp.ErrAuthentication`. Three drivers that xo keeps outside dbimp
need a hook in usql each:

- Oracle: usql uses sijms/go-ora and looks for the text "empty password", so
  a wrong password gives no prompt.
- Cassandra: usql looks for the text "password are incorrect".
- ODBC: usql reads the SQLSTATE of each record for class 28.

Gemini Pro and DeepSeek were asked. Gemini Pro proposed a method on the error,
and DeepSeek a sentinel error shared by every driver. The maintainer chose the
method on 2026-11-02. An error of a driver has the method
`AuthenticationRefused() bool`, which is true when the server refused the
credential and false for a refusal for lack of a permission. usql declares the
interface, and a driver does not import usql or dbimp.

usql asks each error of the tree of the error, and not only the first one that
has the method, as `errors.As` would. An error that returns false can come
before one that returns true, such as the first record of an ODBC diagnostic.

Done in usql on 2026-11-02: `drivers.IsPasswordErr` asks the method, and
`TestIsPasswordErrMethod` covers it. The requests went to the sessions of dbimp,
oracle and odbc on 2026-11-02. No cassandra session was running, so the
maintainer held that request.

Open:

- xo/oracle: the method on its errors. Staged in xo/oracle on 2026-11-02 and not
  released: `*ServerError` is true for ORA-01017 and ORA-01005, and false for
  ORA-01031, ORA-01045, ORA-28000, ORA-28001 and ORA-28041. The server answers
  an empty password with ORA-01005, tested live on 26ai, 18c and 11g, so the
  driver has no check of its own. The driver raises ORA-28041 itself when it
  cannot read the logon data of the server, where a new password does not help.
  On 2026-11-02, at the maintainer's request, usql moved from sijms/go-ora to
  xo/oracle, at a version with no release, and dropped the hooks `Err` and
  `ForceParams` of the oracle driver. The output of every error checked on
  Oracle 26ai was the same without `Err`. On 2026-11-02 the maintainer also
  dropped the hook `IsPasswordErr`, so the driver registers with no hooks. Done
  on 2026-11-02 on xo/oracle v0.1.0, and moved to v0.1.1 for its fix of a call
  after a cancelled one, to v0.2.0 for its fix of a read of a LOB with an IS
  JSON check, and to v0.3.0, which reports the length of a column. Both have the
  method and an `Error()` with no position line. `drivers/oracle/oracle_test.go`
  checks the prompt, and on Oracle 26ai usql prompted for the password of a URL
  that had none, and connected. dburl still names sijms/go-ora as the package
  and the URL of the driver, which the README table and the `See:` line follow.
  dburl staged the change on 2026-11-02 (its D69): the package and the URL name
  xo/oracle, and a new `GenOracle` passes the URL as written, with port 1521
  when it has none. It waited for a release of dburl, which waited for a tag of
  xo/oracle. dburl v0.55.0 has it, and usql took it on 2026-11-02: the README
  table and the `See:` line name xo/oracle. xo/oracle also staged an `Error()`
  that returns the message of the server alone, with no line " error occur at
  position: N" and no line feed at the end, on 2026-11-02. `ErrPos()` keeps the
  position. The first tag of xo/oracle had to be v0 or v1, or its path became
  `/v3`, because v3.0.0 and v3.0.1 are tags of sijms, whose go.mod declares
  `github.com/sijms/go-ora`. The first tag is v0.1.0, and usql is on v0.4.1 now.
- xo/cassandra: done on 2026-11-02 on xo/cassandra v0.2.0, whose module path is
  `github.com/xo/cassandra`. Its errors have the method, from gocql's
  `*RequestErrCredentials` or, when gocql loses the type while it creates the
  session, from the text "password are incorrect". usql registers the driver
  with no hooks, and `drivers/cassandra/cassandra_test.go` checks the prompt. On
  Cassandra 5.0.9, a URL with a user and no password failed with "Password must
  not be null" and gave no prompt, which the old hook missed too. xo/cassandra
  v0.2.1 counts it, and "authentication required (using" too. On Cassandra 5.0.9
  on 2026-11-02, usql prompted for a missing and for a wrong password, and
  connected with the right one. usql fills a missing password from
  `~/.usqlpass`, so a test of it sets `USQLPASS` to an empty file.
- xo/odbc: done on 2026-11-02. xo/odbc v0.2.0 has the method on `*Error` (its
  D025). It is true for class 28 in any record, and for state 08001 with libpq's
  text of a failed password, because psqlODBC sends a wrong password as 08001
  and never as 28P01. It is false for a locked or expired login that the native
  code tells apart. usql registers the driver with no hooks, and
  `drivers/odbc/odbc_test.go` checks the prompt.
- dbimp: done on 2026-11-02. dbimp v0.24.0 has the method on `dbimp.Error`,
  `*dbimp.StatusError` and the error of each driver (its D227), and usql no
  longer checks `dbimp.ErrAuthentication`.
- When each release is out, remove the hook of that driver in usql, and its
  check of text.

## W67. Run a session on one connection: Done

Source: requested on 2026-11-02, while Northwind was loaded into SQL Server for
the describe commands. `SET IDENTITY_INSERT ... ON` did not hold until the next
statement, so every insert with an identity value failed. The session ID stayed
the same, but go-mssqldb resets the state of a connection each time database/sql
takes it back into its pool. usql ran each statement on the pool, `*sql.DB`,
since its first version in 2017, so a `SET`, a temporary table or a variable of
the session held only by chance, and never on SQL Server.

Done on 2026-11-03. The handler takes one connection of the pool for the
session, `drivers.Session`, as psql runs a session on one connection. Each
statement, transaction and describe command runs on it, and `\i` shares it
with its transaction. Completion keeps the pool. pgx's `\conninfo` and
InfluxDB's version read the connection of the session through `drivers.Raw`.
When a driver says that the connection is bad, which it says only before a
statement runs, usql prints that the connection was lost and that the settings
of the session are gone, takes a new connection, and runs the statement once
more. `TestSession` checks one connection with no reset, against a fake driver
that resets, as go-mssqldb does.

Checked on 2026-11-03: Northwind's own script, with `SET identity_insert`
statements of their own, loaded all 3308 rows into SQL Server 2025. A
`#temp` table held across statements. On PostgreSQL 18, `SET search_path`
held, `\conninfo` showed the backend PID of the session, and after
`pg_terminate_backend` of the session's own backend, the next statement ran
on a new connection, with the notice.

## W68. Read a large statement in about the time of its size: Done

Source: requested on 2026-11-02. A file with an `INSERT` of 830 rows in one
statement, 158 KiB, made usql run out of memory at more than 4 GB in
`feed.statement`. `feed.Source` parsed the whole text again after each line it
read until the statement ended, and built every item each time. Adding each
line to the text also copied all of it. The cost of a statement grew with the
square of its size: 13 GB for a statement of 180 KB.

Done on 2026-11-03. `Source` parses again only after a line that can end an
item: a line with a `;` or a `\`, or the end of the input. Until transit's
D138, a line with only `/` was one too. It adds the lines to the text once before each parse. While the text
only grows, `Parser` parses only what was added, from its last tree, and it
builds only the first item, and only when it can be fed.
`TestSourceMatchesParse` checks that reading a line at a time feeds what one
parse of the whole text gives. `TestSourceLargeStatement` checks a statement
of 180 KB, which allocated 13143 MiB before and stays under 64 MiB. The
statement of 830 rows loaded into SQL Server at a peak of 87 MiB.

Open:

- A statement whose lines each end with `;` inside a body, such as a procedure
  of MySQL of 5000 lines, is still parsed after each line. It took 2 min 25 s
  before and takes 12 s. A body in dollar quotes is one token, and each parse
  reads it all: 2.3 s for 5000 lines.

## W69. Reconnect with part of the current connection

Source: GitHub 203, and the maintainer on 2026-11-04. psql's `\c dbname [user]
[host] [port]` keeps the fields of the current connection that are not given,
and `-reuse-previous` says whether it does. In usql, `\c northwind` says
"invalid database scheme", because `\c` takes one argument as a URL and two or
more as a driver and its DSN. The maintainer decided against copying psql's
form, and the design is open. Changing the fields of a URL is dburl's work (hard
rule 2). Discussion: https://github.com/xo/usql/discussions/598

Decided on 2026-11-29: `\c` takes a partial URL, such as `//otherhost` or
`/otherdb`. A new function of dburl merges it over the current URL. dburl
has proposed `Merge(base *URL, partial string) (*URL, error)`, which waits
for the approval of its maintainer.

## W70. A man page: Superseded by W34

Superseded on 2026-11-29. The maintainer merged this item into W34, which
holds the decision: the release generates the man page with ox's `metadoc`,
ships it in the archives, and commits nothing under `man/`.

The text below is from before the item was merged.

Source: pull request 521, and the maintainer on 2026-11-04. usql will ship a man
page, but not now. The page in the pull request was written by hand and already
lacks `-U` and `-M`. Generate it from the ox definitions of the flags in
`cmdline/cmdline.go` (W83), as `gen.go` generates the README tables. ox
v0.7.1, which usql requires, has `metadoc.ManPage` to write the page. Do not
commit a file under `man/` (hard rule 11).

## W71. Copy a large CSV file

Source: GitHub 322, and the maintainer on 2026-11-04. usql streams `\copy`, but
a CSV file read through the csvq driver is held in memory, 623 MB for a file of
55 MB. The maintainer decided against a CSV source inside `\copy` for now. The
way to read a large file is open. Discussion, with the batches of W29:
https://github.com/xo/usql/discussions/597

Decided on 2026-11-30: the maintainer accepted the proposal below, with both
forms, as for phase 2 of W77. The build waits for the fixes of dbmeta's
Loader that phase 2 needs. The proposal takes psql's form for a file on the
current connection:

    \copy TABLE [(cols)] FROM 'file'|STDIN|PROGRAM 'cmd' [WITH] (FORMAT csv, HEADER, DELIMITER 'c', NULL 's')

usql reads one record of the file at a time with `encoding/csv`, so a large
file is not held in memory. It binds one batch at a time through the Loader,
and each batch commits alone, as the maintainer decided. W77 holds the rest
of the proposal.

## W72. Move the statement classification to dbmeta: Done

Source: GitHub 540, and the maintainer on 2026-11-04. `drivers/qtype.go` decides
from the first words of a statement whether it returns rows, so an `INSERT`,
`UPDATE` or `DELETE` with `RETURNING`, and SQL Server's `OUTPUT`, print only
their command tag. dbmeta takes the classification over, per dialect, and looks
past the first words with its own lexer. A bare `SET` on Impala and Hive, which
lists the settings, is one of its cases (pull request 573). Asked of dbmeta on
2026-11-04. Then usql removes `qtype.go` and calls dbmeta.

Done on 2026-11-04 on dbmeta v0.31.0 (its D264). `drivers.Process` calls
`Dialect.Classify` with the whole statement, and `qtype.go` and the prefix
that `feed` built for it are gone. `RETURNING` printed its rows on
PostgreSQL and SQLite, and `OUTPUT` on SQL Server.

## W73. Show the current database in the prompt: Done

Source: GitHub 467. The prompt's `%/` comes from the URL, so it is empty on
SQL Server with `?database=`, and does not follow `USE`. usql reads the
current database after it connects and after a statement that starts with
`USE`. dbmeta was asked for a query of the current database on 2026-11-04.

Done on 2026-11-04 on dbmeta v0.31.0 (its D265). The handler reads
`CurrentDatabase` after an interactive connection and after a statement
whose tag is `USE`, and `%/` shows it after a `/`, as the path of a URL
gives it. A URL with a file path, as SQLite's, keeps the path. On SQL Server
the prompt went from empty to `/northwind`, and to `/master` after `USE
master`.

## W74. Open databases in Kubernetes through dbfwd: Done

Source: the maintainer. A URL such as `k+cnpg://pg.prod/app` opens a
database in Kubernetes. dbfwd finds the database and its credentials and runs
`kubectl port-forward`. dburl parses the scheme (hard rule 2), and dbfwd holds
the operators and the lookup.

Done on 2026-11-08 on dbfwd v0.1.1 and dburl v0.57.0. The handler calls
`dbfwd.Resolve` for a URL that `dbfwd.Handles`, and connects to the local URL
of the forward. It closes the forward on `\c`, `\Z` and at exit. The banner
and `\conninfo` name the forward, the prompt shows the host of the URL, `-W`
gives an error, a lost forward stops each statement with its reason, and `\c`
with no argument starts it again. `dbfwd.go` imports the `k8s` backend in
every build. Checked against PostgreSQL 18 in a kind cluster from dbrun.

Open:

- No build tag leaves the `k8s` backend out. The maintainer decided on
  2026-11-08 that it gets none. It adds about 273 KiB to a stripped build, and
  it needs nothing but the standard library and dburl.
- On macOS, Windows and the other BSDs, `kubectl` keeps running after usql is
  killed with `SIGKILL`. dbfwd v0.1.1 stops it with its parent only on Linux and
  FreeBSD (dbfwd's D17), because only they have `Pdeathsig`.

## W75. Renew an expiring credential of a forward

Source: dbfwd's D15. A later backend of dbfwd, such as AWS RDS with IAM
tokens, gives a credential that expires. `Forward.URL` returns a new one, and
must be called for each new connection. usql opens the pool once, from one
URL, which is enough for `k8s`, whose credential does not expire. Before
usql uses such a backend, it opens the pool with `sql.OpenDB` and a
`driver.Connector` whose `Connect` calls `Forward.URL`. The drivers whose
`Open` builds the pool themselves, such as pgx, need a way to do the same.

## W76. List the databases in Kubernetes: Done

Source: requested on 2026-11-08. A meta command lists the databases that dbfwd
can reach in a cluster, as the `\d` commands list, with the URL that `\c` opens.
dbfwd lists them (its D18), and builds the URL of a listing from the scope and
the options with `ListURL`, so that usql holds no parsing of the scope (hard
rule 2).

The maintainer decided the design on 2026-11-08, after dbfwd and the flagship
models:

- The name is `\k`, for Kubernetes only. A later backend of dbfwd gets a
  command of its own.
- `\k [-A | -n NAMESPACE] [--context NAME] [SCOPE]`. The scope is a k8s URL
  whose `k://` is optional, so `*`, `pg*.prod` and `cnpg://*` work, and only
  `*` is a wildcard. A bare `\k` lists the current namespace. `-A` with `-n`
  is an error, and dbfwd reports an option that disagrees with the scope.
- The columns are Namespace, Name, Type, Kind, Operator and URL, and `\k+`
  adds Roles, Ready, Databases and Credential before the URL. The title and
  the empty result name the context and the namespace. Skipped kinds go to
  stderr after the table.
- A listed URL carries `?context=` only when `\k` named a context.
- No completion of `\c` from a listing, until completion has the cache that
  https://github.com/xo/usql/discussions/599 proposes, because completion must
  be fast.

Done on 2026-11-08 on dbfwd v0.3.0. Checked against PostgreSQL 18 in a kind
cluster from dbrun.

## W77. Dump a database, and copy between connections

Decided on 2026-11-29: `\dump` and `--dump` take `-format sql|json|yaml`.

Source: requested on 2026-11-08. At first nothing was to be built until a
maintainer approved a design. Step 3 records the design that the maintainer
decided, and step 4 records what is built.

The maintainer asked for:

- `--dump`, with the short form `-D`, on the command line, which dumps the
  connected database as pg_dump does, but always as a usql script.
- `\dump [FILE]`, which writes everything needed to recreate the database,
  and fails for a database whose data cannot be dumped.
- A target dialect, as in `\dump -target duckdb mydatabase.sql`, which writes
  the schema and the data of the current database as DuckDB statements, and
  options such as `-schema-only` and `-data-only`.
- A rewritten `\copy` that copies data between two tables, on one connection
  or on two, and uses the same statements as the dump.
- All per-database knowledge in dbmeta: reading the schema, the CREATE and
  INSERT statements, quoting, literals, and where dumping is not possible.
- A comparison with pg_dump, mysqldump and the dump tools of other databases,
  and with schema migration tools, to choose what usql takes.

The steps, in order:

1. dbmeta proposes its side. Asked on 2026-11-08, and written the same day in
   dbmeta's `docs/DUMP.md`: a package `dbmeta/dump` that reads a snapshot of the
   schema and builds statements in pg_dump's three stages, a neutral type model,
   literals and INSERT builders for each target, and a statement of what each
   product can dump. It needed the maintainer to amend dbmeta's D5, D56 and
   D273, because dbmeta would build DDL and INSERT text.
2. The flagship models review the whole design. Done on 2026-11-08 with Astra,
   Gemini and DeepSeek. They agree that `\dump` writes text only, to a file or
   to stdout, and that loading into a live connection is the job of `\copy`.
   They also agree on multi-row INSERT with column names, `ON_ERROR_STOP` and
   `\restrict` in the script, failing on a type with no equivalent, and views
   and routines for the same family only. They differ on whether `tinyint(1)` is
   a boolean, on `--clean` in the first phase, and on whether `\copy` commits
   once or after each batch. Astra adds that SQLite cannot add a foreign key
   after the table exists, that a dropped collation changes comparisons, and
   that a dump checks everything before it writes, then write the file whole.
3. A maintainer decides the design. The maintainer decided dbmeta's side on
   2026-11-08, as dbmeta's D274: dbmeta builds statements and runs nothing, in a
   package `dump` of its root module. The first targets are PostgreSQL, SQLite,
   DuckDB and MySQL, then SQL Server and Oracle. There is no translation of SQL
   in dbmeta or usql: views, functions, procedures and triggers come out as the
   source's text, marked as not translated, and usql warns or stops when the
   target is another dialect. A type with no equivalent fails unless a flag
   allows a fallback. usql answered dbmeta on the fallbacks the same day: three
   levels, Exact, Lossy and Text, chosen for all columns or for one column, and
   a plan that reports every column's mapping before the first statement is
   written.

   The maintainer decided usql's side on 2026-11-08:

   - Three phases. Phase 1 is a dump to the same dialect, for PostgreSQL,
     SQLite, MySQL and DuckDB, with `-schema-only`, `-data-only`, filters for
     tables and schemas, and one read transaction where the database has a
     consistent snapshot. Phase 2 is the new `\copy`, on the same builders.
     Phase 3 is `-target` to another of the four. SQL Server, Oracle, `-clean`
     and faster bulk loading come later.
   - dbmeta knows the conventional idioms of schema design, such as MySQL's
     `TINYINT(1)` and `BIT(1)` for a boolean, and their idiomatic Go type, and
     translates them on export. The display of query results in usql does not
     change because of it, apart from cases decided before, such as recognizing
     a UUID.
   - `\copy` commits after each batch.
   - On the command line, the dump's filters are long options only, and hidden,
     because psql's output options already use `-t`, `-T` and `-N`. `-D` is
     free.
   - The maintainer asked that a schema can also be written in an intermediate
     format, as dbtpl writes YAML. dbmeta's snapshot of the schema is that
     format: its json names define it, it has a version, it holds the schema
     only and no plan, and its order is stable. usql proposed `\dump -format
     sql|json|yaml`, with `sql` as the default and the encoders in usql, and
     reading a file back as the source of a schema-only dump in phase 3.
     dbmeta's `docs/DUMP.md` holds the rules. usql's options for it wait for a
     maintainer.

W29, the SQL of `\copy` in dbmeta, and W71, a large CSV file, overlap with the
new `\copy`, and are decided with it.

4. Built on 2026-11-08, on dbmeta v0.37.0, which holds the `dump` package. The
   maintainer asked for the plumbing and the tests from the command line,
   because the meta command is not designed yet. There is no `\dump`.

   - The package `dump` of usql reads the schema with dbmeta, reads the rows
     a table at a time, and writes a usql script. The script starts with
     `\uset on_error_stop on` and a `\restrict` line, and ends with
     `\unrestrict`. Each statement has a comment with its name, its kind
     and its stage, as pg_dump writes. A statement that is not translated
     for another dialect is written as a comment, and usql warns.
   - `handler.Dump` reads in one transaction: read only and repeatable read
     where the driver takes it, and the open transaction when there is one.
   - `--dump` and `-D` on the command line write to standard output, or to
     the file of `-o`. A file is written to a temporary file in the same
     directory and renamed when the dump is complete, so a failed dump leaves
     the old file. The file can be read by its owner only. `--dump` runs no
     init.sql, and refuses `-c`, `-f` and `-1`.
   - The hidden long options are `--target`, `--schema-only`, `--data-only`,
     `--schema`, `--exclude-schema`, `--table`, `--exclude-table`,
     `--allow-lossy`, `--allow-text` and `--restrict-key`. No variable and no
     configuration file sets them. The names follow pg_dump. Step 6 kept
     them.
   - The tests are `TestDumpEmbedded`, `TestDump` and `TestDumpCLI`.
     CONTRIBUTING.md describes them. On 2026-11-08 they passed against
     postgres-17, mariadb-13.0 and mysql-26.7, with the comparison against
     pg_dump 18.6 and against the mysqldump of MariaDB 13.0.

   Reported to dbmeta on 2026-11-08, and worked around in the fixtures or
   the tests, each with a note that names the report:

   - A `time` of PostgreSQL reads as the year 0, and the loader refuses it.
   - The loader has no literal for NaN or an infinity in PostgreSQL.
   - The reader of PostgreSQL lists each sequence as skipped, and the dump
     writes it all the same, so usql prints a false warning.
   - A sequence is set to the largest value of the column that owns it, and
     a sequence that no column owns keeps its start value. pg_dump writes
     the last value of the sequence.
   - The reader of MySQL takes each database of the server as a schema, so a
     dump with no `--schema` reads every database that the user can see.
     dbmeta has no fact that says that a schema of a product is a database.
   - A view of MySQL keeps the name of its database, so a copy reads the
     tables of the source.
   - dburl gives MySQL `loc=Local`, the session is in the zone of the server,
     and the script sets no `time_zone`, so a `TIMESTAMP` moves when the two
     zones differ.
   - The check of json_valid on a JSON column of MariaDB comes back as a
     table constraint named after the column.
   - A unique index of SQLite is written as an unnamed `UNIQUE` inside
     CREATE TABLE, and the copy lists it in another place.
   - An array of PostgreSQL is written in its text form for DuckDB.
   - An index of a DuckDB VARCHAR is written for a MySQL TEXT with no key
     length, which MySQL refuses and MariaDB takes.
   - SQLite loses `AUTOINCREMENT` and the CHECK constraints of a table.
   - A check, such as SQLite's `PRAGMA foreign_key_check`, prints its rows,
     and the script does not stop on them. usql has no way in a script to
     stop when a query returns a row.

   Left for a maintainer: the names of the options, the meta command `\dump`,
   the format option of the snapshot, and phase 2, the new `\copy`.

5. Updated on 2026-11-09, on dbmeta v0.39.0. usql runs the statements of
   `Loader.SourceSession()` on the transaction of the dump before it reads
   the first table. MySQL sets the zone of the session to UTC with them.
   `TestDump` passed against postgres-18 with pg_dump 18, mysql-26.7 and
   mariadb-13.0 with its mysqldump.

   These findings are fixed, and their workarounds are gone:

   - The `time` of PostgreSQL, and NaN and the infinities. The fixture holds
     them again. NaN and the infinities are in the table `app.floats`, which
     a dump to SQLite leaves out, because SQLite cannot hold them.
   - The false warnings for the sequences of PostgreSQL.
   - A MySQL dump with no `--schema` reads the database of the connection
     only.
   - A view of MySQL no longer names its database.
   - The index of a DuckDB VARCHAR on MySQL.

   These are left, and were reported to dbmeta again on 2026-11-09:

   - A MySQL `TIMESTAMP` still moves when the client is not in UTC. The
     session is in UTC, but dburl gives the driver `loc=Local`, so the driver
     reads the clock of the session as local time, and the loader moves it
     to UTC. The test sets `time.Local` to UTC.
   - The check of json_valid on a JSON column of MariaDB is no longer a
     table constraint, but the copy has no check at all.

   The SQLite unique index, `AUTOINCREMENT` and checks, the arrays of
   PostgreSQL for DuckDB, the value of a sequence that no column owns, and a
   check that returns rows are still open in dbmeta's backlog.

6. Built on 2026-11-09: the meta command `\dump`, which the maintainer agreed
   to the same day. It answers the names of the options and the meta command,
   which step 4 left for a maintainer.

   - The options keep the names of pg_dump. They are one table, `dump.Flags`
     in `dump/flags.go`. `run.go` registers each one as a hidden `--NAME`,
     and `\dump` reads each one as `-NAME`, or `--NAME`. A new option in the
     table reaches both. `TestDumpHelpNamesEveryOption` fails when the help
     of `\dump` does not name an option of the table.
   - `\dump [OPTIONS] [FILE]` writes to the output, which `\o` can redirect,
     to a file, or to a command after `|`, as `\o` does. A lone `-` is the
     output. Its arguments are read as those of any meta command, so `:name`
     is expanded and a backtick runs.
   - A file goes through `dump.WriteFile`, which `--dump -o` uses too: it is
     written whole or not at all, and only its owner can read it.
   - A failed `\dump` reports the error, and the session goes on. Inside a
     transaction that `\begin` started, it reads in that transaction, so it
     includes the changes that are not committed yet.
   - `TestDumpCLI` checks that `\dump` writes the same script as `--dump`
     with the same options, to the output, to a file and to a command.

   Still left for a maintainer: the format option of the snapshot, and phase
   2, the new `\copy`.

7. Found on 2026-11-09, with the northwind fixture of dbrun:
   - The banner, `Connected with driver ...`, was the first line of
     `usql URL -D > dump.sql` at a shell, because usql wrote it whenever the
     input was a terminal, and the dump did not load. It is now written only
     when the input and the output are both a terminal, and never with `-c`,
     `-f` or `-D`, as psql writes its banner. `TestNoBannerInOutput` runs usql
     with a terminal as its input and a file as its output.
   - dbmeta v0.39.0 does not dump a partitioned table or a materialized view
     of PostgreSQL. It warns, and the partitions are dumped as plain tables.
     Reported to dbmeta the same day. The objects are in
     `drivers/testdata/dump/postgres-skipped.sql`, and the subtest `skipped
     by dbmeta` of `TestDump` fails when dbmeta dumps them.
   - Done on 2026-11-09 on dbmeta v0.40.0 (its D285), which dumps both. The
     objects moved into `postgres.sql`, and `postgres-skipped.sql` is gone.
     usql does not read the rows of a partition, because a query of its
     parent returns them. Without that check, each row of a partition was
     written twice, and the copy did not load. A dump of northwind now has no
     warning, but it does not load either: dbmeta does not dump the domains,
     composite types and extensions of PostgreSQL yet, and does not warn about
     them. dbmeta started on them the same day.
   - Done on 2026-11-09 on dbmeta v0.41.1 (its D286), which dumps the three.
     v0.41.0 also wrote `COMMENT ON EXTENSION` for the extensions of DuckDB,
     which DuckDB does not parse, and `TestDumpEmbedded` failed. Reported to
     dbmeta, and v0.41.1 fixed it the same day. `postgres.sql` holds the
     extension `citext`, a domain with a check, and a composite type, each
     used by a column of `app.contacts`. A dump of northwind loads into an
     empty database with no error, and the copy has the rows of the source.
     dbmeta still leaves out the objects that RELEASE.md lists under "Known
     gaps", and warns only about a foreign table, so `knownSkipped` cannot
     track the others.
8. Found on 2026-11-09, with the northwind fixture of dbrun on SQL Server 2025:
   - The error of the dump was only `sqlserver: value does not fit its type`.
     The SQL Server driver of usql cut each message that did not come from
     the server at its last `sqlserver:`, and dbmeta's message names the
     target there. The driver now keeps the whole message, which names the
     table, the column and the row. `TestErrorMessage` of
     `drivers/sqlserver` checks it.
   - dbmeta v0.41.1 reads a `geography` value as text, and refuses it for the
     NUL that its binary form holds. The dump of `hr.departments` stops.
   - dbmeta v0.41.1 skips the system-versioned table `hr.prices`, with a
     warning, and dumps its history table `hr.prices_history` as a plain
     table. Both reported to dbmeta the same day. With `hr.departments` left
     out, the dump finishes.
   - Loaded into an empty database on SQL Server 2025, the dump showed two
     faults of usql. usql did not write the `SET IDENTITY_INSERT` statements
     that dbmeta's `Loader.Prologue` and `Loader.Epilogue` give, so each
     table with an identity column lost its rows, and its foreign keys
     failed. usql now writes them around the rows of the table. The text of
     four views ended in a comment, such as `--ORDER BY City;`, and the
     semicolon that usql added was part of the comment, so the next
     statement joined the batch of the view. `terminate` now puts the
     semicolon on a line of its own after a line comment. `TestTerminate`
     checks it.
   - The faults of dbmeta that the load showed: the alias type `hr.email`
     and the table type `hr.code_list` are not dumped, with no warning, and
     the column `hr.staff.email` is written with the type `email`, which
     loses its schema. Reported to dbmeta the same day. Every other table of
     the copy has the rows of the source.
   - A dump of Oracle refused with `reading types of oracle: no type
     functions`, because dbmeta has dump types for DuckDB, MySQL,
     PostgreSQL, SQLite and SQL Server only. The refusal now names each
     dialect that dbmeta's `Support` can dump. `TestNotSupported` checks it.
     Asked dbmeta the same day whether a dump of Oracle is planned.
   - dbmeta v0.42.0, the same day, dumps the `geography` column, the
     system-versioned table, and both user types of SQL Server, and it dumps
     Oracle. The dump of northwind on SQL Server needs no excluded table, and
     warns only about the partition scheme of `hr.events`. It is not yet
     loaded into an empty database, because the container belongs to another
     owner. On Oracle 21c, the dump of northwind loaded into the server after
     its schemas were dropped, and each of the 17 tables has the rows of the
     source. Two faults remain. The dump writes the user `OPS$ORACLE` of the
     Oracle image, which the load refuses, reported to dbmeta. The package
     `HR.PAYROLL` loads invalid, because transit splits a package at its
     first semicolon. transit's D138 point 5 decides this: the grammar does
     not learn a package, and a script escapes each `;` inside it as `\;`.
     The functions, procedures and triggers of the dump loaded valid. PLAN.md
     holds the open question. `TestNotSupported` now picks a dialect that
     dbmeta cannot dump, since Oracle can be.
   - dbmeta v0.42.1, on 2026-11-10, leaves out of an Oracle dump each user
     that owns no object. The same round trip on Oracle 21c writes no
     `OPS$ORACLE`, and each of the 17 tables has the rows of the source. The
     package `HR.PAYROLL` is the only object that is invalid. The northwind
     fixture does not load on SQL Server 2022, because it uses the `json`
     type of SQL Server 2025, so a load of the SQL Server dump still waits
     for a container of SQL Server 2025.
   - The maintainer answered the question of the package on 2026-11-10.
     transit's grammar reads a package spec, a package body and a type body
     whole (its D144), and the dump escapes nothing. transit v0.7.7 broke a
     spec that escapes `;` as `\;`, and v0.7.8 fixed it. With v0.7.7, the
     dump of northwind on Oracle 21c loaded with no error, and no object was
     invalid.

9. dbmeta v0.48.0 and v0.49.0 dump ClickHouse, Spanner, SAP HANA, Firebird,
   Exasol, Vertica, Databend, Avatica and Cassandra. dbmeta v0.50.0, on
   2026-11-11, reads a dump from Trino, Presto, Athena, Hive, Impala,
   Elasticsearch, OpenSearch, Solr, Druid, Drill, InfluxDB, InfluxQL,
   MaxCompute, Tablestore, SurrealDB and ArangoDB, and writes a dump for none
   of them (its D305). A dump of one of them needs `--target`.
   - The InfluxQL driver gives the name of the series before the columns of
     each row, and dbmeta's `Loader.LeadingColumns` says how many such values
     a row has. usql scanned only the columns, and a fake driver that gives
     such rows failed with `sql: expected 3 destination arguments in Scan,
     not 2`. usql now scans the leading values and drops them.
     `TestTableLeadingColumns` checks it with that fake driver, because no
     test starts a database.
   - None of the new databases has run through a usql dump yet. RELEASE.md
     holds the check for Trino and InfluxQL.

10. Built on 2026-11-29: `\dump -format sql|json|yaml`, and `--format` after
    `--dump`. The option is an entry of `dump.Flags`.
    - `sql` is the default, and writes the script.
    - `json` is dbmeta's `Snapshot.JSON()`, which dbmeta's `ParseSnapshot()`
      reads back. `yaml` is that JSON converted with `JSONToYAML` of
      goccy/go-yaml, so it has the same keys in the same order. Neither
      holds rows.
    - `json` and `yaml` refuse `data-only`, `target`, `allow-lossy`,
      `allow-text` and `restrict-key`. They take the patterns and
      `schema-only`.
    - `json` and `yaml` make no plan and need no target. So a database that
      dbmeta reads but does not write, such as Trino, gives a snapshot
      without `--target`.
    - The tests are `TestSnapshotOptions`, `TestDumpFormat` and
      `TestDumpCLI`.

Phase 2, the new `\copy`, is still open. The maintainer accepted the
proposal below on 2026-11-30, with both forms, which also settles W71. It
waits for dbmeta's Loader to keep a MySQL `TIMESTAMP` when the client is not
in UTC, and to keep the bytes of a UUID that it copies into SQL Server. The
worktree `.claude/worktrees/r2-copy` holds the change. The proposal keeps two
forms. psql's form
copies a file on the current connection:

    \copy TABLE [(cols)] FROM 'file'|STDIN|PROGRAM 'cmd' [WITH] (FORMAT csv, HEADER, DELIMITER 'c', NULL 's')

The same form takes `TO` in place of `FROM`. usql reads one record at a time
with `encoding/csv`, and binds one batch at a time through the Loader. usql's
own form copies between two connections, as `\copy SRC DST QUERY TABLE`. A
new form with three arguments, `\copy SRC DST TABLE[(cols)]`, copies a table
into the table of the same name on the destination. Each batch commits
alone, as the maintainer decided.

## W78. SQL*Plus's slash line on Oracle: Dropped

Dropped on 2026-11-29. The maintainer decided that a line with only `/` stays
statement text on every database, as transit's D138 says. usql does not end
or run a statement at such a line. RELEASE.md says so under "Input", and a
script for Oracle ends each statement with `;`.

The text below is from before the item was dropped.

Source: found on 2026-11-08, while checking `\errverbose` on Oracle 21c. The
maintainer asked for this item.

A SQL*Plus script ends a PL/SQL block with a line that holds only `/`:

```sql
begin
  nosuch;
end;
/
```

usql ran the block when it read `end;`. It then sent the `/` line to Oracle as a
statement of its own, and Oracle answered `ORA-00900: invalid SQL statement`.
So every SQL*Plus script with a block fails once for each block.

In SQL*Plus, a block ends at the `/` line and not at `end;`, because a block
holds statements that end in `;`. The line `/` alone also runs the buffer
again after a plain statement. Not investigated yet: whether the oracle
grammar of transit or dbmeta's syntax of the dialect owns the rule, and how
the block ends today. Database knowledge belongs to them and not to usql, so
the fix is asked of the owner.

## W79. A COPY FROM STDIN in a script: Done

Status: done on 2026-11-29. usql sent the COPY as a plain statement. The
server waited for rows, and pgx waited for the end of the statement, so
neither side moved. The rows stayed in the script, and usql parsed them as
statements. Now the handler gives the driver the lines after the statement,
up to the line `\.`, through `CopyData` of package feed. pgx sends them with
`CopyFrom`, and lib/pq with its prepared COPY. When a copy fails, the handler
drops its rows. At a terminal it asks for each row with `>>`.

What is left:

1. Done on 2026-11-29. dbmeta v0.51.0 decides whether a statement is a
   COPY ... FROM STDIN, with `Dialect.CopyFromStdin` (its D307). It is on for
   PostgreSQL and CockroachDB. `drivers.CopyFromStdin` asks it, and the hooks
   of pgx and lib/pq only send the rows. usql's own parse in
   `drivers/pgwire/pgshared/copy.go` is gone. A dialect that copies with a
   driver that has no hook fails, and does not wait for rows.
2. Done on 2026-11-30. `-c 'copy ... from stdin'` read its rows from the
   text of `-c`. psql reads them from its standard input, and now usql does
   too, up to the line `\.` or the end of the input. The lines of the text of
   `-c` after the COPY run as statements after the copy. `RunCommand` sets
   `command` on the handler, and `copyFromStdin` then reads the rows with
   `feed.NewCopyData`, which reads only from the line editor and leaves the
   text of `-c` as it was. At a terminal, usql asks for the rows with prompt3,
   as for a COPY typed there. `TestCopyFromStdinCommand` in
   `handler/copy_test.go` and `TestNewCopyData` in `feed/copy_test.go` test
   it with no database. One limit is left, and `\prompt` in `-c` has it too.
   The line editor reads the standard input through a buffer, so a `-f -`
   after such a `-c` does not get the lines that the buffer holds.
3. Done on 2026-11-30. `TestDump` loaded the dump of pg_dump with psql. Now
   usql loads it, as `usql -f` does, and the test needs no psql. A statement
   that usql cannot load stops the subtest `against the dump tool`. On
   postgres-18 the subtest passed with pg_dump 18.7. MySQL still loads the
   dump of mysqldump with its own client.

Source: found on 2026-11-08, while loading the output of pg_dump with usql
for TestDump.

pg_dump writes the rows of a table as `COPY ... FROM stdin;`, followed by the
rows and a line that holds only `\.`. psql reads those lines from the script
as the data of the COPY. usql run with `-f` on such a file does not finish,
and has to be stopped. So usql cannot load the plain output of pg_dump, and
TestDump loads it with psql. Not investigated yet: whether usql sends the
statement and waits on its own standard input, and where the data lines go.

## W80. One configuration model: config.yaml, `\config` and `-O`: Done

Source: the maintainer asked for this plan on 2026-11-09, and answered its
questions the same day. It was built on 2026-11-09, and D6 records the model.
One question stayed open in [PLAN.md](PLAN.md): how an alias takes arguments.
Until it is built, an alias takes none, and an argument is an error.

Decided on 2026-11-29: an alias takes arguments. While the alias runs, usql
sets them as the variables `arg1`, `arg2` and so on. This answers the
question of PLAN.md, which no longer holds it.

### How it was built

- `env/config.go` holds the sections, `SetConfig`, `SetOption` for the
  command line, `DumpConfig`, the environment of the commands, and the loader
  of `config.yaml`, which reads the YAML tree of goccy/go-yaml so that a value
  keeps the text it is written with.
- `\config` is in `metacmd/cmds.go`. With no arguments it shows only the
  sections `usql` and `print`, and `-all` shows every section, as the
  maintainer asked on 2026-11-09. Step 4 below said every section but the
  connections and the aliases.
- `\? variables` lists the settings by their names, as psql does, and names
  the section of each group, as the maintainer asked on 2026-11-09. Step 10
  below said full names.
- `\pset`, `\uset`, `\set` and `\cset`
  show their sections as before, by the names without the section, as the
  maintainer asked on 2026-11-09. Only `\config` shows full names. `\setenv` and
  `\getenv` use the section `env`.
- The handler runs an alias as it runs the text of `-c`, with a limit of 16
  aliases inside each other. A statement that the alias leaves in the query
  buffer stays there, so an alias can add to a query.
- `run.go` keeps every option of the command line that sets a setting in one
  list, in the order given. So `-O` and `-v`, `-U`, `-N` and `-P` apply
  together, in their order, and not `-O` first as step 3 below said.
- `ROW_COUNT` was set only after a statement that returns no rows. It is now
  set after every query and after `\gset`, as psql sets it.
- On 2026-11-29 an alias took arguments. `metacmd.Words` reads the words
  after the name of the alias, as `\set` reads its arguments. `runAlias`
  saves and unsets each variable whose name is `arg` and a number, sets
  `arg1` and on to the words, and runs the text. Then it sets the saved
  values back, also after `\q` or an error. A word that is not given leaves
  its variable unset, so `:arg2` stays as it is written, as in psql. An alias
  with no words runs as before. `text.ErrAliasArguments` is gone.
- One limit is left. A statement that an alias leaves in the query buffer
  with no `;` is expanded when it is sent, after the words have their old
  values again. The README says to end such a statement with `;` in the
  text of the alias.

### What the maintainer asked for

1. `config.yaml` has the sections `usql`, `print`, `aliases`, `env` and
   `connections`. `usql` holds the settings of `\uset`, `print` the
   settings of `\pset`, and `connections` the named connections of `\cset`.
2. A new meta command `\config` sets any setting by its full name, as in
   `\config usql.quiet on`. The command line option `--option`, with the
   short form `-O`, does the same, as in `-O usql.quiet=on`. `\cset`,
   `\pset`, `\uset` and `\set` become aliases of `\config`.
3. `\config` with no arguments shows every setting in one table, as `\pset`
   does now, with the section in front of each name, as in `print.border`.
   It leaves out the connections. `\config -all` shows them too, and
   `\config connections` shows only them.
4. Loading `config.yaml` prints nothing. Its settings apply before the other
   sources, by the usual rules of precedence.
5. The settings of `env` are added to the environment of each program that
   usql starts.
6. `aliases` names commands of the user. Only `config.yaml` sets them.

### How it works today

This section describes usql before the change, as the plan found it.

- `run.go` reads `config.yaml` with viper. It takes `connections`,
  `charts_path` and `init`, which only prints a warning. viper also sets any
  command line option whose name is a key at the top of the file, and
  `USQL_<OPTION>` from the environment.
- `env.Variables` in `env/vars.go` keeps four maps: `vars` (`\set`), `uset`
  (`\uset`), `prnt` (`\pset`) and `conn` (`\cset`). Each has its own setter
  and its own checks: `Set`, `SetSetting`, `SetPrint` and `SetConn`.
- `NewDefaultVars` reads `PAGER`, `EDITOR`, `NO_COLOR`, `USQL_PAGER`,
  `USQL_EDITOR`, `USQL_SSLMODE` and `USQL_SHOW_HOST_INFORMATION`.
- `Run` applies the sources in this order: the connections of
  `config.yaml`, then `-v`, `-U`, `-N` and `-P` with the options that imply
  them, such as `-x` and `-q`, then `init.sql`.
- `-O` is free. `-U` is `--uset`, `-N` is `--cset`, `-P` is `--pset` and `-v`
  is `--set`.
- `\!`, a backtick, `\g |cmd`, `\o |cmd`, the pager and the editor start
  their programs in `env/env.go` (`Shell`, `Exec`, `Pipe` and `EditFile`).
  Each takes the environment of the usql process.

### The plan

1. Names. Each setting has the name `SECTION.NAME`. A section is one of
   `usql`, `print`, `vars`, `charts`, `env`, `connections` and `aliases`.
   `vars` holds the script variables of `\set`. `charts` holds the settings
   of `\chart`, which start with `charts.path`, the setting `charts_path` of
   today. More settings of charts come later. A package `env` registry maps each section to the setter of
   today, so that the checks and the messages of `\pset` and `\uset` stay.
   An empty value keeps the meaning it has today in each section. For
   example, `\pset expanded` with no value still switches expanded mode.
2. The file. usql reads `config.yaml` with `github.com/goccy/go-yaml` and
   not with viper. cobra and viper stay for the command line until
   `github.com/xo/ox` can replace them. On 2026-11-09, ox had no release,
   no way to fill an option from `USQL_*` variables, no annotations of an
   option, no completion of hidden options, and no usage text as a string.
   Reading the file with goccy/go-yaml in usql does not depend on ox. viper turns every key into lower case, and the names of
   `env`, `vars` and `aliases` must keep their case. viper stays for the
   command line options. Each value goes through the same setter as
   `\config`, with its messages turned off. An error names the file, the
   key and the reason, on standard error, and usql goes on. No
   confirmation, such as "Border style is 2.", is printed.
3. Precedence, from the first applied to the last, so that the last wins:
   1. The defaults of usql, including `PAGER`, `EDITOR` and `NO_COLOR`.
   2. `config.yaml`.
   3. The `USQL_*` environment variables, such as `USQL_PAGER`.
   4. The command line: `-O`, then `-v`, `-U`, `-N`, `-P`, and the options
      that imply a setting, such as `-x` and `-q`, in the order given.
   5. `init.sql`.
   6. What the session sets.
4. `\config`, in the Settings section of `\?`:
   - `\config` shows every setting but the connections and the aliases, as
     one table of names and values.
   - `\config -all` adds the connections and the aliases.
   - `\config SECTION` shows one section, as in `\config print`.
   - `\config NAME` shows one setting, and `\config NAME VALUE` sets it.
   - `\config aliases.NAME VALUE` fails, because only `config.yaml` sets an
     alias.
   - Nothing that `\config` sets is saved to the file.
5. The aliases. `\pset NAME VALUE` runs `\config print.NAME VALUE`, and
   `\pset` alone runs `\config print`. `\uset` maps to `usql`, `\cset` to
   `connections` and `\set` to `vars`. `\unset NAME` removes `vars.NAME`.
   `\setenv NAME VALUE` runs `\config env.NAME VALUE`.
   The old aliases of `\pset`, such as `\x` and `\a`, keep their meaning.
6. `-O NAME=VALUE`, or `--option`, can be given many times. `-P`, `-U`,
   `-N` and `-v` stay as short forms that add the section.
7. `env`. One function in `env/env.go` builds the environment of a child
   program: the environment of usql, with the settings of `env` added.
   `Shell`, `Exec`, `Pipe`, `EditFile` and the pager use it. The settings
   of `env` do not change the environment of usql itself, so
   `env.USQL_PAGER` does not set the pager. `\setenv` sets `env` too, so it
   no longer changes the environment of usql.
8. `aliases`. An alias is a meta command of the user: with
   `do_something: '\set FOO bar'`, the input `\do_something` runs
   `\set FOO bar`. An alias cannot take the name of a command of usql. The
   handler looks it up only when no command has the name. The text of an
   alias can be a meta command, SQL, or several lines. `\? commands` lists
   the aliases under a section of their own.
9. Passwords. `\config -all` and `\config connections` hide the password
   of a connection URL, as `\conninfo` does, and `-password` shows it.
10. Help. `\? variables` lists the settings by their full names. The README
   section Configuration, `_samples/config.yaml` and `docs/RELEASE.md`
   describe the new file. A decision records the model.
11. Tests:
    - The loader keeps the case of names, prints nothing, and reports a bad
      key.
    - Precedence: one setting set by each source in turn.
    - `\config` and each alias of it, and the old forms of `\pset`.
    - `-O`, and the refusal of `-O aliases.NAME=VALUE`.
    - An alias, and an alias that takes the name of a command.
    - A setting of `env` seen by `\!` and by a backtick.

### What it changes for a user

- A `config.yaml` that sets a command line option at the top of the file, such
  as `quiet: true`, is no longer read. An unknown key at the top of the file
  gets a warning that names the section where it belongs.
- `charts_path` moves to `charts.path`.
- `\set` with no arguments shows the variables as before, as `FOO = 'bar'`. The
  maintainer changed this on 2026-11-09: only `\config` shows full names.
- `\setenv` no longer changes the environment of usql, only that of the programs
  it starts.

## W81. Add psql's `xheader_width` print setting: Done

Source: requested on 2026-11-09.

psql 16 added `\pset xheader_width`. It limits the width of the header line
of a record in expanded output. usql has no such setting, and
`\pset xheader_width column` fails with "unknown option: xheader_width".
With the default, `full`, usql already writes the header line as psql 18.6
does, for border 0, 1 and 2.

psql 18.6 takes these values:

- `full`, the default: the header line is as wide as the widest line of the
  record.
- `column`: the header line ends with the label, `-[ RECORD 1 ]`. With
  border 2, the top line is `+-[ RECORD 1 ]` and the bottom line ends after
  the first column, as `+---+`. With border 0, the label `* Record 1` is not
  padded with spaces.
- `page`: the header line is as wide as the terminal, or as `\pset columns`
  when it is set. With neither, it is `full`.
- A number: the header line is that many characters wide, but never shorter
  than the label and never wider than with `full`. With border 2, the bottom
  line is cut to the same width. psql accepts a negative number, shows it,
  and treats it as `full`. It refuses 0 and any other word with `\pset:
  allowed xheader_width values are "full" (default), "column", "page", or a
  number specifying the exact width`.

`\pset xheader_width VALUE` writes `Expanded header width is "full".` for a
word and `Expanded header width is 20.` for a number. `\pset` lists the
setting as `xheader_width`.

Steps:

1. tblfmt writes the header line by the width. The tblfmt session staged it
   on 2026-11-09, and it waits for a release that a maintainer approves.
   - `FromMap` reads `xheader_width` for the aligned and wrapped formats.
   - It reads the value as psql 18 does: `full`, `column` and `page` in any
     case, or else the number that the value starts with, as `atoi` in C
     reads it. A negative number is `full`.
   - For 0, an empty value or a value with no number, the encoder returns
     `ErrInvalidExpandedHeaderWidth`.
   - It also applies when `expanded=auto` switches a table to expanded
     output.
   - tblfmt's `TestPsql` compares each value with psql 18.6, for borders 0 to
     2, both line styles, the wrapped format and `tuples_only`.
2. Once tblfmt has a release with it, usql adds `xheader_width` to the print
   settings in `env/vars.go`, with the checks and the messages of psql, and
   passes it to tblfmt. The check reads the value as tblfmt does, so that
   `\pset xheader_width 20abc` is 20, as in psql.
3. A test of the handler compares each value with the recordings of psql.

Done on 2026-11-09, on tblfmt v0.24.0. `xheader_width` is a print setting
with the default `full`. `env.XheaderWidth` reads a value as tblfmt and psql
read it, and keeps the word in lower case or the number. `\pset
xheader_width` writes psql's messages, and Tab after it offers `full`,
`column` and `page`. `TestXheaderWidth` compares the output of each value
with the recordings of psql 18.6 above, for borders 0, 1 and 2.

## W82. A dump fixture with the hard objects of each product: Done

Status: done on 2026-11-29. dbmeta built the fixture on 2026-11-10 (its
D291). usql ran the round trip on it five times, and "First results" to
"Fifth results" below record each round. In the fifth, the round trip had no
error on SQLite, DuckDB, PostgreSQL 17, MariaDB 10.6, MySQL 8.4, SQL Server
2022 and Oracle 21c, and the second dump equaled the first. The faults that
remain belong to dbmeta, and RELEASE.md lists those that change data under
"Known gaps". The test that this item left undecided is W88: a usql test of
the round trip on the fixture.

The text below is from before the item closed.

Source: asked by the maintainer on 2026-11-10, for W77. The maintainer agreed
the specification below on the same day, after a review by three other
models, and works with dbmeta on the fixture.

The northwind fixture has one or two objects of each kind, and the describe
commands of usql compare their output with it. A dump needs objects that test
the order of the statements, the quoting of names and the variants of each
kind. So the hard objects go into a second fixture, and northwind and `hr`
stay as they are.

dbmeta owns every fixture (its D254), so dbmeta writes this one. usql asks
for it and uses it.

### The fixture

`dbrun fixture dump <selector>` builds a database named `dump` with two
schemas, so that an object can refer to an object in the other schema. Each
product has one file, with one section for each area: types, routines,
triggers, tables and indexes, dependencies, and names. The files are plain SQL
that usql loads. They do not escape a `;` with `\;` for usql. If usql cannot
load a statement, the statement stays, and the test records it as a known
skip with the reason.

A row in each table has values for each column, nulls and Unicode included,
so that a comparison of the rows has something to compare.

### PostgreSQL

1. Types: a range type and its multirange, a domain over an enum, and an enum
   that gains a value with `ALTER TYPE ... ADD VALUE ... BEFORE`.
2. Routines: overloaded functions, OUT and INOUT parameters, `RETURNS TABLE`
   and `SETOF`, default arguments, `SECURITY DEFINER`, each volatility, and a
   SQL body with `BEGIN ATOMIC`.
3. Triggers: a statement trigger, a `WHEN` condition, `UPDATE OF` a column,
   `INSTEAD OF` on a view, a deferrable constraint trigger, transition
   tables, a trigger on a partitioned table, a disabled trigger and an event
   trigger.
4. A user function that a check, a default, a generated column and an index
   on an expression call.
5. Tables and indexes: a default partition, a subpartition, an index on the
   partitioned parent, `EXCLUDE USING gist`, an index with `INCLUDE`, and a
   column that is dropped after the table is made.
6. A view and a function that depend on each other in a loop.

### SQL Server

1. Functions: an inline and a multi-statement table-valued function, and a
   function `WITH SCHEMABINDING` that a view in the other schema uses.
2. A computed column that calls a user function.
3. Triggers: `INSTEAD OF` on a view, a DDL trigger on the database, a
   disabled trigger, and an order that `sp_settriggerorder` sets.
4. Procedures: OUTPUT parameters, defaults for parameters, and a procedure of
   several statements with no `BEGIN ... END` around them.
5. Constraints and indexes: named default and check constraints, a filtered
   index, included columns and a columnstore index.
6. An XML schema collection, a security policy, and a default of
   `NEXT VALUE FOR` a sequence.

### Oracle

1. Types: a type body with methods, inheritance with `UNDER`, a `VARRAY`, a
   nested table column with `STORE AS`, and a `REF` column.
2. Triggers: a compound trigger, `INSTEAD OF` on a view, a statement
   trigger, `UPDATE OF`, `WHEN`, and a DDL trigger on the schema.
3. Routines: overloads in a package, a pipelined table function,
   `AUTHID CURRENT_USER`, and a deterministic function that an index and a
   virtual column use.
4. Tables: an index-organized table, invisible columns, a default of
   `seq.NEXTVAL`, a deferrable foreign key and a materialized view log.
5. A view that calls a function of a package. The spec must load before the
   view, and the body can load after it.

### MySQL and MariaDB

1. The `SET` type, an `EVENT`, and two triggers on the same event in an order
   that `FOLLOWS` and `PRECEDES` set.
2. Routines with `DEFINER` and `SQL SECURITY INVOKER`, routines marked
   `DETERMINISTIC` and `NO SQL`, and routines made under different values of
   `sql_mode`.
3. Views: one `WITH CHECK OPTION`, a view on a view, and a view that calls a
   function.
4. Invisible columns, a character set and a collation on one column, and a
   spatial index.

### SQLite

1. Triggers: `INSTEAD OF` on a view, `WHEN` and `UPDATE OF`.
2. Tables: `STRICT`, `WITHOUT ROWID`, `AUTOINCREMENT` with its row in
   `sqlite_sequence`, and deferred foreign keys.
3. An FTS5 table. FTS5 makes tables of its own, and a dump must not make them
   again.

### DuckDB

The `MAP`, `UNION` and fixed `ARRAY` types, a struct that holds a list of
maps, table macros, `nextval` defaults, and foreign keys.

### Every product

1. Foreign keys that refer to each other, and a foreign key to its own table.
2. A view that calls a function that reads a table.
3. A type in the signature of a function.
4. Names in mixed case, with a space, a reserved word, Unicode and an
   embedded quote.
5. One name for a schema, a table, a column and a type at once.

### The test

The round trip loads the fixture, dumps it, and loads the dump into an empty
database. It then makes four comparisons:

1. dbmeta's snapshot of the copy against the snapshot of the source. This
   compares every object that dbmeta reads.
2. The rows of each table, by their values and not by their count.
3. The dump of the copy against the dump of the source.
4. What each object does: each function is called, each trigger fires, and
   the order of each enum and the next value of each sequence are read.

Not decided yet: whether the round trip test lives in dbmeta, in usql or in
both. usql runs it with usql as the client, because the dump is a usql
script.

### First results

dbmeta built the fixture on 2026-11-10 (its D291). usql ran the round trip
the same day, on dbmeta v0.42.1 and transit v0.7.8, with comparisons 1 to 3
above. The rows of each table that loaded are equal. The comparison of the
catalogs found the faults, because the two dumps agree on what both leave
out. All faults below are reported to dbmeta, except the last.

1. SQLite: AUTOINCREMENT and its `sqlite_sequence` row, WITHOUT ROWID and
   deferred foreign keys are lost. The attached file `dump_extra.db` cannot
   be opened alone, because a view in it names the schema `extra`.
2. DuckDB: the dump refuses a value of a `UNION` column.
3. PostgreSQL 17: the dump writes the constructors of a range type but not
   the type, so each table with a column of the range type fails to load,
   with its rows. An aggregate and an event trigger are not written, and a
   disabled trigger loads enabled.
4. MySQL 8.4: no stored routine is written, so a view that calls one fails.
   A foreign key to the other database loses the name of that database.
   INVISIBLE, the length of a prefix index, an EVENT, the order of triggers,
   the `sql_mode` of each trigger and `WITH CASCADED CHECK OPTION` are lost.
5. SQL Server 2022: a columnstore index fails to load. A DDL trigger, a
   security policy and an XML schema collection are not written. The names
   of default constraints, the order of triggers, a disabled trigger and the
   position of a sequence are lost.
6. Every product that has one: an INSTEAD OF trigger on a view is not
   written. A routine that dbmeta does not write gets only a comment in the
   dump, and no warning.
7. Oracle 21c: the fixture does not load, because 21c refuses an index on
   the expression of a virtual column. Oracle is not tested yet.
8. SQL Server: usql cuts a procedure that has several statements and no
   `BEGIN ... END` at its first `;`. The rest of the statements run as
   queries during the load, with no error. The maintainer decided on
   2026-11-10 that a statement ends at the first `;` that is not escaped, or
   at a meta command that runs the query buffer, such as `\g`. So the dump
   escapes. Done the same day: `feed.OneStatement` parses each statement of
   the schema with the grammar of the target, and writes each `;` that ends
   it early as `\;`. On SQL Server 2022, the procedure of the fixture loads
   whole, and returns its three results.

MariaDB is not tested yet.

### Second results

dbmeta v0.43.0, on 2026-11-10, fixed most of the faults above, and its
fixture loads on Oracle 21c. usql ran the round trip again on all seven
products, with the escape of item 8:

1. PostgreSQL 17 and SQL Server 2022 load with no error, and the second dump
   equals the first. SQLite loses only the counter of AUTOINCREMENT.
2. New faults, reported to dbmeta. A dump from DuckDB for SQLite names each
   table with its DuckDB schema, so it does not load. v0.43.1 fixed it the
   same day, and usql takes v0.43.1. A dump of two MySQL or MariaDB databases
   fails while it reads the rows, and a foreign key or a view that crosses
   them fails to load. An Oracle dump fails on the table that stores a nested
   table column. DuckDB refuses the rows of a table that refers to itself,
   because the rows are in one INSERT.
3. Oracle, with that table left out: the nested table, the object table, the
   index-organized table, the index on a virtual column, the views across
   users and deferrable foreign keys fail or change.
4. Still not dumped, and listed by dbmeta: a PostgreSQL aggregate and event
   trigger, several objects of SQL Server, MySQL's INVISIBLE, events and
   trigger order, and two DuckDB types.

The maintainer decided the same day that a dump warns on standard error for
each object that it leaves out. `Dumper.Warnings` now names each statement
that dbmeta does not write, and each table or materialized view that loses a
part. The objects of point 4 get no warning yet, because dbmeta neither
writes them nor lists them in `Snapshot.Skipped`. dbmeta was asked to list
them.

### Third results

dbmeta v0.44.0, on 2026-11-10, fixed the new faults of the second results,
and lists the objects of point 4 in `Snapshot.Skipped`, so usql warns about
them. The round trip again:

1. SQLite, DuckDB, PostgreSQL 17, MySQL 8.4 and MariaDB 10.6 load with no
   error. A dump of the two MySQL databases is one script.
2. What is still lost: the counter of AUTOINCREMENT in SQLite, the position of
   a DuckDB sequence, MySQL's INVISIBLE, the length of a prefix index, an
   event and the order of triggers. A second dump of MySQL can write the
   routines in another order.
3. SQL Server 2022 loads with no error, and the second dump equals the first.
   It warns for the DDL trigger and the security policy. Still lost: the
   names of the default constraints, the order of triggers, the position of
   a sequence and an XML schema collection, which gets no warning.
4. Oracle 21c, on a container that dbmeta lent, loaded into two other users:
   no error, and the second dump equals the first. The DDL trigger gets a
   warning. The log of a materialized view is lost with no warning. The data
   length of an object column changes from 50 to 1. The column was a REF,
   which dbmeta v0.44.1 writes as a REF column. Its values are NULL in the
   copy, because a REF holds the identifier of a row of the source.

### Fourth results

dbmeta v0.45.0, on 2026-11-10, writes nearly everything that the fixture
holds, and warns for the rest. The round trip again:

1. SQLite, PostgreSQL 17 and MariaDB 10.6: no error, the second dump equals
   the first, and the catalogs are equal.
2. DuckDB, SQL Server 2022 and MySQL 8.4: no error, and the second dump
   equals the first. MySQL writes RESTRICT for a foreign key that has NO
   ACTION. SQL Server rewrites the header of a module.
3. Oracle 21c, loaded into two other users: no error, and the REF column
   warns. On v0.45.0, the DDL trigger of a schema was not written, and the
   names of system constraints were written. dbmeta v0.45.1 fixed both. On
   v0.45.1, from a fresh fixture, the second dump equals the first, and the
   catalogs differ only in the name of a system sequence.
4. An Oracle dump that starts a few seconds after the tables were made fails
   with ORA-01466, because the dump reads in a read-only transaction. A dump
   a little later works. The maintainer decided the same day that the dump
   tries again. Done: `dump.Spool` writes each try to a temporary file, and
   the handler starts the dump again in a new transaction after 1, 2 and 4
   seconds, when reading the rows fails. On Oracle 21c, a dump right after
   the fixture failed once, started again and wrote one complete script.

### Fifth results

dbmeta v0.46.0, on 2026-11-10, writes the privileges, roles and accounts of
PostgreSQL, SQL Server, MySQL, MariaDB and Oracle, Oracle subpartitions and
DuckDB struct types. Its D298 and D299 record what a dump leaves out on
purpose. The round trip again, with the privileges compared too:

1. SQLite, DuckDB, PostgreSQL 17 and MariaDB 10.6: no error, the second dump
   equals the first, and the catalogs are equal.
2. MySQL 8.4: the same, except that a foreign key with NO ACTION has RESTRICT
   in the copy, which dbmeta does on purpose. A dropped MySQL database keeps
   its grants, so this round trip shows that the GRANT statements load, and
   not that they make the grants again.
3. SQL Server 2022: no error, and the second dump equals the first. The
   catalogs differ only in the header of a module that the dump rewrites.
4. Oracle 21c, loaded into two other users: no error, the second dump equals
   the first, and the catalogs and the privileges are equal. Only the REF
   column warns.

The northwind fixtures of SQLite and DuckDB, dumped the same day, found three
more faults of dbmeta, reported to it:

1. A SQLite column with no type stopped the dump. dbmeta v0.46.1 fixed it.
2. A DuckDB `INTERVAL` value has no literal, so the dump of the table stops.
3. A SQLite `datetime` moves by the local offset on each copy when the client
   is not in UTC, because the driver reads text as UTC and dbmeta writes the
   local wall clock. In UTC, the text `1948-12-08` becomes
   `1948-12-08 00:00:00`.

The dump also started again for the `INTERVAL` error, which a new try cannot
avoid. Now only an error of the database while it reads the rows starts the
dump again.

dbmeta v0.46.2, the same day, fixed the second and the third. The SQLite
northwind round trip is clean in Asia/Jakarta, and keeps `1948-12-08` as it
is. The DuckDB northwind dumps, but does not load: a virtual generated column
is written as a default, which DuckDB refuses. Reported to dbmeta.

dbmeta v0.46.3, on 2026-11-11, writes the generated column as one. The
DuckDB northwind then fails on `main.employees`, which refers to itself. The
dump writes its rows in the order of the source, and employee 1 names
employee 2 as the one it reports to. DuckDB checks each row against the rows
already loaded, so the row fails. Reported to dbmeta, which needs a
parent-first order for such a table.

dbmeta v0.46.4, the same day, loads the parent of a row before the row. The
SQLite and DuckDB northwind round trips are clean: no error, the second dump
equals the first, and the catalogs are equal. So is the dump fixture on both.

dbmeta v0.46.5, on 2026-11-11, fixes two faults that usql's CI found. The
package `dump` compiled on no 32-bit platform, so the release build for
linux/arm failed from dbmeta v0.39.0. From dbmeta v0.45.1, a dump from
PostgreSQL to PostgreSQL wrote an array as a list, such as `["a", "b c"]`,
which PostgreSQL refuses. Only a load into DuckDB now gets a list. A dump
from PostgreSQL to DuckDB still failed, because dbmeta wrote no literal for
NaN or an infinity in DuckDB. dbmeta v0.46.6, the same day, writes them, and
every subtest of `TestDump` passes on postgres-17 with no known failure.

## W83. Parse the command line with xo/ox: Done

Source: the maintainer asked on 2026-11-26 to move usql from cobra, pflag and
viper to `github.com/xo/ox`, and said that the ox session adds what usql
needs. W80 had kept cobra and viper for the command line until ox could
replace them.

`cmdline.go` builds the command line with ox. `New` and the pflag types are
gone from `run.go`, and `go.mod` requires no cobra, pflag or viper. The
options and their order are the same as before. Each option that sets a
setting, such as `-v`, `-A` or `-F`, is a hook of ox that appends to
`Args.Options` in the order of the command line. `-c` and `-f` append to
`Args.CommandOrFiles` the same way. The options of `--dump` stay hidden and
long only. `-h` fails at once, `-?` shows the help, and `-V` the version.
`ox.Comp()` writes the completion scripts from the same hidden options as
before, such as `--completion-script-bash`. A stripped build for linux/amd64
is 692,544 bytes smaller, 199,688,968 bytes against 200,381,512.

The maintainer asked on the same day for the options of psql that usql can
add with little work. Four are new: `-d`/`--dbname` names the DSN, and fails
with the argument, `-l`/`--list` runs `\l` and exits, `-E`/`--echo-hidden`
sets `usql.echo_hidden`, and `--output` is the long name of `-o`, with `--out`
as its alias. psql's `-a`, `-b`, `-e`, `-s` and `-S` need modes that usql
does not have: psql's `ECHO` and `SINGLESTEP` variables, and single-line mode
as a setting. `-L` needs a session log, and `-n` needs rline to turn editing
off. `-h`, `-p` and `-U` stay out, because the DSN holds the
host, the port and the user, and `-U` is `--uset`.

The text of the command line is in `text/options.go`, and the text of the
options of a dump is there too, so that a translation can replace it later.

The help follows `psql --help`: the usage line `usql [OPTION]... [DSN]`, the
sections "General options", "Input and output options", "Output format
options" and "Connection options", and text at the end. `main.go` prints the
hint to run `--help` after an error of the command line, which
`IsUsageError` finds with `errors.Is` on the errors of ox.

ox added for usql, on 2026-11-26, B33: an option that is a hook shows its
placeholder in help. It added B32: `ox.HelpColumn(27)` starts each
description at psql's column 27, puts an option that is too long on a line
of its own, and does not wrap. Under it, ox writes the aliases of an option
as psql does, so the descriptions no longer name them. usql sets
`FlagSpecSpacer` of ox's package `text` to `=`, so that an option and its
value read `--command=COMMAND`, as in psql.

ox added B25 the same day. `ox.HiddenAliases` keeps an alias out of help
and offers it in completion, and `ox.DeprecatedAliases` keeps it out of
both. So `-v` shows `--set=, --variable=` as psql does, with `--var`
hidden. `-X` shows `--no-init`, with `--no-psqlrc` and `--no-usqlrc` hidden
and `--no-rc` deprecated, as cobra had them. `-o` shows `--output`, with
`--out` hidden.

ox released v0.1.0 on 2026-11-27, with B33, B32, B25 and an optional value
on the help option. `go.mod` requires it, and usql builds without a
`go.work`. `--help` takes psql's topics: `--help=commands` lists the meta
commands, as `\? commands` does, `--help=variables` lists the variables and
the settings, as `\? variables` does, and `--help=options` is the help.
A topic that is not one of these is a usage error, as in psql.
`TestHelpTopic` and `TestHelpListsTopics` check them.

In v0.1.0, ox wrote the help for any value of its help option, so
`cmdline.go` replaced the hook of ox with a func of its own. ox v0.4.0, of
2026-11-28, runs a func for each value of `ox.HelpValue` (its D46), and
checks the value of a hook against `ox.Valid` (its D51). `go.mod` requires
v0.4.0, and the func of usql is gone. `helpCommands` and `helpVariables` in
`cmdline.go` write the two topics.

viper filled an option that the command line did not give from
`USQL_<OPTION>`, such as `USQL_QUIET`, except `--config` and the options of
`--dump`. No document promised it. The maintainer decided on 2026-11-26 to
drop it, so usql does not use ox's `EnvPrefix` (its B23). `USQL_CONFIG`,
`USQL_DSN` and the `USQL_` variables of the settings, such as `USQL_PAGER`,
stay.

The maintainer decided on the same day to commit this only against a tag of
ox.

The `--help` example of the README was generated again on 2026-11-27 with
`go run gen.go -examples`, against SQL Server 2025 through `dbrun`.

## W84. A browser build of usql

Progress, 2026-11-29: the code of usql builds for `GOOS=js`, and the tests of
`drivers`, `handler` and the root package pass under `-tags sqlite3wasm`.
On 2026-11-30, usql builds for `GOOS=js` with tblfmt v0.24.1, which no
longer imports consolesize-go.

Progress, 2026-12-11: the maintainer decided that hail links usql into one Go
build of its browser shell, for a demo on usql.app (D9). The code of the
command moved to the package `cli`, whose `Main` takes the command line, the
streams, a terminal, the directory and the environment from its caller.
`TestMainOnATerminalOfTheCaller` passes natively and as WebAssembly under
Node. "The demo on usql.app" below has what is left.

Source: notes from the hail session on 2026-11-28. hail
(`github.com/xo/hail`) is a shell in pure Go that uses ox, rline and
transit. It will have a build that runs in a browser, so that a reader can
try it. The maintainer asked that the notes go to usql, because a browser
build of usql uses the same design. No work has started.

### SQLite

The maintainer decided on 2026-11-28 that usql gets its own small
`database/sql` driver for the browser. The driver calls a WebAssembly build
of SQLite from Go, for example the official build of sqlite.org. Its speed
is to be tried and measured later.

The hail session measured these with Go 1.27.4 and TinyGo 0.44.0 on
2026-11-28:

- `modernc.org/sqlite` does not build for `GOOS=js` or `wasip1`.
  `modernc.org/libc` v1.82.14 has no Go files for wasm. An open ticket asks
  for the target: https://gitlab.com/cznic/libc/-/work_items/14.
- `github.com/ncruces/go-sqlite3` v0.38.1 builds for `GOOS=js`, at 15.7 MB
  with SQLite, and for `wasip1`. It converts SQLite from wasm to Go source
  with wasm2go, and no longer uses wazero. Under Node it printed
  `sqlite_version()` 3.54.1. It does not build with TinyGo, which has no
  `os.SameFile`. Its storage in a browser (OPFS) was not tested. It is a
  data point only. The maintainer chose the driver above.
- ox, rline and transit build for `GOOS=js`. There rline uses its mode for
  no terminal, so it gets no keys and no size. rline needs a small interface,
  so that a host page can give it a terminal.
  rline v0.12.0, of 2026-11-28, adds `WithTerminal` (its D79). A program
  gives it a `Terminal`, which reads the keys, draws the screen and reports
  its size. Go and TinyGo both build it for js and wasm.
- TinyGo's browser target does not send file reads and writes to
  `globalThis.fs`. Standard Go under `GOOS=js` calls a `globalThis.fs` in the
  style of Node, which `wasm_exec.js` replaces with stubs.

### The design

Gemini 3.1 Pro, DeepSeek V4 Pro and GPT-6 Astra agreed on this design:

- Build for `GOOS=js`. WASI (`wasip1`, `wasip2`) is a second target, for
  runtimes such as wasmtime and wazero.
- Run the Go program in a Web Worker, and keep xterm.js on the main thread.
  The two exchange input, output, resizes and interrupts with `postMessage`.
  Only a Worker has the synchronous access handles of OPFS.
- Under `GOOS=js`, a goroutine that waits on a channel lets the event loop
  run. So a message handler can feed the input without `SharedArrayBuffer`.
  A synchronous `fd_read` of WASI needs `SharedArrayBuffer`, `Atomics.wait`
  and the COOP and COEP headers.
- A browser has no signals. On Ctrl-C the host page sends an interrupt, and
  Go cancels a context, so a driver must honor `QueryContext`. The last
  resort is to end the Worker. The page must tell Ctrl-C apart from a copy
  of a selection.
- A browser has no TCP. A database over TCP needs a gateway on a server
  that carries WebSocket to TCP, through the custom dialer of a driver. pgx
  and `go-sql-driver/mysql` take one. A database with an HTTP API works
  through `net/http`, which uses fetch under `GOOS=js` and is subject to
  CORS. The wasm module must not hold the credentials of a gateway. The
  gateway needs authentication and a list of allowed destinations.
- Two tabs that write to one database corrupt it. Use Web Locks so that one
  tab writes, or keep the state of each tab apart.
- A browser can clear its storage, so offer export and import.
  `config.yaml` can hold secrets.
- Use an explicit interface for the file system, not the `globalThis.fs`
  shim. TinyGo does not use the shim.
- Link a chosen set of drivers with `no_drivers`, and serve the module
  compressed. usql uses `database/sql`, YAML and much reflection, so its
  browser build uses standard Go, not TinyGo.

### The shared repository

The maintainer decided on 2026-11-28 that the plumbing of a browser build
goes in a new repository in the xo namespace, which hail and usql both use.
hail records it as its D21. Its name is not chosen yet. The plumbing is:

- The host page with xterm.js.
- The protocol between the page and the Web Worker.
- The console package in Go.
- The adapters for files in browser storage.
- A tool that packs a build and the page into static files.

The repository imports neither hail nor usql. The command registries, the
database drivers and the configuration formats stay in each program.

hail builds its browser build with Go and with TinyGo, and its page ships
the TinyGo build (hail's D22). hail reaches files through its own
interfaces, which are built on `io/fs` and compatible with it (hail's D23).

### The driver

github.com/xo/sqlite3wasm is the driver. It registers as `sqlite3wasm`,
uses no `os` package, opens `:memory:`, and loads a fetched file with
`(*Conn).Deserialize`. dburl v0.59.0 defines the `sqlite3wasm` scheme only
under `-tags sqlite3wasm`. In that build the scheme takes the names, the
aliases and the file types of `sqlite3` and `moderncsqlite`, with Dialect
`sqlite3`. The maintainer approved it on 2026-11-29, and decided that
`gen.go` skips the driver. `tagOnlyDrivers` in `gen.go` holds it, so the
README has no row for it, and the generated files of `sqlite3` and
`moderncsqlite` carry `&& !sqlite3wasm`. AGENTS.md records the exception to
hard rule 10.

What is left:

1. `drivers/sqlite3wasm` takes sqlite3wasm v0.1.0, from 2026-11-29, with
   the hooks `Err`, `ConvertBytes` and `TxStatus`. Its error writes
   `\errverbose` itself. `go build -tags sqlite3wasm` links it in place of
   `sqlite3` and `moderncsqlite`, and wazero runs SQLite. Done on
   2026-11-29: the tests of the packages `drivers` and `handler` and of the
   root package pass under `-tags sqlite3wasm`. Before, they assumed that
   `sq:` opens `sqlite3` or `moderncsqlite`, that the handler tests link
   `moderncsqlite`, and that SQLite reads files on disk, which sqlite3wasm
   does not.
2. The tutorial loads a database that the page fetched with
   `sqlite3wasm.Preload(name, data)`, which the maintainers chose on
   2026-11-29 (sqlite3wasm's D9). The program that starts usql in the
   browser calls it before usql opens the database, and never from `init`.
   usql then opens `sqlite3wasm:northwind.db` with no change. Each new
   `sql.DB` starts from the bytes that were loaded. What is left is the
   program that starts usql in the browser.
3. Done on 2026-11-30: usql builds for `GOOS=js`, with and without the tag
   `sqlite3wasm`. On 2026-11-29, with
   `-tags no_drivers`, two packages failed: tblfmt v0.24.0 imports
   `github.com/nathan-fiscaletti/consolesize-go`, which has no files for js,
   and `run.go` calls `osfs.WithBoundOS` of go-billy, which js does not
   have. Every other package compiled. The code of usql itself builds for
   `GOOS=js` since the same day. `configfs_js.go` gives the configuration
   directory a file system in memory, and `configfs.go` keeps
   `osfs.WithBoundOS` for every other system. tblfmt v0.24.1 removed
   consolesize-go, and usql requires it since 2026-11-30.

### DuckDB

github.com/xo/duckdbwasm is the driver for DuckDB. It registers as
`duckdbwasm`, and holds the extensions `core_functions`, `json` and
`parquet`. dburl v0.60.0 defines the `duckdbwasm` scheme only under
`-tags duckdbwasm` (dburl's D80). In that build the scheme takes the names
and the aliases of `duckdb`, with Dialect `duckdb`. The maintainer decided on
2026-12-11 that usql adds it as a tag-only driver, as `sqlite3wasm`, and
links it only in a build for the browser. Its entry in `tagOnlyDrivers`
names the build constraint `js`. A build for another system with the tag
links neither DuckDB driver.

On 2026-12-11, `drivers/duckdbwasm` registered with the hooks `Err` and
`TxStatus`. DuckDB returns a DECIMAL as a string, so the driver needs no
hook to scan one. Under Node, with `-tags 'no_drivers sqlite3wasm
duckdbwasm'`, the tests of the root package that check the drivers passed.
`TestNoDriverWritesProcessState` failed there, as it does without
`duckdbwasm`. The tests of `drivers` and `handler` do not pass under js, with
or without `duckdbwasm`, because they run programs and use pipes.

usql for `GOOS=js` with both `sqlite3wasm` and `duckdbwasm` is 103.4 MB.
GitHub Pages takes no file over 100 MB, so the demo on usql.app cannot
link both drivers into one module as it is.

### The question of one binary: decided

The question was whether hail links usql into one binary as a command, which
Astra preferred, or the page loads usql as a separate wasm module, which
Gemini and DeepSeek preferred. On 2026-12-11, usql built for `GOOS=js` with
only sqlite3wasm was 64.6 MB, and 7.2 MB with brotli. The maintainer decided
on 2026-12-11 that hail links usql into one Go build of its shell (D9). That
page ships a Go build of hail, not the TinyGo build of hail's own page.

### The demo on usql.app

The demo runs the hail shell in the browser, with usql as one of its
commands, the sqlite3wasm driver and no other, and two databases that the
page loads: Northwind and the examples of usql.app. The work is in three
repositories:

1. usql: the package `cli` (D9). Done on 2026-12-11.
2. hail: the package `app`, whose `Main` takes the applets of the caller,
   with `WithApplets` and `WithFiles`. A terminal for an applet in the
   browser, through `(*applet.Session).Terminal()`, which satisfies
   `rline.Terminal`. Ctrl-C ends the context of the applet in the
   foreground. The hail session does this work.

On 2026-12-11, usql ran in a page that hail's packer built from the program
of usql-site, with the local checkouts of hail and usql. It opened both
databases, ran a query, `\dt` and a command of `-c`, and the page made no
request to another host.
3. usql-site: a module, `demo/`, whose program loads the two databases with
   `sqlite3wasm.Preload`, writes them into the files of the shell, and starts
   `app.Main` with an applet that runs `cli.Main`. hail's packer builds it
   with Go and writes the page. A page of the site loads the demo.

What `cli` did not give, for a later step:

- The files of the shell. usql reached files through `os`, which reaches
  none in a browser. So `\i`, `\o`, `\w` and `\copy` failed there, the
  history and `config.yaml` stayed in memory, and usql read no `init.sql`.
  The fix is an interface of usql's own for files, which the program of the
  demo adapts to the files of the applet. W94 did it on 2026-12-12, except
  for the history file.
- A way to run a program. `\!`, the pager and the editor failed in the
  browser. The fix is a func that runs a command line, which the program of
  the demo maps to the runner of the applet. W94 did it on 2026-12-12,
  except for the pager.

## W85. A one-character answer to `\prompt` deletes a line of the history: Done

Status: done on 2026-11-29. `readUnrecorded` in `handler/handler.go` reads
the answer to `\prompt` and a row of a copy typed at a terminal. It keeps a
copy of the history before the read, and puts the history back from the copy
when the read changed it. So neither removes an entry from the history any
more. Before, a one-character answer such as `y` removed the entry before
it, and an answer equal to an earlier entry removed that entry, because rline
moves an earlier copy of a line to the newest place.

The text below is from before the item closed.

Source: found on 2026-11-29 by the agent that fixed W79.

`ReadVar` in `handler/handler.go`, which `\prompt` uses, calls
`RemoveLastHistory` after each answer, so that the answer stays out of the
history. rline keeps no line of one character in the history. So after an
answer such as `y`, `RemoveLastHistory` deletes the entry before it, which
is a statement that the user typed. Remove the answer only when rline added
it, or read the answer without adding it to the history, for example with
rline's `WithManualHistory` or a read that does not record.

## W86. Publish a Debian and Ubuntu package repository at apt.usql.app: Done

Source: asked on 2026-11-29, after usql.app moved to GitHub Pages.

Debian and Ubuntu users have no package today. They download an archive from
the release page, or run `go install`. The goal is that they install usql
with apt, and that apt upgrades it:

    sudo curl -fsSLo /etc/apt/keyrings/usql.gpg https://apt.usql.app/usql.gpg
    echo 'deb [signed-by=/etc/apt/keyrings/usql.gpg] https://apt.usql.app stable main' \
      | sudo tee /etc/apt/sources.list.d/usql.list
    sudo apt update
    sudo apt install usql

### Status

Done on 2026-12-07. The repository at apt.usql.app serves the packages of
v0.21.4, v0.21.5 and v0.21.6, for amd64 and arm64.

`.github/workflows/apt.yml` and `.github/apt/nfpm.yaml` build it. The workflow
builds a package with nFPM from each `usql_static` archive. It writes the
index with apt-ftparchive from the last three releases, and signs it. It
publishes `usql.gpg` from the signing key, and uploads the repository to R2.
So it uses apt-ftparchive and not aptly or reprepro, as the steps below
suggested.

The bucket is `usql-apt` in Cloudflare R2, with the custom domain
apt.usql.app. The Terraform of the bucket is in `xo/infra`. The signing key
is RSA 4096, signs only, and does not expire. Its fingerprint is
`4C6300F4960A98D408109437FB6FCA29DBB4FBA2`, and the install page of usql.app
shows it. The repository variable `APT_ENABLED` is `true`, and these secrets
of `xo/usql` hold the key and the credentials of the bucket:

- `APT_GPG_PRIVATE_KEY`
- `APT_GPG_PASSPHRASE`
- `R2_ACCOUNT_ID`
- `R2_ACCESS_KEY_ID`
- `R2_SECRET_ACCESS_KEY`
- `R2_BUCKET`

The first run stopped on the empty bucket. R2 did not answer `KeyCount` 0,
so the check tried to download an index that did not exist. 671deab counts
the objects whose key is the index instead. The run after it published.

Tested on 2026-12-07 in an Ubuntu 24.04 container on amd64, with the steps at
the top of this item. apt reported no warning. `apt install usql` installed
0.21.6, which ran a query on SQLite. apt upgraded 0.21.5 to 0.21.6, and
`apt remove` removed `/usr/bin/usql`. The index files and `usql.gpg` are
served with `Cache-Control: no-cache`, and Cloudflare does not cache them.

### Build the package from the static binary

Package the binaries of `usql_static`, which `build.sh -s` makes for amd64
and arm64. The other Linux binaries link to libicu and unixODBC, whose
package names differ in each release of Debian and Ubuntu. A package of
them needs a separate build for each release. A static binary needs one
package for each architecture, and that package installs on every release.
32 bit arm has no static build, so it gets no package.

The package installs `/usr/bin/usql` and the license, and depends on nothing.
A tool such as nFPM builds it from the binary and a short configuration,
with no Debian build system.

### Host it on Cloudflare R2, not on GitHub Pages

GitHub Pages can serve an apt repository, because a repository is only
static files. It is not used here, for four reasons:

1. A Pages site can hold about 1 GB. One release of usql has Linux archives
   of 69 MB for amd64 and 47 MB for arm64, as measured on v0.21.6, so the
   site could hold only a few releases.
2. Pages has a soft limit of 100 GB of traffic each month. At about 50 MB for
   each download, that is about 2,000 installs.
3. Each deploy of Pages publishes the whole site again. Every change to the
   pages of usql.app would publish every package again.
4. Pages cannot redirect. The `Filename` of an apt index is a path under the
   repository, so the packages cannot stay on the release page of GitHub.

The DNS of usql.app is on Cloudflare. An R2 bucket with the custom domain
`apt.usql.app` serves the repository, and R2 charges nothing for downloads.
usql.app documents the setup and holds no package.

### Publish from a workflow

Add a workflow, `apt.yml`, that works as `aur.yml` and `homebrew.yml` do. It
runs on a schedule and reads the latest published release, so a release
event that does not arrive does not leave the repository behind (D7). A run
that finds the repository current changes nothing. For a new release, it:

1. Downloads the `usql_static` archives of amd64 and arm64 from the release.
2. Builds a package from each.
3. Adds them to the repository with a tool such as aptly or reprepro, and
   keeps the packages of the last few releases.
4. Signs `InRelease` and `Release.gpg` with the key of the repository.
5. Uploads the changed files to the bucket.

### What a maintainer must do

1. Make the R2 bucket, and connect `apt.usql.app` to it.
2. Make a signing key for the repository only, with no other use. Store the
   private key and the R2 credentials as secrets of `xo/usql`.
3. Write the fingerprint of the key on the install page of usql.app. The
   workflow publishes the public key as `usql.gpg`.

### Other hosts

Cloudsmith hosts apt repositories and is free for open source projects. It
removes the bucket and the signing from this work, and adds an outside
account. A Launchpad PPA serves Ubuntu only. It builds from source with no
network, so it needs the Go modules vendored.

## W87. Answer scanner reports with govulncheck, OpenVEX and a security policy: Done

Status: done on 2026-11-29. Parts 1, 2 and 3 below are done. The maintainer
turned on the private vulnerability reporting of GitHub in the settings of
`xo/usql` on 2026-12-26.

- `docs/SECURITY.md` is the policy of part 3. A report goes through the
  private vulnerability reporting of GitHub, at
  <https://github.com/xo/usql/security/advisories/new>. Only the latest
  release gets a fix. The policy says how usql checks its modules with
  `govulncheck` and the VEX file of each release. `AGENTS.md` has a row for
  it.

Progress, 2026-11-29: parts 1 and 2 below are done.

- `.github/workflows/vuln.yml` runs `govulncheck` on each push, on each pull
  request and once a day. It fails only for a known vulnerability in code
  that usql calls. It found none on 2026-11-29.
- Each release attaches `usql-VERSION.vex.json`, an OpenVEX document that
  `govulncheck` writes in `.github/workflows/release.yml`.

Decided on 2026-11-29: the security policy of part 3 goes in
`docs/SECURITY.md`, and a report goes through the private vulnerability
reporting of GitHub.

Source: W4b, carried over when W4 closed on 2026-11-29.

A scanner reads `go.mod` from the build information of the binary and does
not check whether usql calls the code it flags. So a compliance gate can block
usql for a module that it never calls. `govulncheck` checks the calls. On
2026-09-23 it found nothing that usql reaches. Three parts are left:

1. Run `govulncheck` in CI, and publish its output with each release. Then the
   answer is a file that anyone can read.
2. Publish an OpenVEX document with each release. It marks each finding that
   usql does not reach as `not_affected`, and a scanner that reads VEX then
   drops the finding.
3. Write a security policy. It says that usql checks vulnerabilities with
   `govulncheck`, and that a finding in a module that usql does not call is
   ordinary maintenance of the dependencies. It also says where a report goes,
   because the repository takes no issues. GitHub reads the policy from
   `docs/SECURITY.md`. Hard rule 11 keeps it out of the root, and the policy
   needs a row in the table of `AGENTS.md`.

W4b also asked for an issue template for vulnerability reports. That part is
dropped, because issues are switched off on `xo/usql`.

Keep taking the updates of the dependencies. They clear most scanners with no
further work.

## W88. Test the dump round trip on dbmeta's dump fixture

Source: the maintainer decided on 2026-11-29, when W82 closed. W82 left open
where the test of the round trip lives.

usql gets a test that runs the round trip of W82 on dbmeta's dump fixture.
It loads the fixture, dumps it with usql, loads the dump into an empty
database, and compares the two. It compares the values of the rows and
dbmeta's snapshots of the two databases, and not the count of the rows of
each table, which `TestDump` in `drivers/dump_test.go` compares today.

The test is opt in. It reads the URL of the database from `USQL_TEST_URL`,
as the tests of `drivers/dbrun_test.go` do, and skips when it is not set
(hard rule 6). It starts no database. `dbrun fixture dump <selector>` builds
the fixture (hard rule 7).

Built on 2026-11-30, for PostgreSQL:

- `TestDumpFixture` in `drivers/dump_test.go` opens the database `dump` that
  dbrun fixture dump makes on the server of `USQL_TEST_URL`. It skips when
  the server has no such database, or when the database has no table.
- It dumps the fixture with usql, makes the database `usql_dump_fixture`,
  loads the dump into it as `usql -f` does, and drops it at the end.
- It compares dbmeta's snapshot of the two databases, as JSON, with the
  list of skipped objects left out. It also compares the rows of each
  table, by their values. The rows of a table are read with dbmeta's
  `SelectAll`, written as text and sorted, so that a table with no key
  compares in any order. A partition is not read alone, because its parent
  reads its rows.
- On postgres-18 the test passed. The snapshots are the same, and the rows
  of every table are the same.

What is left:

1. The test runs only on PostgreSQL. `fixtureDatabases` in
   `drivers/dump_test.go` names the database of the fixture for each
   dialect. On SQL Server the fixture is also the database `dump`, but no
   run has checked the test there. On MySQL and MariaDB the fixture is two
   databases, and on Oracle two users, which one dump of usql does not
   hold. On SQLite and DuckDB the fixture is a file in the directory of
   dbrun.
2. Comparisons 3 and 4 of dbmeta's D291 are not built: the dump of the copy
   against the dump of the source, and what each object does.
3. Fixed on 2026-11-30. A dump with `-schema-only` of the fixture did not
   load on PostgreSQL. `skip` in `dump/dump.go` counted every statement of
   the kind `setting` as data, so the dump left out `SET
   check_function_bodies = false`. PostgreSQL then checked the body of
   `core.people_count`, a function of LANGUAGE sql, before the table
   `core.people` existed, and failed. Now `skip` follows the stage that
   dbmeta gives a setting. The settings at the start of the script are kept
   with either option, as pg_dump keeps them. The settings around the rows
   go with the rows, and the settings of a schema, a routine and the schema
   in use go with the schema. `TestSkip` checks it. On 2026-11-30 the
   dump with `-schema-only` of the fixture loaded into an empty database on
   PostgreSQL 18.
4. A dump with `-data-only` of the fixture does not load into the database
   that the dump with `-schema-only` made. The foreign keys of `parent_a`
   and `parent_b` point at each other, and they are in place before the
   rows. pg_dump has the same limit: it warns about the cycle, and says
   that the restore needs `--disable-triggers`. usql gives no warning.

## W89. Drivers that write global process state leave the default build

Source: the maintainer decided on 2026-11-29. `TestNoDriverWritesProcessState`
of W20 found five drivers that write global process state from `init()`,
which hard rule 9 of AGENTS.md forbids.

| Driver | What its `init()` does |
| --- | --- |
| voltdb | `github.com/VoltDB/voltdb-client-go/voltdbclient` calls `log.SetFlags(log.Lshortfile)`, which changes the flags of the standard logger. |
| saphana | `github.com/SAP/go-hdb/driver` defines the flags `-hdb.protTrace` and `-hdb.sqlTrace` on `flag.CommandLine`. |
| chai | It imports pebble, which imports `github.com/prometheus/client_golang`, which imports `expvar`. `expvar` adds the route `/debug/vars` to `http.DefaultServeMux`. |
| ydb | It imports `google.golang.org/grpc`, which imports `golang.org/x/net/trace`. That package adds the routes `/debug/requests` and `/debug/events` to `http.DefaultServeMux`. The build tag `grpcnotrace` removes them. |
| flightsql | The same as ydb, through `google.golang.org/grpc`. |

What the maintainer decided:

1. Each of the five leaves the default build and the release. Only its own
   build tag links it.
2. Each problem is reported to the upstream project of the driver.
3. If the problem of a driver is not fixed by 2027-02-28, the driver is
   removed from usql. Its scheme is then removed from dburl.

Until a driver leaves the default build, `processStateExemptions` in
`globalstate_test.go` holds its findings.

Built on 2026-11-29:

- `optInDrivers` in `gen.go` lists chai, flightsql, saphana, voltdb and ydb.
  saphana registers as `hdb`. Each entry gives its reason, and the removal
  date 2027-02-28.
- `gen.go` writes the build constraint `<tag> && !no_<tag>` for each of
  them. So a build links one only when it names its tag, and
  `-tags 'no_drivers voltdb'` links voltdb alone.
- The default build and every release build of `build.sh` link none of the
  five.
- The README marks their rows with ‡. `usql voltdb://...` prints a hint to
  run `go install -tags voltdb`.
- Hard rule 10 of `AGENTS.md` names the opt-in drivers as its second
  exception.

The faults, in the versions that usql requires:

- voltdb-client-go v1.0.18 calls `log.SetFlags(log.Lshortfile)` in
  `node_conn.go`.
- SAP/go-hdb v1.23.1 defines `-hdb.protTrace` and `-hdb.sqlTrace` in
  `driver/trace.go`. Its issue 85 reported this in 2021.
- grpc v1.85.0 imports `golang.org/x/net/trace` v0.63.0, for ydb and
  flightsql. The build tag `grpcnotrace` of grpc removes the import. A build
  of usql with `-tags 'ydb grpcnotrace'` is clean, but the test then reports
  two exemptions that are not needed.
- chai v0.18.0 imports cockroachdb/pebble/v2 v2.1.7, which imports
  prometheus/client_golang v1.25.0. Its package `prometheus` imports
  `expvar` only for the deprecated `NewExpvarCollector`, and `expvar` adds
  `/debug/vars`.

The reports went to voltdb-client-go, go-hdb and client_golang on
2026-11-30:

- https://github.com/VoltDB/voltdb-client-go/issues/91
- https://github.com/SAP/go-hdb/issues/199
- https://github.com/prometheus/client_golang/issues/2247

None goes to grpc.

Status of the reports on 2026-12-02:

- voltdb-client-go v1.0.19 fixed its fault. It no longer calls
  `log.SetFlags`, and `TestNoDriverWritesProcessState` finds nothing in a
  build that links it. usql moved `go.mod` to v1.0.19, and voltdb is in the
  default build again.
- go-hdb v1.23.2 marks the two flags as deprecated, but still defines them
  by default until Go 1.28. Its build tag `go_hdb_compat_go1_28` leaves them
  out, and a build of usql with `-tags 'saphana go_hdb_compat_go1_28'` finds
  nothing. Its default build is not fixed. The maintainer decided on
  2026-12-02 that saphana stays opt-in until Go 1.28, and then returns to
  the default build. usql does not add the tag of go-hdb to its builds. If
  Go 1.28 is not out by 2027-02-28, a maintainer decides what happens to
  saphana on that date.
- client_golang issue 2247 is open, with no reply.

What is left:

1. When an upstream release fixes a fault, move `go.mod` to that release.
   Then remove the entry of the driver in `optInDrivers` and its exemption in
   `globalstate_test.go`.
2. On 2027-02-28, remove each driver that is still opt-in, and remove its
   scheme from dburl.

Check by hand, because no CI job runs it:

    go test -tags 'chai flightsql saphana voltdb ydb' -run TestNoDriverWritesProcessState .

A known limit, which was there before this item: in a build of one driver
that dbmeta has no model for, `TestEveryDriverReadsThroughDbmeta` fails with
"no driver reads through dbmeta, so this guards nothing". A build with
`-tags 'no_drivers voltdb'` shows it, and so does one with
`-tags 'no_drivers csvq'`.

## W90. Share the history and editor stanzas of config.yaml with hail: Done

Source: the maintainer asked on 2026-11-30 that usql take the `history` and
`editor` stanzas of hail's `config.yaml`, with the same keys and behavior, so
that both projects agree on them. hail (`github.com/xo/hail`) is a shell in
pure Go that uses rline and transit. Its keys are in its `env/config.go`, and
its D27 and D33 record them.

The keys:

| Key | What it sets |
| --- | --- |
| `history.file` | The history file. usql's default is `history` in its state directory, and `USQL_HISTORY` still wins over it |
| `history.size` | The lines kept in the history. A negative number keeps all of them, and 0 keeps none |
| `history.file_size` | The lines kept in the history file, with the same meanings |
| `history.control` | A list of `ignorespace`, `ignoredups`, `ignoreboth` and `erasedups`, as bash's HISTCONTROL |
| `history.ignore` | A list of bash patterns, as bash's HISTIGNORE |
| `editor.vi` | Edit in vi mode |
| `editor.color` | Color the line as it is typed. The default is true |
| `editor.style` | The style of the colors: the name of a style of transit, or the path of a style file in transit's JSON form. A relative path is relative to the directory of `config.yaml`. The default is onedark |
| `editor.styles` | The style of one kind of word, by the capture name of the grammar, over `editor.style` |
| `editor.bindings` | Key bindings, as the lines of an inputrc file, read after the inputrc file of the user |

The maintainer decided on 2026-11-30:

1. The code that both projects share is a module of rline, such as
   `github.com/xo/rline/config`, with a go.mod of its own, so that the core of
   rline does not import transit. It holds the types of the two stanzas,
   their defaults and checks, the loading of a style by name or by path, and
   the function that turns the stanzas into options of rline.
2. rline builds the behavior of `history.control`, `history.ignore` and
   `history.file_size`, because usql has no shell to apply them, as hail
   does.
3. `config.yaml` wins over the inputrc file of the user. `editor.vi` and
   `editor.bindings` apply after it.
4. `history` and `editor` are sections of D6. `\config` and `-O` set and
   show their keys by the full name, such as `editor.style`. They get no meta
   command of their own.
5. usql removes the settings `syntax_hl`, `syntax_hl_style`,
   `syntax_hl_format` and `syntax_hl_override_bg`. The release notes say
   how each one moves. A setting with the old name gets the warning of a
   setting that does not exist.
6. `usql.editor` stays the external editor of `\e`, from `EDITOR`. The
   documentation says how it differs from the section `editor`.
7. psql's variables `HISTFILE`, `HISTSIZE` and `HISTCONTROL` stay plain
   variables. Only the section `history` sets the history.
8. `\? styles` stays, as help and not as a setting. Tab completes a style
   after `\config editor.style`. usql adds no option such as hail's
   `--list-styles`.

The maintainer approved the request in rline on 2026-11-30, and chose:

- The module `github.com/xo/rline/config` has a go.mod of its own, depends on
  transit, and is released with tags of the form `config/vX.Y.Z`.
- With no `history.control`, the history keeps every line, as bash does when
  HISTCONTROL is not set. This applies to usql too. Today rline moves a line
  that repeats to the end, so after the change a user who wants no repeats
  under Up sets `ignoredups` or `erasedups`. psql also keeps every line when
  HISTCONTROL is not set.
- rline gets the option `WithInputrcLines`, which it reads after the inputrc
  file of the user, and the module writes `editor.vi: true` as `set
  editing-mode vi` at the end of those lines.
- `history.ignore` waits for a package of bash's patterns that rline can
  import without a second copy of the matching and without a loop of
  imports. rline asked hail which of its packages fits.

What is left:

1. rline builds the module and the history behavior, and releases them. usql
   asked rline on 2026-11-30.
2. usql moves to the module. The output of `\p`, `\sv` and `\sf` and the
   highlighting of the input take their colors from the section `editor`. The
   depth of color that `syntax_hl_format` set comes from the terminal, as
   rline finds it.
3. The documents: the README, usqlrc(5), D6, the release notes, and the
   examples of the README that show the old settings.

### Status

Started on 2026-12-03. rline released v0.16.0 and `github.com/xo/rline/config`
v0.1.0 that day, which finishes step 1. usql requires both. Step 2 is done:
`env/line.go` holds the two sections, `run.go` gives their options to rline,
and the highlighter reads `editor` each time that it draws. The settings
`syntax_hl`, `syntax_hl_style`, `syntax_hl_format` and `syntax_hl_override_bg`
are gone. Step 3 is done. `go run gen.go -examples` wrote the blocks `uset`
and `syntax-highlighting` of the README again, on the SQL Server of dbrun.

The agent made four choices that the decisions above left open:

1. usql sets the history when the line editor starts, and `\config` refuses
   a key of `history` in a session, `history.file` too. rline has no way to
   change those options after `New`. `SetHistoryFile` changes the file but
   does not read it. usql asked rline on 2026-12-03 whether a session can
   change them.
2. A change of `editor` in a session applies at once. `editor.color`,
   `editor.style` and `editor.styles` reach the highlighter the next time
   that it draws. `editor.vi` and `editor.bindings` go to rline's
   `ParseAndBind`. A binding that a new value of `editor.bindings` leaves
   out stays bound until usql exits.
3. `\config` and `-O` give a list key one value, as in
   `-O history.control=ignoreboth:erasedups`, which rline/config splits at the
   colons as bash does. `editor.styles.NAME` sets one entry of the map, and
   `editor.styles` with a value is an error. `-O editor.vi` with no value
   turns a Boolean key on.
4. rline/config looks a capture up in the style with no grammar, so it loses
   the colors that transit v0.8.0 gives one grammar, such as
   `keyword.postgres` in onedark. The highlighter asks rline/config only for
   an entry of `editor.styles`, and asks the style itself for the others,
   with the grammar of the capture. The text of `\p`, `\sv` and `\sf` takes
   the depth of its colors from `COLORTERM`, `TERM` and `NO_COLOR`, because
   rline does not give the palette that it found. usql asked rline on
   2026-12-03 for `Styles.SpecLanguage` and `Session.Palette`, which would
   remove both.

On 2026-12-03 the maintainer accepted the three requests to rline (its
backlog items 153 to 155). rline v0.17.0 and rline/config v0.2.0 released
them the same day, and usql requires both. The highlighter asks
`Styles.SpecLanguage` for the style of each capture, with its grammar, and
has no walk of `editor.styles` of its own. `\p`, `\sv` and `\sf` write the
colors of `Session.Palette`, which is `PaletteMono` when color is off, in
place of a depth from `COLORTERM`. From rline v0.18.0, `ansi.SpecSGR` writes
them, so a style of rline in `editor.styles` colors that text too.
`\config` changes a key of `history` in a
session through `Session.Set`, and a new `history.file` reads that file. That
answers choices 1 and 4. The maintainer confirmed choices 2 and 3 on
2026-12-25, which closes this item.

## W91. Publish an RPM package repository at rpm.usql.app: Done

Source: asked on 2026-12-07, after the apt repository of W86 went live.

RHEL, CentOS Stream, Rocky, Alma, Oracle Linux, Fedora, Amazon Linux and
openSUSE users have no package today. The goal is that they install usql
with dnf or zypper, and that it upgrades usql:

    sudo curl -fsSLo /etc/yum.repos.d/usql.repo https://rpm.usql.app/usql.repo
    sudo dnf install usql

### The design

It follows W86, with three differences:

1. nFPM builds an RPM package from each `usql_static` archive, with
   `.github/rpm/nfpm.yaml`. The package installs `/usr/bin/usql` and the
   license in `/usr/share/licenses/usql`, depends on nothing, and is
   compressed with xz. createrepo_c writes the index in `repodata/`.
2. RPM signs twice. nFPM signs each package, and the workflow signs
   `repodata/repomd.xml` as `repomd.xml.asc`, which dnf reads when the repo
   file sets `repo_gpgcheck=1`. Both use the key of the apt repository,
   `4C6300F4960A98D408109437FB6FCA29DBB4FBA2`, with SHA-256 or SHA-512,
   which RHEL 9 and 10 accept. The maintainer chose one key on 2026-12-07,
   so that a user checks one fingerprint.
3. The signature of a package holds the time it was made, so a package
   built again is a new file with a new checksum. The workflow keeps the
   packages that the bucket holds, and builds only the ones that are
   missing. The apt workflow builds every package again on each run.

The bucket is `usql-rpm` in Cloudflare R2, with the custom domain
rpm.usql.app, next to `usql-apt`. The Terraform is in `xo/infra`. It holds
`usql.repo`, `usql.asc`, `repodata/` and `packages/`. The workflow uploads
the repo file, the key and the index with `Cache-Control: no-cache`.

### Status

Done on 2026-12-07. The repository at rpm.usql.app serves the packages of
v0.21.4, v0.21.5 and v0.21.6, for x86_64 and aarch64.

`.github/workflows/rpm.yml` runs every 12 hours, at minute 53, and when it
is run by hand. The repository variable `RPM_ENABLED` is `true`. It reads `R2_ACCOUNT_ID`, `APT_GPG_PRIVATE_KEY` and
`APT_GPG_PASSPHRASE`, and these secrets of `xo/usql`, which exist since
2026-12-07:

- `R2_RPM_ACCESS_KEY_ID`
- `R2_RPM_SECRET_ACCESS_KEY`
- `R2_RPM_BUCKET`

On 2026-12-07 the steps of the workflow ran in an Ubuntu 24.04 container,
with a throwaway key and a directory in place of the bucket. They built and
signed the six packages of v0.21.4, v0.21.5 and v0.21.6, and `rpm
--checksig` passed on each. A second run found the repository current. A
forced run kept all six packages unchanged. A run with `KEEP` at 2 removed
0.21.4 from the index and from the bucket.

The repository that those steps wrote was then tested from a directory, with
`repo_gpgcheck=1`, on Rocky Linux 8, 9 and 10, AlmaLinux 10, CentOS Stream
10, Oracle Linux 9, Fedora 45, Amazon Linux 2023 and openSUSE Leap 16.1, on
x86_64. On each, dnf or zypper imported the key, installed 0.21.6, which ran
a query on SQLite, downgraded to 0.21.5, upgraded to 0.21.6, and removed
`/usr/bin/usql`. These cover dnf 4.7 to 4.20, dnf5 and zypper. rpm on Rocky
8 and 9 and Oracle 9 shows the time of the signature as 1970, and accepts
the signature. Newer rpm shows the time that nFPM signed the package.

The first run of the workflow, on 2026-12-07, built and signed the six
packages, and `rpm --checksig` passed on each. rpm.usql.app serves
`repodata/`, `usql.repo` and `usql.asc` with `Cache-Control: no-cache`, and
Cloudflare does not cache them, so the zone needs no cache rule. The steps
of the install page then installed usql over HTTPS on Rocky Linux 9, Fedora
45 and openSUSE Leap 16.1. dnf showed the fingerprint
`4C6300F4960A98D408109437FB6FCA29DBB4FBA2` before it imported the key.

## W92. Sign the Windows and macOS binaries of a release

Source: asked on 2026-12-09, after SignPath Foundation accepted usql and the
maintainer enrolled in the Apple Developer Program.

Windows and macOS warn about a program that has no signature. The goal is
that SignPath Foundation signs `usql.exe`, and that the macOS binaries have a
Developer ID signature and are notarized by Apple.

### The design

The Release workflow builds and packs each binary as before. When signing is
on, it signs the binary, then runs `build.sh -p`, which packs the binary of
that build again, with its man pages and the license.

Windows:

1. `build.sh` runs go-winres v0.3.3 before `go build` on Windows. It writes
   `rsrc_windows_amd64.syso`, a version resource with the product name
   `usql`, the version, the file description and the copyright line of
   `LICENSE`. SignPath Foundation requires that resource. `build.sh`
   removes the file when it exits, and `.gitignore` ignores it.
2. The workflow uploads `usql.exe` as the artifact `unsigned-windows`, and
   `signpath/github-action-submit-signing-request@v3` sends it to the
   project `usql`, the signing policy `release-signing` and the artifact
   configuration `release`. It passes the version as the parameter
   `version`.
3. The step waits for up to 4 hours, because an approver approves each
   request in SignPath. It then makes sure that `Get-AuthenticodeSignature`
   reports `Valid`.
4. `.signpath/policies/usql/release-signing.yml` lets SignPath sign only a
   binary from a runner that GitHub hosts.
5. The notes of a release end with the attribution and a link to the code
   signing policy, which the terms of SignPath Foundation require. The page
   is `project/code-signing-policy` in usql-site. The home page, the
   install page and `README.md` link to it.

macOS:

1. `.github/scripts/sign-macos.sh` imports the certificate into a keychain
   of its own, signs with the hardened runtime, a secure timestamp and the
   identifier `app.usql.usql`, and sends a zip of the binary to
   `notarytool`. It fails unless the status is `Accepted`, because
   `notarytool submit --wait` exits with 0 for `Invalid`. It deletes the
   keychain when it exits.
2. The workflow runs it on the amd64 and arm64 binaries, and on the
   universal binary after `lipo`.
3. Apple cannot staple a ticket to a bare binary, so macOS checks the
   notarization online the first time the binary runs.

### Status

The maintainer decided on 2026-12-18 that v0.22.0 ships with no signature,
and that signing is for v0.23.0. On 2026-12-16 the CSR of the production
certificate of SignPath Foundation was pending.

The workflow, `build.sh`, the script and the policy file are written. Each
kind of signing is off until its variable is `true`. On 2026-12-09
`build.sh -p` packed a Linux build again, and refused a version with no
build. actionlint found no new error.

SignPath Foundation set up the project `usql`, with the GitHub.com trusted
build system and the signing policies `release-signing` and `test-signing`.
`release-signing` has no certificate, and SignPath shows it as invalid, until
the foundation reviews a test signing and orders the production certificate.
`test-signing` signs with a self-signed test certificate, and needs no
approval.

The maintainer set up the rest on 2026-12-09:

1. The artifact configuration `release`, next to the default one, which
   takes a bare `.exe` and does not fit the zip that GitHub sends:

       <artifact-configuration xmlns="http://signpath.io/artifact-configuration/v1">
         <parameters>
           <parameter name="version" required="true" />
         </parameters>
         <zip-file>
           <pe-file path="usql.exe" product-name="usql" product-version="${version}">
             <authenticode-sign />
           </pe-file>
         </zip-file>
       </artifact-configuration>

2. The secret `SIGNPATH_API_TOKEN` and the variable
   `SIGNPATH_ORGANIZATION_ID` in `xo/usql`.
3. The SignPath GitHub App, on `xo/usql` only. The connector needs it to
   read the artifact. Without it, a request fails with "Failed to retrieve
   GitHub App token". The app holds `administration` and
   `organization_administration` write, and no permission on members.

The workflow `.github/workflows/signpath-test.yml` is run by hand. It builds a
Windows binary with no driver, has `test-signing` sign it with the action of
the Release workflow, and keeps the signed binary as the artifact
`signed-windows`. Its run 48172083339 on 2026-12-09 passed. SignPath completed
request `37021295-d7da-4862-a62a-c61b0248a14e` in 10 seconds. The binary is
signed by "Test certificate for 'usql [OSS]'", which Windows reports as
`UnknownError`, because the test root is not trusted. go-winres wrote the
product name `usql`, the version `0.0.0-signtest` and the file description,
and SignPath accepted them under the artifact configuration `release`.

What is left for a maintainer, in SignPath:

1. Send the link of run 48172083339 to SignPath Foundation, to ask for the
   production certificate.
2. When `release-signing` has the certificate, set the variable
   `SIGNPATH_ENABLED` to `true`. The first tag after that tests the
   approval of `release-signing`.

What is left for a maintainer, for Apple:

1. Make a Developer ID Application certificate, and export it with its key
   as a `.p12` file with a password.
2. Make an app-specific password for the Apple ID, at account.apple.com.
3. In `xo/usql`, set these secrets: `APPLE_CERTIFICATE_P12`, the `.p12`
   file as base64, `APPLE_CERTIFICATE_PASSWORD`, `APPLE_SIGNING_IDENTITY`,
   such as `Developer ID Application: NAME (TEAMID)`, `APPLE_ID`,
   `APPLE_APP_PASSWORD` and `APPLE_TEAM_ID`.
4. Set the variable `APPLE_SIGNING_ENABLED` to `true`.

The first tag after that tests both. Its release must hold a
`usql.exe` that Windows shows as signed by SignPath Foundation, and macOS
binaries for which `spctl -a -vv -t install` reports `Notarized Developer
ID`.


## W93. Link a grammar and a dbmeta model only with its driver: Done

Status: done in usql on 2026-12-11. The size of the grammars is left to
transit, under "What is left" below.

Source: the maintainer asked on 2026-12-11 why a build with `no_drivers` is
so large, and decided that a build links a grammar and a model only with a
driver that needs it.

### What was measured

A stripped build with `no_drivers` was 47,997,191 bytes (45.8 MiB), with
go1.27.4 on linux/amd64. The named symbols of the build covered only 13 MB
of it. The rest was mostly one block of data with no symbol name.

Each part was measured as what it adds to a stripped program that imports
little else:

| Part | Adds |
| --- | --- |
| The 15 grammars of transit that `highlight` imported | 23.3 MB |
| `github.com/xo/dbmeta/all`, every model of dbmeta | 8.3 MB |
| `github.com/xo/ox` | 2.6 MB |
| `github.com/xo/dbfwd/k8s` | 2.1 MB |
| `github.com/xo/dbmeta/dump` | 1.7 MB |

The grammars, from the largest: surrealdb 5.0 MB, neo4j 4.7, oracle 3.2,
ydb 3.1, postgres 2.0, clickhouse 1.8, sqlserver 1.5, duckdb 1.2, sql 1.2,
trino 1.0, mysql 0.9, sqlite3 0.6, cql 0.4, plpgsql 0.4 and usql 0.3. Their
parse tables and lex tables are Go slices and strings. 12.9 MB of them were
the block with no name, and gzip made that block 1.1 MB.

`highlight/dialect.go` imported every grammar, and `drivers`,
`metacmd/describe` and `dump` imported `github.com/xo/dbmeta/all`, with no
build tag. So `no_drivers` could leave out none of them.

### What changed

- `highlight` is a registry. `Register` gives a grammar to dialects, and
  `RegisterEmbedded` gives one to the code in a string of SQL, such as
  PL/pgSQL. A dialect with no grammar is plain, and has no keywords for the
  completer.
- The table `grammars` in `gen.go` matches a dialect to a grammar, as the
  switch in `highlight` did. A dialect not in the table gets the generic SQL
  grammar.
- `gen.go` finds the package under `models` of dbmeta that registers each
  dialect, from the source of the dbmeta module that `go.mod` pins.
- The file of each driver in `internal` imports the model and the grammar of
  each dialect of the driver, and registers the grammar. A tag-only driver
  takes the dialects of the drivers that it replaces.
- No package imports `github.com/xo/dbmeta/all` any more. The tests of
  `drivers`, `drivers/duckdb`, `dump` and `handler` import it. The tests of
  the root package do not, so `TestEveryDriverReadsThroughDbmeta` sees only
  the models that the drivers link. The count of dialects with types in
  `docs/RELEASE.md` is about dbmeta, so its check moved to
  `handler/models_test.go`.
- `gen.go` writes `highlight/grammars_test.go`, which registers every grammar
  for the tests of `highlight`.
- `--dump --target` names a target whose model the build does not have in its
  error.
- `size.sh` builds each driver alone too, and splits the build with no driver
  by module.
- Hard rule 14 in `AGENTS.md` keeps a model and a grammar out of every other
  import.

After the change, stripped, with go1.27.4 on linux/amd64:

| Build | Bytes | MiB |
| --- | --- | --- |
| `no_drivers` | 17,801,479 | 17.0 |
| `no_drivers sqlite3` | 19,880,144 | 19.0 |
| `no_drivers pgx` | 25,624,839 | 24.4 |
| no tags | 164,122,344 | 156.5 |

The build with no tags still links every grammar and every model, except
those of the opt-in drivers saphana and ydb. Before a connection, a build
with no PostgreSQL driver colors no SQL, because the grammar of PostgreSQL
colored it before.

### What is left

The size of the grammars belongs to transit. On 2026-12-11 transit wrote D154
as Proposed, for its maintainer. Tables compressed with compress/flate, and
unpacked once in `Language()`, would make the 15 grammars about 1.9 MB,
against about 23.6 MB. The cost is a copy of each language that a program
uses on the heap, up to 4.8 MB for SurrealQL, and up to 2.7 ms on the first
call. Forms of the tables that are read in place save about 5.5 MB at most.
The grammar of Neo4j is large mostly for its lex table, which repeats the same
ranges of Unicode in each lex state.

When transit releases a change, move `go.mod` to it, run `./size.sh`, and
record the result here.

transit released D154 and D155 in v0.9.0 on 2026-12-12. D154 writes the
tables of each grammar as one compressed string, which `Language()` unpacks
at its first call. D155 replaced the grammars of CQL, Neo4j, SurrealQL, YDB
and Oracle with small grammars that xo writes. usql uses the queries of
transit for them, so no query of usql changed. "The measurement of
2026-12-12" below has the result.

The import of every model and every grammar in a program that also imports
`cli` makes the build with `no_drivers` 23.9 MiB, against 17.1 MiB without
them. With transit v0.8.2 the same import made it 45.8 MiB.

### The measurement of 2026-12-11

`./size.sh` after the change, with go1.27.4 on linux/amd64. "Added" is what a
driver adds to the build with no driver, with its model and its grammar.
"Saved" is what leaving it out of the build with every driver saves.

    build with every driver: 156.7 MiB, stripped
    build with no driver: 17.0 MiB, stripped

     MiB added   MiB saved  driver or feature
          74.6        74.5  duckdb
          13.8        13.5  charts
           8.0         6.3  oracle
           7.5         3.3  pgx
           7.0         5.0  surrealdb
           6.9         4.4  sqlserver
           6.6         4.6  neo4j
           5.8         2.9  csvq
           4.5         0.1  cratedb
           4.4         0.1  cockroachdb
           4.3         0.4  libpq
           4.2         3.7  moderncsqlite
           4.0         0.1  redshift
           3.8         1.8  clickhouse

The other 39 drivers each add from 1.2 to 3.6 MiB. Most of them are drivers
of dbimp, which share one module and the generic grammar. Leaving one of
those out saves 0.5 MiB or less.

           MiB  module, in the build with no driver
           7.7  (no symbol: the tables of the runtime, and data with no name)
           4.5  std
           1.0  github.com/xo/usql
           0.9  github.com/xo/dbmeta
           0.8  golang.org/x/text
           0.4  github.com/xo/ox

Every other module of that build is 0.3 MiB or less.

### The measurement of 2026-12-12

`./size.sh` with transit v0.9.0, with go1.27.5 on linux/amd64. The build
with no driver did not change, because it links no grammar.

    build with every driver: 137.8 MiB, stripped
    build with no driver: 17.1 MiB, stripped

     MiB added   MiB saved  driver or feature
          73.7        73.7  duckdb
          13.8        13.5  charts
           5.9         3.4  sqlserver
           5.9         3.3  pgx
           5.1         3.4  oracle
           5.0         2.8  csvq
           4.0         3.7  moderncsqlite
           3.0         1.4  cassandra
           2.3         0.3  surrealdb
           2.3         0.2  neo4j

Every other driver adds from 0.4 to 2.9 MiB. On 2026-12-11, oracle added
8.0 MiB, surrealdb 7.0 MiB and neo4j 6.6 MiB.

## W94. The files and the programs of the caller of Main: Done

Source: on 2026-12-12 the maintainer said that the browser demo felt
completely broken, and asked that usql do what hail did for its browser
build. hail gave its page the files of a Linux system and a user (hail's
W135 and W136).

Before, in the demo on usql.app, `\!` failed with `no SHELL available`,
and `\cd`, `\o FILE` and `\w` failed with `not implemented on js`. usql
reached files and programs through `os` and `os/exec`, which reach none in
a browser. W84 named the fix: an interface of usql's own for files, and one
that runs a program.

What changed:

- `env/system.go` holds the interface `Files`, for the files that usql
  reads and writes, and `Runner`, which runs a program and finds one on the
  path. Their defaults are the files and the programs of the process, so
  that the binary does as before. Every file and program of usql goes
  through them: `\i`, `\o`, `\w`, `\s`, `\cd`, `\!`, `\e`, a backtick,
  `\o |`, `-o`, `--dump` to a file, `\chart file=`, the completion of a
  file name, `config.yaml`, `init.sql` and the password command.
- `cli.Config` gives them, in the fields `Files` and `Runner` (D9). `Main`
  also gives `Stdin`, `Stdout` and `Stderr` to the shell of `\!` and to the
  editor, where they used the streams of the process.
- `\cd` changes the directory of `Files`, and a program starts in it. In
  the process, it is still the directory of the process.
- A dump that `Spool` holds stays in memory where `Files` is not the files
  of the process.
- With no `editor` setting, `\e` reads `EDITOR` and `VISUAL` when it runs.
  In a browser the process has no environment when the defaults are made.

`TestMainWithFilesAndRunnerOfTheCaller` runs `Main` with files in memory
and a runner that records each program. It checks that `\i`, `\o`, `\cd`
and `\!` reach them, and that the directory of the process does not change.

usql-site adapts the invocation of hail to both, in `demo/system.go`. In
the page on 2026-12-12, built from the local checkouts of usql and of hail
at b7edf25, `\cd`, `\o FILE`, `\w`, `\i`, `\! pwd` and a backtick worked,
and the first start wrote `~/.config/usql` in the files of the shell.

What is left:

1. The history file. rline opens it with `os`, so it stays in memory where
   `Files` is not the files of the process. rline would need a file system
   of the caller.
2. The pager. It lends the terminal of the process to the pager as an
   `*os.File`, which a browser does not have.
3. In the page, `\! ls` failed with `cannot execute: this build of hail
   cannot start a process`. The `sh` that usql starts through the runner of
   the shell ran builtins but no applets. hail fixed it the same day, in its
   commit 7d28809. Then `\! ls`, a backtick and `\o | tr` ran applets.
4. `\e` failed in the page with `nano: the standard output is not a
   terminal`. The `sh` that the shell starts saw no terminal. hail fixed it
   the same day, in its commit 6b5b27d. Then nano opened the file of `\e`,
   and usql read the file back after nano saved it.
5. While nano runs under usql, some typed keys go to usql and not to nano.
   The terminal session that usql holds keeps taking keys of the console.
   hail was asked on 2026-12-12.

## W95. Draw an entity relationship diagram with `\erd`

Source: asked on 2026-12-12 by the maintainer. `\erd` draws the tables of a
schema with zuzu, the renderer of `\chart`. The idea is close to the Graphviz
output of dbtpl, but `\erd` uses no code and no template of dbtpl.

What changed:

- `\erd` is a new meta command in the section Informational. It reads the
  tables, their columns and the foreign keys between them from dbmeta. It
  draws them in the terminal, as `\chart` does. `file=NAME` writes a PNG
  image for a name that ends in `.png`, and SVG for any other name.
- The schema is the one that dbmeta's `CurrentSchema` gives, such as the
  first schema of the search path on PostgreSQL, and `main` on SQLite.
  `schema=NAME` draws another schema. A database with no `CurrentSchema`
  draws the tables of every schema that is not a system schema.
- `metacmd/erd` writes the diagram as a Mermaid `erDiagram` or as a graph of
  Graphviz DOT, from a `Schema` of Go values. `syntax=mermaid` and
  `syntax=dot` choose one. `\erd source` writes the text and draws nothing,
  so it also works in a build with `-tags no_charts`.
- `metacmd/describe/erd.go` fills the `Schema` from dbmeta's `Tables`,
  `Columns` and `ConstraintColumns`. `Column.PrimaryKey` marks the primary
  key. A row of `ConstraintColumns` with a foreign table is a column of a
  foreign key. A foreign key to a table of another schema marks its columns
  and has no line.
- The chart renderer also draws a diagram. `charts.Renderer` has the methods
  `DiagramSVG` and `DiagramImage`, which call `zuzu.Parse` with the dialect
  of Mermaid or of DOT.
- `size=WxH` sets the size of the image or of the SVG file with
  `zuzu.WithSize`, which scales the diagram to fit and puts it in the
  middle. zuzu v0.12.2 did not apply `WithSize` to a diagram, so usql first
  drew the diagram twice and scaled it with `WithScale`. zuzu fixed it in
  v0.12.3, its D63, and usql moved to v0.12.4 the same day.
- zuzu v0.12.3 also draws the edge of a DOT table to itself between the two
  rows that its ports name, such as from `reports_to` to `employee_id` of
  `employees` in Northwind. An edge to a port with no side takes the side
  that faces the other end, as Graphviz does, so it crosses no box.
- The example of `\?` in `README.md` has the line of `\erd`. Its build
  passes `-buildvcs=false`, so that the variable `VERSION` of the examples
  stays `0.0.0-dev` and does not take the version of the commit.
- The default syntax is Mermaid, in `erd.DefaultSyntax`. The maintainer
  chose it on 2026-12-12, after a look at both diagrams of Northwind.
- `\erd schema=NAME` with a schema that does not exist wrote an empty image.
  The page of usql-site found it on 2026-12-12. Now a schema with no tables
  is an error. It is `\erd: no schema "NAME"` when dbmeta lists the schemas
  and NAME is not one of them, and `\erd: schema "NAME" has no tables`
  otherwise.
- An option of `\erd` or of `\chart` with no value, as in `\erd file`,
  returned "wrong number of arguments", and `usql -c` then suggested
  `usql --help`. Now the error names the option and the help of the
  command, as in `\erd: option "file" has no value: \erd help lists the
  options`. An unknown option of `\erd` names `\erd help` too.
- A schema whose tables have few or no foreign keys drew as one row of
  tables, or one column with `syntax=dot`, because zuzu v0.12.4 put every
  table that no line joins in the same rank. 35 tables with no foreign keys
  made an image of 6598x138, which a terminal scaled to a thin strip that
  looked like an empty line. The maintainer saw it on 2026-12-12 on a
  PostgreSQL schema of 35 tables. zuzu v0.13.0 packs the unconnected parts
  of a graph in rows (its D64), and usql passes `zuzu.WithPack(true)` for
  both syntaxes. The same 35 tables are now 1125x868, a grid of 6 by 6.

What is left:

1. Mermaid takes no comma in the type of an attribute. So the Mermaid source
   writes `numeric(10, 2)` as `numeric(10_2)`. DOT keeps the type as dbmeta
   gives it.

## W96. A nested block comment that holds a `;` ends the statement: Done

Found on 2026-12-25 by the checks of v0.22.0. PostgreSQL, SQL Server, ClickHouse
and DuckDB nest block comments. usql ended a comment at the first `*/`, so a `;`
after an inner comment ended the statement:

    select 4 /* a /* n */ ; */;

The server then reported an unterminated comment. usql v0.21.6 has the same
fault. A nested comment before a statement failed too, with no `;` in it:

    /* a /* n */ b */ select 1;

usql sent the text from `b */`, and the server reported a syntax error. usql
v0.21.6 runs this statement, so this form was a regression. But v0.21.6 does not
show the rows of a query in this form, and prints the wrong status, `B 1`.

MySQL, MariaDB, Oracle and SQLite do not nest comments, so the fix depends on the
database. It was done on 2026-12-25 in three parts:

1. transit's usql grammar has the option `NestedComments`, from v0.14.1.
2. dbmeta's `Syntax` says which databases nest them, from v0.55.12 (dbmeta's
   D334). Its `Classify` reads a nested comment too, so usql shows the rows of a
   query after one.
3. `Language` in `feed/feed.go` passes the field of dbmeta to the option of
   transit. `TestNestedComments` checks both statements above.

dbmeta found no proof for Redshift, MaxCompute and Tablestore, so there the first
`*/` still ends a comment. It does so on ODBC too, because usql does not know
which database is behind the driver.

## W97. Tab completion finds no tables in an in-memory SQLite database: Done

Found on 2026-12-25 by the checks of v0.22.0. After `create table authors (id
int);` on `sq::memory:`, Tab after `select * from autho` offers nothing. usql
v0.21.6 completes the name. Completion reads the names on a connection of the
pool, and not on the connection of the session. Each connection to `:memory:`
is a database of its own, so completion reads an empty one. The same holds for
a table that an open transaction made, and for a temporary table. No data is
lost, and a database in a file is not affected.

Done on 2026-12-25. The maintainer decided that only a SQLite database in
memory completes on the connection of the session. Every other database keeps
the pool, because a completion that reaches its limit of 3 seconds can end the
connection with some drivers. So a temporary table, or a table that an open
transaction made, is still not offered on another database.
`TestCompletionInMemory` checks it.

## W98. `\password` with no user fails on six databases, and can change the wrong login on SQL Server: Done

Found on 2026-12-25 by the checks of v0.22.0. `\password USER` worked as an
administrator on all 14 databases of the check. `\password` with no user
changes the password of the current user, and this had faults:

- On SQL Server, usql used the name of the database user, and the statement
  needs the login. `sa` is `dbo` and a login with no database user is `guest`,
  so `ALTER LOGIN` named a login that does not exist. If the database user had
  the name of another login, and the session had `ALTER ANY LOGIN`, the
  statement changed the password of that other login.
- MariaDB refuses `ALTER USER` for a user with no `CREATE USER` privilege, for
  the user's own account too. It accepts `SET PASSWORD = PASSWORD('...')`.
- Vertica and Exasol need the old password, and usql did not ask for it.
- Databend returns the current user as `'name'@'%'`, with the quotes, and usql
  used the whole text as the name.
- Cassandra returns no current user, so the name was empty.

On v0.21.6, SQL Server, Vertica and Cassandra fail in the same way, and MariaDB
and Databend do not support the command. Exasol was not compared, because
v0.21.6 did not connect to the test server.

Done on 2026-12-25. dbmeta v0.55.14 gives the name of the user, says which
databases need the old password, and builds the statement for the own account
(dbmeta's D337). `sessionUser` in `drivers/drivers.go` reads the name. If the
query for it fails, no password changes. On Cassandra, the name is the user of
the URL. `TestChangePassword` checks each statement. An ordinary user changed
the own password at a terminal on all six databases and on PostgreSQL 18, and
connected again with the new one.

Two servers need a setup first: CockroachDB the cluster setting
`sql.auth.change_own_password.enabled`, and ClickHouse the grant `ALTER USER`.
SingleStore refuses the statement for an ordinary user.

## W99. A statement that ends in `;` fails on ArangoDB: Done

Found on 2026-12-25 by the checks of v0.22.0, on ArangoDB 3.12.14. `return 1;`
failed with `1501: syntax error, unexpected invalid token`. `return 1 \g`
worked. The server refuses the `;`, and the arangodb model of dbmeta did not say
so. The model of dbmeta v0.55.14 does, and `return 1;` works on the same server.
The driver is new in v0.22.0.

## W100. A password prompt can end before the password is typed: Done

Found on 2026-12-25 by the checks of v0.22.0. A password prompt could end with
`no password entered` while the user had typed nothing. The password that the
user then typed went to the prompt of usql. The terminal showed it, and the
history file kept it.

It happened in 4 of about 150 runs of `\password` with nothing else going on,
and in 8 of 8 runs where the window changed its size at the prompt. It does not
happen in v0.21.6.

The fault was in rline up to v0.19.4. It took a wait that a signal interrupts for
the end of the input, and the Go runtime sends such a signal (SIGURG) to its own
threads at any time. rline v0.19.5 goes on waiting. With it, 250 of 250 runs on
2026-12-25 changed the password, 75 of them with a change of size at each
prompt, and the history held no password.

## W101. Ctrl-C at a password prompt ends usql: Done

Found on 2026-12-25 while W100 was checked. At the prompt of `\password` or of
`\prompt -password`, Ctrl-C ended the whole session, and the terminal stayed
with its echo off until the shell turned it on. usql v0.21.6 and psql 18 go back
to their prompt.

rline up to v0.19.5 read a password with the signals of the terminal on, so
Ctrl-C raised SIGINT. The maintainer decided on 2026-12-25 that `Password` of
rline returns `ErrInterrupted`, as `ReadLine` does, and rline v0.19.6 has it.
Ctrl-Z and Ctrl-\ now go into the password as characters.

An interrupted `\password` or `\prompt` goes back to the prompt, prints no
error, and changes nothing. At the password prompt of a connection at start,
usql ends with the status 130, which a shell gives for SIGINT. Before, that
status was 0. `TestPromptInterrupted` and `TestMainPasswordInterrupted` check it
on a terminal in memory. On 2026-12-25, each prompt was checked in a terminal on
Linux too.

## W102. A dump fails on a database that has no transactions: Done

Found on 2026-12-26, in the last checks of v0.22.0. `--dump` and `\dump` begin
a transaction, so that the schema and the rows agree. ClickHouse, Cassandra,
rqlite, InfluxDB, Elasticsearch and other databases have no transactions, so a
dump of each one failed with the error of the driver.

`dump.Begin` now returns `ErrNoTransactions` when the driver refuses the default
transaction with `dbimp.ErrNotSupported`. The handler then reads on the
connection of the session, and a warning says that a change during the dump can
leave rows that do not agree. `TestBegin` checks it. On 2026-12-26, a table went
through a dump and back on rqlite, and from InfluxDB 1.13 into PostgreSQL 18.

## W103. The script of a dump is wrong on four databases: Done

Found on 2026-12-26, when a table of four columns went through a dump and back on
each database that dbrun can start. It worked on rqlite, CrateDB, Databend,
Firebird, libSQL, TiDB, SingleStore, Vertica and Avatica. dbmeta writes the
statements, so each fault is for dbmeta to fix. Seen with dbmeta v0.55.14:

1. ClickHouse 26.11: a column of type `Nullable(Decimal(8, 2))` is written as
   `Nullable(Nullable(Decimal(8, 2)))`, which ClickHouse refuses.
2. Cassandra 5.0: the query for the rows ends in `ORDER BY` on the primary key,
   which CQL refuses with no restriction on the partition key. So the dump
   fails.
3. CockroachDB 26.4: a dump of the whole database reads the schema
   `crdb_internal`. It takes 90 seconds and then fails, because access to that
   schema is restricted. With `--schema public` it takes 1 second, and the script
   loads.
4. QuestDB 10.3: a string is written as `character varying` and a timestamp as
   `timestamp without time zone`. QuestDB takes `varchar` and `timestamp`.

dbmeta v0.55.15 fixed all four (dbmeta's D338). On 2026-12-26, a table went
through a dump and back on each of the four, with arrays, maps, a set, a UUID
and a column with its own time zone. The dump of the whole CockroachDB database
takes 3 seconds.

## W104. More types of chart, and columns by name: Done

Found on 2026-12-26. `\chart` had only bar and line, and the renderer draws far
more. A date was printed as `2026-01-01T00:00:00Z`, and a line of 825 dates had
labels that nobody could read. The maintainer decided on 2026-12-26 that the
new types go into v0.22.0.

`charts.Build` replaces `MakeChart`. It makes a Vega-Lite spec that uses the
names of the columns, and `FillSpec` puts the rows in it, as for a spec of the
user. So `\chart source` can write the spec, and `\chart spec=NAME` draws the
same chart from it. The decisions:

- An option names each column. usql finds a column from the types only when one
  choice is possible. A chart of a guess is worse than an error.
- An unknown option, type or column is an error that lists the known ones.
- A date is its clock time, as the result shows it, on an axis in UTC. A chart
  shows the same day in every time zone.
- A line keeps the order of the rows. It has an axis of numbers or of time only
  when the rows are in that order.
- A heatmap with two rows for one cell is an error, because one hides the other.
- There is no pie chart, because a bar chart shows shares better. A spec of the
  user can still draw one with the mark `arc`.

`charts_test.go` checks the spec of each type and each error. `TestDrawTypes`
draws each type. `TestChartSource` checks that `source` and `spec` draw the same
chart.

## W105. The pager does not run in the browser demo: Done

The session that maintains hail found it on 2026-12-26, for the maintainer. In a
program that gives `cli.Config` its own environment and runner (W84), usql had
three faults:

1. It read `PAGER` when the process started, before `Main` set the environment.
2. It looked for `less` and `more` with `os/exec`, not with the runner.
3. It started the pager with `os/exec`, not with the runner.

`Main` now calls `env.Reset` after it sets the environment and the runner, the
search uses the runner, and the pager starts with `env.Pipe`, as `\o |` does. On
a terminal that is not a file, the pager gets the standard output of usql.
`TestWriterRunner` and `TestMainPagerOfTheCaller` check it.

`\chart spec=NAME` had a fault of the same kind. It read `charts.path` from the
disk, and not from the files of the caller. `TestMainWithFilesAndRunnerOfTheCaller`
checks it.

## W106. A dump of one table writes more than the table: Done

Found on 2026-12-26, in the round trips of W103. `--table` follows pg_dump, but
the script made every schema of the database. In a database that has the schema,
the script stopped there. On ClickHouse, it made another database.

Done: a dump with `--table` makes no schema, as with pg_dump. The schema must
exist where the script runs. `TestSkipSchema` checks it.

The script also made each type, sequence and routine of the schema. On
PostgreSQL it did not load, because it gave a sequence to a table that it did
not make. From dbmeta v0.57.0 (its D340), the script holds only the objects that
the tables use. `TestDumpTableDuckDB` checks it. On 2026-12-27, the script of one
table loaded on PostgreSQL 18, MySQL 26.7 and SQL Server 2025.

A foreign key to a table that is not in the script is still written, as in
pg_dump. A dump with only `--exclude-table` leaves out the tables and nothing
else.

## W107. The links to VirusTotal in the release notes were wrong: Done

Found on 2026-12-26, when the maintainer asked for a check of the Release
workflow before the tag v0.22.0. The workflow had not made a draft since
v0.21.6, and its actions had new versions since then. Version 5 of
`crazy-max/ghaction-virustotal` writes the path of a file as `scan/NAME`, where
version 4 wrote `./scan/NAME`. So the text of each link in the notes would have
held the path and the URL.

The step now reads both forms. The job that makes the draft states that it writes
to the repository, and does not depend on the default of the repository. An error
of the GitHub API in the last step now fails the job.

The first run for the tag v0.22.0 failed on Windows. `build.sh` packed the zip and
then listed it with `unzip`, which the image of the runner no longer has. No other
workflow packs a zip. `build.sh` now lists it with `zip`, and the job that makes
the draft installs each tool that it uses.

The Go module proxy stored v0.22.0 before the fix, and it never replaces a
version. So the tag stays at its commit with no release, and the release is
v0.22.1. The notes now begin at the newest published release before the tag, and
not at the tag before it, or the notes of v0.22.1 would begin at v0.22.0.

Each macOS job of that run also built coreutils, OpenSSL and GNU tar from their
source, because Homebrew has no bottles for macOS on Intel. It took 20 minutes a
job. The jobs now install a tool only when the image does not have it.

A pushed version tag starts the workflow, and the workflow makes a draft. A
maintainer reads the draft and publishes it. Only a release that a person
publishes starts `announce.yml`, because GitHub starts no workflow for an event
that comes from the token of a workflow.

## W108. A label at zero on the axis of a chart: Done

An axis that crosses zero can have labels on each side of zero and none at zero,
such as -0.6 and 0.4. zuzu v0.14.6 can add the label. On 2026-12-26 the
maintainer decided that usql keeps the default of zuzu, which is no such label,
and that `\chart` takes `zero=on`. The option writes `zuzu.zeroLabel` into the
`config` of the spec, so `\chart source` shows it. With `spec=`, a `config` that
sets the key wins, as a size in the spec wins over `size`. The release after
v0.22.1 has the option.

## W109. A failure of Oracle did not fail CI for some days: Done

On 2026-12-26 the maintainer decided that Oracle cannot fail the workflow
`test.yml`. The setup of the Oracle image fails now and then on `ALTER USER
SYSTEM`, as in the run of 06a0805 with ORA-65048 and ORA-25728, and that says
nothing about usql. The steps that start Oracle and run its tests have
`continue-on-error`, and a last step writes a warning. So a real fault in the
Oracle driver is only a warning too. Read the warnings before a release.

On 2026-12-29 the cause was found. While the server starts, `dbrun` of dbmeta logs
in as SYSTEM each second, and the image changes the password of SYSTEM in that
time. A login can hold the lock on the user, and then the statement fails. On a
running server it failed in 11 of 120 tries beside such logins, and in none of 350
without them. The session of dbmeta has the cause and a fix that held in 1,000
tries.

On 2026-12-30, usql moved to dbmeta v0.58.1 (W119). Its `dbrun` logs in to Oracle
only after the setup of the image is done, and it stops the wait when the container
stopped. On the same day the maintainer decided that Oracle can fail the workflow
again, so `continue-on-error` and the warning are gone.

## W110. The Release workflow publishes the release: Done

On 2026-12-26 the maintainer asked that a release needs no work by hand after
the tag, as in the related projects. The notes come from the message of the tag,
and the workflow publishes the release and announces it. See
[D7](decisions/D007-a-release-builds-only-for-a-version-tag.md). The steps for
the notes and for publishing ran on a machine against a stand-in for `gh`. The
next tag is the first real run.

## W111. The AUR recipes are in this repository: Done

The workflow `aur.yml` changed only the version and the checksums of each recipe
in the AUR, so the rest stayed as it was for v0.21.6. The packages had no man
pages. On 2026-12-26 the maintainer decided that the recipes live here, in
`contrib/aur/usql/PKGBUILD` and `contrib/aur/usql-bin/PKGBUILD`, and that the
workflow publishes them.

- Both packages install the three man pages, and name `unixodbc` as an optional
  dependency for ODBC. `usql` builds with the tags that `build.sh -T` prints.
- To publish a change of a recipe between two releases, set its `pkgver` to the
  latest release and raise its `pkgrel`. At the next release, the workflow writes
  the new version and a `pkgrel` of 1 into its copy.

## W112. The messages of SQL Server and Oracle print: Done

The recordings of the database pages of the site found on 2026-12-26 that usql
printed no text of `PRINT` on SQL Server and none of `DBMS_OUTPUT` on Oracle.
The hook `Messages` of a driver now reads these messages, and usql prints them
to standard error, as it prints a notice of PostgreSQL.

- On SQL Server, a message prints after the results of its statement, and a
  `RAISERROR` with a severity of 10 or less is a message too. go-mssqldb keeps
  the connector of `azuresql` to itself, so a URL of `azuresql` needs `log=2`
  to show them. No test ran against Azure.
- On Oracle, usql enables and reads `DBMS_OUTPUT` for `BEGIN`, `DECLARE` and
  `CALL`, which costs two round trips for each. The output of a function that a
  query calls stays in the session until the next of these statements.
- `EXPLAIN PLAN` and `CALL` on Oracle printed an empty table with the header
  `--`. They now print their tag.

The same recordings found faults in dbmeta v0.55.15, which W116 fixes:

- `\sf` finds no source of a function on MySQL, Oracle and DuckDB.
- `\d` and `\dm` on Oracle show a materialized view as a table.
- The describe commands on Oracle are slow. The first `\d` of a table took 30
  seconds on a new server, and the second took 11.
- `\dump -target duckdb` stops on a column with an enum type of PostgreSQL or
  ClickHouse. A dump of MySQL has two indexes with the same name, and one of
  SQL Server has the end time of a temporal table, which DuckDB cannot read.

## W113. usql points to usql.app for its documentation: Done

On 2026-12-26 the maintainer decided that the help sends a user to
<https://usql.app> and not to GitHub. The end of `--help`, which `\? options`
and the man pages show too, names the site now. The site is also the homepage
of the packages for APT, RPM and the AUR. Homebrew named it before.

- The recipes of the AUR made the addresses of the downloads from `url`. They
  now make them from `_repo`, which holds the address on GitHub.
- `TestReadmeHelp` fails when the README shows another end of the help.
- `go run gen.go -examples` typed the first line before the prompt of SQL Server
  came, in 7 examples, so the README holds only the new help from that run. The
  generator must wait for the prompt.

## W114. The packages for APT and RPM hold the man pages: Done

On 2026-12-26 the maintainer asked whether each package installs the man pages.
Homebrew and the recipes of the AUR do. The packages for APT and RPM held only
the binary and the license, and now hold usql(1), usql-commands(1) and usqlrc(5)
from the release archive.

- v0.22.1 was in both repositories with no pages. `REVISIONS` in each workflow
  gives a release a new revision of its package, as `pkgrel` does in the AUR. So
  v0.22.1 has the package `0.22.1-2`, and a system with the first one upgrades
  to it.
- `apt.yml` built the packages of the last three releases again on each run that
  published, so a change to `nfpm.yaml`, such as the homepage of W113, gave an
  old version another file. It now keeps the packages of the bucket and builds
  the missing ones, as `rpm.yml` does.
- An archive from before v0.22.1 has no pages. Its packages stay as they are.
- A test ran both workflows with a stand-in for the bucket. Debian 13 upgraded
  from `0.22.1` to `0.22.1-2` with `apt`, and Rocky Linux 9 with `rpm`. `man`
  found the three pages on both. nfpm writes a version `0.22.1-2` as
  `0.22.1~2`, which dpkg orders before `0.22.1`. So the workflow gives nfpm the
  revision as `release`, and stops when the version of the package is not the
  one that it wants.

## W115. usql(1) has a full description: Done

On 2026-12-26 the maintainer asked for a longer description in `man usql`. The
page repeated the one line of the help, and its first line named usql twice.

- `manDescription` in `cli/manpage.go` holds the description: what usql is, the
  DSN, the meta commands, the prompt and the other two pages.
- metadoc has no option for a description and writes the banner of the help. So
  `describeManPage` changes the banner only while `usql __docs man` runs, and
  `--help` is the same as before.
- The page is in the release archives, so the packages hold the new description
  from the next release.

## W116. \sf prints a function of MySQL, Oracle and DuckDB: Done

dbmeta v0.56.0, on 2026-12-26, fixed the faults that W112 lists (dbmeta's D339).
Each one was tested with the sample shop of usql-site, on PostgreSQL 18, MySQL
26.10, SQL Server 2025, Oracle 26ai and ClickHouse 26.11.

- `\sf` and `\ef` call `dump.RoutineDefinition` of dbmeta, which builds the
  statement from the parts that these databases keep.
- `\dm` on Oracle lists a materialized view, and `\dt` does not.
- `\d` of a table on Oracle took 21 seconds on a cold server and 5 after that. It
  took 27 and 10 with v0.22.1. It is still slow, and most of the time is in
  statements that dbmeta did not change.
- `\dump -target duckdb` writes an enum of PostgreSQL, MySQL and ClickHouse as an
  ENUM, and gives the second index with a name another name. Each dump loaded
  into DuckDB with the same number of rows.
- A `datetime2` column of SQL Server needs `-allow-lossy` for DuckDB now,
  because a TIMESTAMP of DuckDB holds six digits of a second. Without it, the
  dump stops before it writes a row. This is a change for a user of v0.22.1.

## W117. Prepare v0.22.2: Done

On 2026-12-27 the maintainer decided that the next release is a point release,
because the signing certificate is not issued. v0.23.0 stays the first signed
release (W92).

- Every module is updated: transit v0.15.1, zuzu v0.14.9, ydb-go-sdk v3.161.1 and
  pgx v5.14.1, which fixes an SQL injection in the simple protocol
  (GHSA-m6r9-8553-h4xj). `go.mod` names Go 1.27.5, which has security fixes.
- [RELEASE.md](RELEASE.md) lists the changes since v0.22.1.
- The driver and dump tests pass on PostgreSQL 18, CockroachDB 26.4, MariaDB 13.1,
  SQL Server 2025, Oracle 26ai, ClickHouse 26.11 and YDB 26.4. On MySQL 26.7, only
  the comparison with `mysqldump` failed, because the machine has the `mysqldump`
  of MariaDB. `build.sh -v 0.22.2` made the archive for Linux on amd64.

The maintainer ran `macos.yml` on 1e3959d and approved the tag. The release came
out on 2026-12-27 with its 10 files.

## W118. The toolchain of the Windows builds is pinned: Done

On 2026-12-27 the job for Windows failed in run 52124327127, because the source
of winget did not answer. The step also did not do what its comment said. It named
no version, so winget installed the newest WinLibs, and the gcc went from 14 to
16.2.0 with no change in this repository.

`.github/scripts/mingw.sh` now downloads one release of WinLibs from GitHub, tries
the download again when it fails, and checks its SHA-256. It is the file that built
v0.22.2. `test.yml` and `release.yml` both run the script, so they cannot differ.
The step that warned about a gcc other than 14 is gone, because gcc 16.2.0 links
the archives of the duckdb driver.

## W119. usql uses dbmeta v0.58.1: Done

The release fixes the start of Oracle in CI (W109). It also changes two results of
usql:

- A dump of a Cassandra or ScyllaDB table loads when the primary key has more than
  one column.
- On SQL Server, `\d` and a dump name the schema collection of an `xml` column,
  such as `xml([app].[doc])`.
