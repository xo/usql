# The next release, v0.22.2

This file lists what changed in usql, and what must be checked by hand before a
release. v0.22.2 is a point release. "What changed since v0.22.1" lists its
changes. "What changed in v0.22.1" lists the changes from v0.21.6 to v0.22.1,
which is the largest set of changes that usql has had. Automated tests cover much
of it, and a maintainer checks the rest by hand.

v0.22.2 has no signature. The maintainer decided on 2026-12-27 that signing waits
for the certificate, and that v0.23.0 is the first signed release (W92).

v0.22.0 is a tag with no release. Its workflow failed when it packed the Windows
zip, and the Go module proxy already had the tag, so the version cannot move to
another commit (W107). `go.mod` retracts it from v0.22.1 on.

Each check names the databases it covers. Tick a check off in a copy of this
file, not here. When a check finds a fault, record it in
[BACKLOG.md](BACKLOG.md) or fix it, and add a test where one can be written.

## Known gaps

Read these first. Some of them can stop the release.

- ODBC no longer reads `usql_trim`, and the key is dropped for good. csvq's
  `SHOW` prints nothing, because csvq prints its answer and returns no rows.
  The maintainer decided both on 2026-11-29 (W28).
- When `\pset timezone` is not set, a timestamp with a time zone prints in
  the zone that the driver gives it (W60). The DuckDB driver gives UTC.
  Both PostgreSQL drivers print in the `TimeZone` of the session, as psql
  does. `\pset timezone Local` prints in the zone of the machine on every
  driver.
- With pgx, a `TimeZone` that usql cannot read leaves a timestamp with a time
  zone in the zone of the machine, with no error (W60). usql reads a name of
  the IANA database, such as `Asia/Kolkata`, and a POSIX zone with no
  daylight saving time, such as `<+07>-07` from `SET TIME ZONE 7` or
  `UTC+3`. It does not read a POSIX zone with a rule for daylight saving
  time, such as `EST+5EDT,M3.2.0,M11.1.0`.
- With libpq, an xid8 column is aligned to the left, where psql aligns it to
  the right. lib/pq gives the column no database type name, so usql cannot
  find its type (W63).
- `\copy` refuses a destination that dbmeta cannot read and fill: csvq,
  Redshift, BigQuery, Couchbase, Neo4j and Pinot. Before, it inserted each row
  into each of them but Pinot. dbmeta has models of Redshift and BigQuery with
  no type functions, and its models of Couchbase and Neo4j read no columns.
- On MySQL and MariaDB, usql reads `sql_mode` once, when it connects. After a
  `SET sql_mode` that adds or removes `NO_BACKSLASH_ESCAPES`, `:'name'` with
  a backslash in its value writes a literal that the server reads as another
  value, until `\c` connects again (W3).
- On Vertica, `:'name'` with a backslash in its value is written as if
  `standard_conforming_strings` is on. dbmeta v0.54.0 does not read the
  setting yet, so a session with it off reads another value (W3). Not run
  on a server.
- `--dump` has gaps in dbmeta, which W77 and W82 list. The ones that change
  data: a MySQL `TIMESTAMP` moves when the client is not in UTC, a JSON column
  of MariaDB loses its check of `json_valid`, and the values of an Oracle REF
  or object column are not moved, with a warning. These objects of PostgreSQL
  are not tested on the dump fixture yet: collations, casts, operators,
  operator classes, rules, `INHERITS`, extended statistics, publications, and
  the view options `security_invoker` and `security_barrier`. A foreign table
  is not dumped, with a warning. A domain loses the names of its checks, and a
  domain check that calls a function does not load. dbmeta's D298 and D299
  record what a dump leaves out on purpose. The owner of an object is not
  written, so the copy belongs to the user that loads it. A role or an account
  that a grant names is made with no password, so that nobody can log in with
  it. PostgreSQL's default privileges and privileges on the database, and the
  default of a parameter of a DuckDB macro, are not written. A database that
  dbmeta cannot dump is refused, and the refusal names the databases that can
  be dumped. A dump of Athena, MaxCompute or Tablestore has not run against a
  service, and dbmeta's D305 holds the limits of the databases that it reads
  but does not write. A dump does not load a Cassandra table that has a
  compound primary key or a `duration` column, and it leaves out the composite
  types of CockroachDB with no warning. A dump with `--table` makes no schema,
  as with pg_dump, so the schema must exist where the script runs (W106).
- On Oracle, the first `\d` of a table takes about 20 seconds on a server
  that has no plans in memory, and the next one takes about 5 (W116).

## What changed since v0.22.1

usql requires dbmeta v0.57.0, transit v0.15.1, zuzu v0.14.9 and pgx v5.14.1, and
Go 1.27.5.

One change can stop a script that worked:

- A dump of SQL Server for DuckDB needs `-allow-lossy` when a table has a
  `datetime2(7)` column, which is the default precision. A TIMESTAMP of DuckDB
  holds six digits of a second. Without the option, the dump stops before it
  writes a row (W116).

Fixes:

- pgx v5.14.1 fixes an SQL injection in the simple protocol
  (GHSA-m6r9-8553-h4xj). usql uses that protocol only when the URL has
  `default_query_exec_mode=simple_protocol`.
- `\sf` and `\ef` work on MySQL, MariaDB, Oracle and DuckDB (W116).
- `\dump -target duckdb` writes an enum of PostgreSQL, MySQL and ClickHouse as an
  ENUM, and gives the second index with a name another name. The scripts of these
  databases did not load before (W116).
- A dump with `--table` holds only the types, sequences and routines that the
  table uses. The script of one table did not load on PostgreSQL before (W106).
- On Oracle, `\dm` lists the materialized views, `\dt` leaves them out, and `\d` of
  a table takes less time (W116).
- `EXPLAIN PLAN` and `CALL` on Oracle print their tag. They printed an empty table
  (W112).

New:

- usql prints the messages of `PRINT` on SQL Server and of `DBMS_OUTPUT` on Oracle
  to standard error (W112).
- `zero=on` of `\chart` labels zero on an axis that crosses it (W108).
- `man usql` has a full description (W115). The help and the packages name
  <https://usql.app> (W113).
- The packages for APT, RPM and the AUR install the man pages (W111, W114).

A release needs no work by hand after its tag. The message of the tag holds the
notes, and the workflow publishes the release and announces it (W110). v0.22.2 is
the first release that does so, so look at each of its steps.

## What changed in v0.22.1

v0.22.1 requires dbfwd v0.4.0, dbmeta v0.55.15, dburl v0.61.0, ox v0.10.4,
tblfmt v0.26.1, transit v0.14.1, rline v0.19.6, rasterm v0.4.0 and zuzu
v0.14.5, all in `go.mod`.
It builds with no `go.work`.

### One build, with every driver

usql has one build. A `go build` or `go install` with no build tags includes
every driver and the chart renderer, apart from the four opt-in drivers
below. A release build is that build, with the features of SQLite that
`build.sh` adds.

- `no_<tag>` leaves one driver out, as before. `no_charts` leaves out the chart
  renderer.
- `no_drivers` leaves out every driver and the chart renderer. A driver or
  `charts` named by its tag goes back in, so
  `go build -tags 'no_drivers sqlite3'` builds usql with only the sqlite3
  driver.
- A build links the dbmeta model and the grammar of transit of a dialect only
  with a driver for that dialect (W93). The stripped build with `no_drivers`
  is 17.0 MiB, against 45.8 MiB before, because it links no model and no
  grammar. A build with only sqlite3 colors only the SQL of SQLite. Before a
  connection it colors no SQL, because it has no grammar of PostgreSQL.
  `\dump` and `--dump` write a script only for a dialect whose model the
  build has, and say so for another one.
- With transit v0.9.0, the grammars are smaller. The stripped build with no
  tags is 137.8 MiB, against 156.7 MiB with transit v0.8.2 (W93).
- The groups `base`, `most`, `all` and `bad` are gone, with the build tags
  `no_base`, `most`, `all` and `bad`, and the `Group:` line of a driver package.
  A build that used `-tags most` or `-tags all` now uses no tags. A build that
  used `-tags 'no_base x y'` now uses `-tags 'no_drivers x y'`.
- The charts renderer was only in a build with `-tags charts` or `-tags all`.
  It is now in every build.
- zuzu draws a chart, in place of ECharts in a JavaScript engine and the
  rasterizer xo/resvg. `\chart` writes a Vega-Lite spec of the result, and
  zuzu draws it in pure Go, with okage for the image. The chart renderer needs
  no cgo and no prebuilt Rust library, so a build with `CGO_ENABLED=0` has it.
  The renderer is 4.3 MiB smaller than ECharts with goja was (W13). The text
  of a chart uses the IBM Plex Sans font that zuzu holds, and no font of the
  system. A chart looks the same on every machine, and a character that the
  font lacks is not drawn.
- The h2 and gizmosql drivers are removed. They were the `bad` group. dburl
  v0.56.0 drops their schemes, with the aliases `gz` and `gizmo`.
- A driver with no hooks has no package under `drivers`. `gen.go` writes its
  import and its registration into `internal/`, from `plainDrivers` in
  `gen.go`, and `\drivers` lists the same drivers as before (W52). Their
  packages are gone, such as `drivers/oracle`, `drivers/duckdb` and
  `drivers/odbc`.
- On Linux, the SQLite ODBC driver crashes in a build that links go-sqlite3
  and DuckDB. The build is not changed for it (W40). The README says to build
  with the tag `libsqlite3`, or with `-tags 'no_drivers odbc libsqlite3'`.
- When a URL names a driver that the build left out, usql prints
  `go install github.com/xo/usql@<version>`, with no tags. It printed
  `-tags 'most <driver>'`, and the name of the branch was `master`, where it is
  `main`. A scheme that usql has no driver for prints no hint.
- A build that sets no version takes the version of its module from the
  build info, with ox v0.8.0. `go install github.com/xo/usql@v0.20.0` prints
  0.20.0, where it printed 0.0.0-dev. `go build` in a checkout of git prints
  the pseudo-version that Go writes, such as
  0.20.1-0.20261206010203-0123456789ab, with `+dirty` for a changed tree.
  `go run` and `-buildvcs=false` keep 0.0.0-dev, and `build.sh` still sets the
  version with `-ldflags -X`. The version is the same in `--version`, the
  variables `VERSION`, `VERSION_NAME` and `VERSION_NUM`, the man pages, and the
  header of a dump. A version with a `-` is not a release, so the hint for a
  left out driver names `@main` for it.
- chai, flightsql, saphana and ydb are opt-in (W89). A build links one only
  when it names its tag, as in `-tags chai`, or `-tags 'no_drivers chai'` for
  chai alone. The default build and the release builds link none of them.
  Each one writes global process state when it loads, which AGENTS.md
  forbids. The README marks their rows with ‡, and a URL of one of them,
  such as `usql chai://...`, prints `go install -tags chai`. voltdb was
  opt-in too, until voltdb-client-go v1.0.19 stopped changing the flags of
  the standard logger. It is in the default build again. A driver whose
  upstream project does not fix this by 2027-02-28 leaves usql, and its
  scheme leaves dburl. saphana instead returns to the default build with
  Go 1.28 (W89).

### Input: rline and transit's usql grammar

usql reads its input through `github.com/xo/rline` and the usql grammar of
`github.com/xo/transit`. They replace gohxs/readline, usql's own `rline`
package and the `stmt` package (W36).

- The package `feed` parses input with the grammar. It holds psql's query
  buffer, says when an entry is finished, and feeds each statement and meta
  command to the handler.
- An entry can span several rows in the editor. Enter starts a new row until
  the entry ends with a `;` or a meta command.
- A variable is replaced when its statement runs, by its range in the
  input. A defined `:'x'` no longer opens a string, and the second colon of
  `::` is no longer a variable.
- The grammar is one language, and its scanner takes the lexical forms of
  the dialect as options (transit's D108): dollar quotes, block comments,
  `//` and `#` comments, and backticks. They come from dbmeta, and follow the
  dialect of the connection, so they change on `\c`.
- The `BEGIN ... END` body of a stored program stays in one statement, where
  usql sent each piece between semicolons as a statement of its own (W65).
  dbmeta v0.22.0 says which dialects have such bodies (its D249), among them
  SQLite triggers, MySQL, SQL Server and Oracle procedures, and PostgreSQL
  `BEGIN ATOMIC` functions. `BEGIN; ...; END;` is a transaction and still
  splits.
- On ClickHouse, a `;` inside a name in backticks, a `//`, `# ` or `#!`
  comment, or a `$$` or `$tag$` string no longer ends the statement (dbmeta
  v0.23.0 and v0.24.0, its D250 and D251).
- On SQL Server, SQLite, libSQL and rqlite, a name between brackets, such as
  `[n° d'entrée]`, is a quoted name (transit v0.7.4, its D140). A quote, a `;`
  or `--` inside the brackets no longer opens a string, ends the statement or
  starts a comment, and `]]` is a `]`. Discussion #600 reported a script
  that ran no statement after such a name.
- A U+FEFF, the byte order mark that editors on Windows write, is white space
  between statements and inside them (transit's D141). Inside a string or a
  quoted name it stays text. A script that held one anywhere but at its start
  sent it to the database.
- A backslash escapes the next character in a string between single quotes
  and in a name between double quotes only where the database reads it so:
  MySQL and its family, ClickHouse, Databend, Impala, Neo4j, Spanner and the
  others that dbmeta v0.32.0 marks with `BackslashEscapes` (its D266, and
  transit's D142). Everywhere else a backslash is text, as in psql, so
  `select 'C:\data\';` on PostgreSQL, SQL Server, Oracle or SQLite ends the
  statement, where usql waited for more input. `E'...'` keeps its escapes.
- A script given with `-f`, `\i`, `init.sql` or a pipe must be valid UTF-8,
  or usql stops with an error that names the file and the line. Before, usql
  read a script as bytes. A byte order mark at the start of the script decides
  its encoding: UTF-8, UTF-16 or UTF-32. Otherwise the new setting `encoding`
  names it, by the names of the WHATWG Encoding Standard, as in `\uset
  encoding windows-1252` or `--uset encoding=shift_jis`. A file takes the
  setting when it is opened, and a pipe when it is first read. usql decodes a
  script before it parses it, so the byte 0x5C inside a Shift JIS, Big5, GBK
  or GB18030 character is not a backslash.
- A line of many statements is parsed once. usql parsed the rest of the line
  again for each statement, so 4,000 statements on one line took 14 s and
  5 GiB, and now take 6 ms.
- Fuzz tests feed scripts through the parser in each dialect of dbmeta, with
  names and strings that hold quotes, separators, Unicode that is hard to see,
  CRLF line ends, a byte order mark, and the encodings of Windows, ISO 8859,
  KOI8-R, EUC-JP, EUC-KR, Shift JIS, Big5, GBK and GB18030. CONTRIBUTING.md
  says how to run them.
- The arguments of a meta command come from the grammar. `\g` reads its
  option list, such as `(format=csv)`, from the grammar.
- `-o FILE` sends the results to the file, as `\o` does. `\echo` still goes
  to the terminal, as in psql.
- The completer is an rline completer.
- rline binds the keys of GNU readline 8.3, and has all of its
  commands, so any binding in an inputrc works. Ctrl-G aborts as in
  readline, Esc no longer clears the line, Up and Down walk the history and
  not the rows of an entry, and Ctrl-J accepts the line as Enter does. F1
  shows nothing.
- A terminal sends ESC [ I and ESC [ O when its window gains or loses focus.
  rline v0.7.1 rings the bell once for each and changes nothing, as readline
  does. It read them as Tab and F3, and the Tab
  opened the completion menu. This can be the cause of issues 93, 122, 483 and
  490, where keys act as if Ctrl were held after an alt-tab. That is not shown
  yet. rline v0.7.0 also reads Ctrl and a letter in the kitty keyboard
  protocol (CSI u) as the control character.
- Ctrl-C leaves the entry on the screen with `^C` after it, and starts the
  next prompt below, as psql does. The entry is not run and not kept in the
  history.
- A `\` at the end of a line is an invalid command, as in psql, and the
  statement before it stays in the query buffer. Before, rline took the `\`
  off and went on to a new row, and from `\\` it took off one `\`. rline
  v0.18.0 gives the whole line to usql (rline's D146).
- Tab fills in what the completions share, and then opens a numbered menu of
  them, as before.
- A pasted script runs whole. rline v0.5.0 keeps the input that is not read
  yet when it sets the terminal, where it threw away all that came after the
  first line of a paste. It turns on bracketed paste, as readline 8.1 does, so
  a paste goes into the entry as rows, and one Enter runs it. `set
  enable-bracketed-paste off` in an inputrc file turns it off.
- Ctrl-D on an empty entry writes `\q` and quits, as psql does. With quiet
  on, it writes only the line end. rline v0.12.0 moves below the prompt
  first when bracketed paste is on, as readline 8.3 does (its D78). Then
  `\q` is on the row below the prompt, and quiet leaves one blank row, as in
  psql over readline. With bracketed paste off, rline leaves the cursor on
  the prompt line (its D74), and `\q` follows the prompt.
  `TestEndOfTypedInput` checks it.
- rline v0.14.0 does not draw a line again when Enter accepts it, as readline
  does (its D89). The recordings of `TestCLI` lost the second drawing of
  each line.
- rline v0.15.0 writes the prompt once. When it draws the line again, it
  moves the cursor past the prompt, as readline does (its D90). So a program
  that waits for the prompt does not read it twice. In the recordings of
  `TestCLI`, each draw after the first starts with a move of the cursor in
  place of the prompt.
- Two usql that run at the same time keep the lines of both in the history
  file. rline v0.19.0 appends each line to the file under a lock, as bash's
  `history -a` does (its D159). A lock file `.<name>.lock` stays beside the
  history file. The answer to `\prompt` and the rows of a copy typed at the
  terminal stay out of the history, and usql no longer writes the whole
  history file after them.
- The text of `\echo -n` and `\warn -n` stays on the row, and the next
  prompt starts after it, as in psql. The line editor drew the prompt over
  it. rline v0.6.0 starts the line in the column that the output left the
  cursor in (its D67). `TestEchoNoNewline` checks it. This closes issue 215.
- Tab completes a meta command after a statement too, as in `select 1 \g` or
  `select 1\gx`, as psql does. It completed one only at the start of an
  entry.
- Tab offers every meta command, from the table of commands that `\?` prints,
  where a list written by hand left out many, such as `\sf`, `\sv`, `\ss`,
  `\gexec` and `\crosstabview`. A kind of object, as the `a` of `\dfa`, is
  offered alone, with each combination of `S` and `+`.
- usql reads the user's inputrc, as psql does through readline: `$INPUTRC`,
  or else `~/.inputrc`, or else `/etc/inputrc`. `$if usql` in the file tests
  the name of usql. The file can bind Tab to something else. Since rline
  v0.15.3, which reads the file with inputrc v0.11.3, a line such as
  `"\C-a" end-of-line`, with a space and no colon, binds the key as bash 5.3
  does. Before, usql refused that line.
- `\p` prints the query buffer in color, and `\sv` and `\sf` print the
  definition in color, when the input is highlighted and the output is the
  terminal. A pager shows the colors only if it passes them through, as
  `less -R` does.
- Syntax highlighting parses the input with the grammars of transit, and
  colors it with the styles of transit, in place of Chroma. These have a
  grammar of their own, from transit v0.7.0: PostgreSQL, MySQL, SQL Server,
  Oracle, CQL, SQLite (with libSQL and rqlite), DuckDB,
  ClickHouse, Trino (with Presto and Athena), Neo4j, SurrealDB and YDB. The
  other dialects use the generic SQL grammar. transit wrote the PostgreSQL,
  Oracle and SQL Server grammars again, and they are smaller (W32 has the
  sizes). From transit v0.7.6, transit also writes the generic grammar, in
  place of the grammar of `DerekStride/tree-sitter-sql` (transit's D143). It
  reads the forms of Snowflake, BigQuery and Databricks, and adds about 1.3 MB
  to the binary, where the old one added 3.0 MB.
- On a database that nests block comments, such as PostgreSQL, SQL Server or
  DuckDB, usql reads a comment in a comment as the server does. Before, a `;`
  after the inner comment ended the statement, and usql showed no rows for a query
  after a nested comment (W96).
- `\password` with no user changes the password of the login on SQL Server.
  Before, it used the name of the database user, which failed, or changed the
  password of another login with that name. It asks for the old password on
  Vertica too, and it works on Cassandra (W98).
- Ctrl-C at `\prompt` leaves the variable as it was and prints no error, as in
  psql. Ctrl-C at the password prompt of a connection at start ends usql with
  the status 130, where v0.21.6 gave 0 (W101).
- `\pset xheader_width` sets the width of the header line of a record in
  expanded output, as in psql 16 and later: `full` (the default), `column`,
  `page` or a number (W81). The output is the same as psql's, byte for byte.
- `\? styles` lists the names of the syntax highlighting styles in columns,
  and names the style in use. Tab completes a style name after
  `\config editor.style`.
- The default style of syntax highlighting is `onedark`. It was `monokai`.
- With transit v0.8.0, `onedark` follows onedark.vim as Neovim shows it. The
  keywords of SQL are blue, and the words that start a statement, such as
  `select` and `create`, are purple. A name and an operator have the plain
  color of the text. usql asks the style for the colors of the grammar of
  the dialect, such as `keyword.postgres`, before the colors that it gives
  every language.
  `\config editor.style monokai`, or `style: monokai` in the section
  `editor` of `config.yaml`, brings it back.
- With transit v0.8.1, the highlighter colors the code in a string of SQL
  with the grammar of its language (transit's D153). This is the body of a
  PostgreSQL function or `DO` block in PL/pgSQL or SQL, in dollar quotes or
  in single quotes. It is also the SQL of `EXECUTE IMMEDIATE` on Oracle and
  in the generic grammar, of `EXEC('...')` and `sp_executesql` on SQL Server,
  and of `PREPARE ... FROM` on MySQL. The quotes keep the color of the
  string. usql does not link the grammars of Python, JavaScript, Java and
  Bash, so a body in one of these languages is a string, as it was before.
- A line with only `/` is statement text on every database, as in psql. It
  does not end a statement as SQL*Plus ends one (transit's D138). A script
  for Oracle ends each statement with `;`.
- On Oracle, a function, a procedure, a trigger, a package spec, a package
  body and a type body each stay in one statement, up to the `;` after the
  `END` that closes the unit (transit v0.7.8, its D144). A `\;` inside a unit
  still works. A query with `WITH FUNCTION` still needs `\;` for each `;`
  inside the function.
- Inside a `BEGIN ... END` body, a variable such as the `:new` of an Oracle
  trigger no longer ends the body at the next `;` (transit v0.7.2).
- Two dashes start a comment on every database except Neo4j and ArangoDB,
  where `(p)--()` and `RETURN 5--3` are statement text (dbmeta's D261,
  transit's D139).
- An anonymous block of PL/SQL on Oracle, `BEGIN ... END` or `DECLARE ...
  BEGIN ... END`, stays in one statement, and so do Firebird's `EXECUTE BLOCK`,
  SAP HANA's `DO BEGIN` and a `WITH FUNCTION` of Trino (W65).
- On Oracle, usql removes the `;` at the end of a statement, except after the
  `END` of a PL/SQL unit. It now also keeps the `;` after `END name;`, which
  ends a package and a package body. Write each `;` inside a package, and
  inside the declarations of a unit before its `BEGIN`, as `\;`, as in psql.
- `\\` separates a meta command from a meta command or a statement after it
  on the same line, as in psql, so `\echo a \\ \echo b` prints two lines
  (W35). Before, usql printed `Invalid command \`.
- Any other `\\`, at the start of a line, after a statement or after another
  `\\`, is an invalid command, as in psql. After a meta command that fails,
  usql drops the rest of the line, as psql does. So `\x \\ select 1; \\
  select * from foo;` runs `\x` and `select 1` and then reports `\\`, and
  `\foo \echo a` does not print `a` (W3, issue 165). Before, usql ran the
  rest of the line.
- In an argument of a meta command, `::name` is a `:` and the variable
  `:name`, as in psql, so `\echo x::foo` prints `x:bar` when `foo` is `bar`
  (W3, transit v0.7.11). In a statement, `::` is still a cast.
- The highlighter and the input read every meta command of usql with its
  modifiers, such as `\list+`, `\k+` and `\dtx+` (W35, transit v0.7.10).
  Before, transit's grammar lacked 16 commands of usql, and read the
  modifiers of `\list`, `\k` and `\kube` as part of the name.
  `TestGrammarCommands` fails when usql adds a command that the grammar does
  not know.
- `:'name'` and `:"name"` write the value as the database of the connection
  reads a string literal and a quoted name, with dbmeta's `dump.QuoteLiteral`
  and `dump.QuoteIdentifier` (W3). On PostgreSQL, a value with a backslash is
  ` E'...'`, with the space that psql writes. On SQL Server, a literal is
  `N'...'` and a name is `[...]`. On MySQL and MariaDB, a name is between
  backticks, and a backslash in a literal is written by the `sql_mode` of the
  session, which usql reads once when it connects. When dbmeta cannot write a
  value, such as a value with a NUL, usql reports the error and leaves the
  variable as it is written, as psql does. Before, usql doubled the quote and
  nothing else, on every database. When it is not connected, usql still does
  that, where psql refuses.
- In a command between backticks, `:'name'` with a value that holds a line
  feed or a carriage return stays as it is written, and usql reports `shell
  command argument contains a newline or carriage return`, as psql does (W3,
  issue 166). Before, usql quoted the value for the shell.
- `\prompt` in a file of `\i`, `-f` or `init.sql` reads its answer from the
  terminal, or from standard input with `-f`, as in psql (W3). Before, it
  read the next line of the file as its answer.
- The answer to `\prompt` and a row of a copy typed at a terminal no longer
  remove an entry from the history (W85). Before, a one-character answer
  such as `y` removed the entry before it, and an answer equal to an earlier
  entry removed that entry.

### Metadata: dbmeta and psql's describe commands

usql reads every database's metadata through `github.com/xo/dbmeta` (W21).
It has no metadata query of its own (D3, D4).

- The readers in usql are gone, for the information schema, PostgreSQL,
  Oracle, MySQL, Impala, SQLite, SQL Server, ClickHouse, Trino and DuckDB.
- The output follows psql, so it differs from the output of v0.21.6.
- psql's other describe commands are added (W31): `\dA` and its forms,
  `\db`, `\dc`, `\dconfig`, `\dC`, `\dd`, `\dD`, `\ddp`, `\dE`, `\des`, `\det`,
  `\deu`, `\dew`, `\df` with `anptw`, `\dF` and its forms, `\dg`, `\dl`,
  `\lo_list`, `\dL`, `\do`, `\dO`, `\dP`, `\drds`, `\drg`, `\dRp`, `\dRs`,
  `\dT`, `\du`, `\dx`, `\dX`, `\dy`, `\sf`, `\sv` and `\z`.
- A name with both S and +, such as `\dtS+`, works. `\d` takes its class
  letters in any order.
- A pattern folds as the database folds a name that is not quoted, and a
  name between double quotes keeps its case. A pattern also shows the
  objects of the system, as in psql.
- The package `metacmd/describe` formats the answers.
- `\ef [FUNCNAME [LINE]]` and `\ev [VIEWNAME [LINE]]` open the definition of
  a function or a view in the editor, as psql does. The edited statement
  waits in the query buffer for a `;` or `\g`. An unchanged file prints `No
  changes` and leaves the buffer empty. The LINE of `\ef` counts from the
  first line of the body, as `\sf+` numbers it. Each needs a name: psql's
  empty template for a new function is PostgreSQL's own syntax.
- `\sv` writes no `;` after the definition, as psql does. A view that does
  not exist is the error `relation "NAME" does not exist`.
- A table in the aligned and wrapped formats is followed by a blank line, as
  in psql. This holds for the describe commands and for a query in the
  wrapped format, which had none.
- `\d NAME` lists the not-null constraints, the definition of a view and
  the constraint of a partition only with `+`, as psql 18 does.
- More of the describe output matches psql 18 on PostgreSQL:
  - A list that finds nothing names its kind, as in `Did not find any
    tables named "x".`, and `\drds` and `\dRp+` print psql's line.
  - `\di` is one more class of `\d`, so `\dti` and the other combinations
    list indexes with their table, as in psql.
  - `\dPt` and `\dPi` have their own titles and no Type column, and the
    columns of `\dP` follow psql's letters.
  - `\du` and `\dg` print no count of rows, and `\dx+` prints one.
  - The numbers of a sequence align to the right.
  - "Referenced by" lists the foreign keys of every schema, ordered by name,
    and names a table outside the search path with its schema.
  - `\dAp` prints the name of a function alone, `\dC+` prints `no` for a
    cast with no function, and `\dRs+` has psql's columns with Conninfo.
  - The second pattern of `\dAc` and `\dAf` matches a type, as psql's
    TYPEPTRN does (dbmeta v0.52.0, its D309, and W46). It matches the input
    type of an operator class, and the types of the classes of an operator
    family. It matched the name of the class or the family before.
  - A list with no rows keeps psql's columns.
  - `\dA` writes the type of an access method with a capital, as `Index`,
    and `\da` writes `*` for an aggregate with no arguments, as `count(*)`.
  - A list with no schema in its pattern shows only the objects on the
    search path, as psql does (dbmeta v0.31.0, its D262).
  - The lists keep the order of dbmeta's queries, which is psql's order in
    the collation of the database. usql sorted them again in byte order.
  - `\d INDEX` names the column of the index and its type, as `lower` and
    `text` for `lower(name)`. `\d+ INDEX` adds Storage and Stats target, a
    partitioned index is titled `Partitioned index` and lists its
    partitions, and a partition of an index names its parent.
  - The sequence of an identity column says `Sequence for identity column:`.
  - `\dd` lists the comments on constraints, operator classes and families,
    rules and triggers, as psql does, and not those on relations.
  - `\dconfig` with no pattern lists the settings that are not at their
    default or boot value, and `\dLS`, `\drg` and `\dFp+` follow psql.
  - The relation lists have no Rows column, and `\df+` has no Source code
    column, as in psql 18. `\sf` prints the source of a function.
- The editor gets the line before the file, as `+LINE FILE`, as psql passes
  it.
- The version in the banner, the current user, and the statement that
  changes a password come from dbmeta. InfluxDB shows its release from
  GET /ping.

### Settings: `\uset` and `\set`

usql's own settings left `\set` for the new `\uset`, which works as `\pset` does
(W61). `\set` is only for script variables, and its `:name` interpolation.

- The settings are echo, echo_hidden, editor, encoding, fetch_count,
  on_error_stop, pager, prompt1, prompt2, prompt3, quiet,
  show_host_information, sslmode and term_graphics. The section `editor`
  holds the settings of syntax highlighting (W90).
- prompt2 is the prompt of the rows after the first in an entry. Its default
  is the same as prompt1's, and its `%R` shows `-`, so a continued statement
  shows `pg:user@host/db-> ` as psql does.
- prompt3 is new. It is the prompt for each row of a `COPY ... FROM STDIN`
  that is typed at a terminal, with the default `>> `, as psql's PROMPT3.
  Its `%R` shows nothing.
- echo is new, and works as psql's ECHO. `-a` or `--echo-all`, `-b` or
  `--echo-errors`, and `-e` or `--echo-queries` set it to `all`, `errors` or
  `queries`, and its default is `none`. `all` writes each line of a script
  or of `-c` before it runs. `queries` writes each query before it runs.
  `errors` writes `STATEMENT:` and the failed query to standard error. Set
  it with `\uset echo VALUE`. `\set ECHO` is refused, as for the other
  settings (D6).
- The prompt escapes `%w`, `%~`, `%:name:`, `` %`command` ``, `%[` and `%]`
  work as in psql (W26). `%w` gives spaces as wide as the last row of the
  last prompt1, so that prompt2 and prompt3 line up with it. A prompt escape
  `%0xNN` gives the byte with the hexadecimal code NN. Before, a code with a
  letter, such as `%0x1b`, did not work.
- The prompt escape `%l` is new, and shows the number of the line in the
  current statement, from 1, as in psql (W26). In prompt1 it is the number
  of the first row of the entry, which is 1 for a new statement. In prompt2
  it is the number of the row. In prompt3 it is the number of the last line
  of the COPY statement.
- Each row of an entry after a line end has its own prompt2, so `%R` and
  `%l` show the state and the number of that row, as in psql (W26). `%R`
  shows `'` in a string, `"` in a quoted name, `$` in a dollar quote, `*` in
  a block comment, `(` in parentheses that are not closed, and `-`
  otherwise. The usql grammar of transit decides each state for the dialect,
  so a MySQL name between backticks and a SQL Server name between `[` and
  `]` show `"`. On a database that nests block comments, a row after `/*
  /* */` shows `*`, as in psql (W96). rline v0.15.2 calls usql for
  the prompt of each row (its D96). A row that only wraps shows prompt2 with
  `-` for `%R` and the number of the second row for `%l`, as before. When a
  wider prompt appears, as when `%l` reaches 10, rline moves the rows above
  it to the right, so that all the rows line up. psql does not.
- `%#` shows `#` for a superuser and `>` otherwise, as psql does, also in a
  transaction (W3). It showed `~` in a transaction that `\begin` started.
  usql asks the database once for each connection, with the statement that
  dbmeta has for it (v0.52.0, its D309). A database with no statement, such
  as SQLite, shows `>`, and so does a statement that fails.
- `\uset` shows every setting as a table, `\uset NAME` shows one, and `\uset NAME
  VALUE` sets it and says so. A value is read as an argument of any meta command.
- `\set pager less` and `\unset quiet` are errors that say to use `\uset`, so a
  script or an `init.sql` that set a setting with `\set` must change. `:pager` is no
  longer a variable.
- The command line has `--uset NAME=VALUE`, or `-U NAME=VALUE`, and `-q` is
  `--uset quiet=on`. `--set` and `-v` give script variables only. psql's `-U`
  is the user name, and usql's is not: usql reads the user from the URL.

### The configuration: `config.yaml`, `\config` and `-O`

Every setting has a full name, SECTION.NAME, as in `print.border` (W80, D6).
The sections are `usql`, `print`, `vars`, `charts`, `env`, `connections`,
`history`, `editor` and `aliases`. `config.yaml` sets all of them, and
`\config` and `-O` set them by their full names.

The sections `history` and `editor` set the line editor, with the keys and
the meanings of the shell hail (W90). The module `github.com/xo/rline/config`
v0.3.0 reads them for both programs, so that the two cannot drift.

- `history.file`, `history.size`, `history.file_size`, `history.control`,
  `history.ignore` and `history.extglob` have the meanings of bash's
  HISTFILE, HISTSIZE, HISTFILESIZE, HISTCONTROL, HISTIGNORE and `shopt -s
  extglob`. `USQL_HISTORY` still wins over `history.file`. `\config`
  changes a key of `history` in a session. A new `history.file` reads that
  file, and the lines after it go to that file.
- The history keeps every line, a line that repeats the one before it too,
  as bash does when HISTCONTROL is not set. Before, rline moved a line that
  repeated to the end. `history.control: [ignoredups]` or `[erasedups]`
  leaves out the repeats.
- psql's variables HISTFILE, HISTSIZE and HISTCONTROL stay plain variables,
  and do not set the history.
- `editor.vi`, `editor.color`, `editor.style`, `editor.styles` and
  `editor.bindings` set vi mode, the colors of the input, the style of the
  colors, the style of one capture name of the grammar, and key bindings as
  the lines of an inputrc file. Each of them wins over the inputrc file of
  the user. `\config editor.styles.NAME VALUE` sets one entry of the map. A
  change of a key of `editor` in a session applies at once. A binding that
  `\config editor.bindings` replaces stays bound until usql exits.
- `editor.vi` and `editor.bindings` are not `usql.editor`, which still names
  the external editor of `\e`.
- The settings `syntax_hl`, `syntax_hl_style`, `syntax_hl_format` and
  `syntax_hl_override_bg` are gone. `syntax_hl` is `editor.color`, and
  `syntax_hl_style` is `editor.style`. The terminal decides the depth of the
  colors that `syntax_hl_format` set, as rline finds it, for the input and
  for the text of `\p`, `\sv` and `\sf`. The background of the terminal always stays, as
  `syntax_hl_override_bg: true`, its default, kept it. A setting with an old
  name is an error of an unknown setting, in `config.yaml`, `\uset` and `-U`.

- `\config` shows the sections `usql` and `print` as one table.
  `\config -all` shows every section, `\config SECTION` shows one section,
  `\config NAME` shows one setting, and `\config NAME VALUE` sets it. A
  connection URL shows its password as `xxxxx`, unless `-password` is given.
- `\pset`, `\uset`, `\set`, `\cset` and `\setenv` set the sections
  `print`, `usql`, `vars`, `connections` and `env`, as before. With no
  arguments, `\pset`, `\uset`, `\set` and `\cset` show their section as
  before, by the names without the section, such as `border`. Only `\config`
  shows the full names. `\cset` shows the names and the values in two
  columns, as `\pset` and `\uset` do, where it wrote `NAME = 'URL'`. It writes the password of a
  URL as `xxxxx`, and `\config -password connections` shows it.
- `--option NAME=VALUE`, or `-O NAME=VALUE`, sets a setting on the command
  line. `-v`, `-U`, `-N`, `-P` and the options that imply a setting, such as
  `-x` and `-q`, apply in the order that they are given, together with `-O`.
  A setting of the command line that fails stops usql, as an invalid `-v`
  stops psql. Before, only `-P` and `-N` stopped it.
- usql reads `config.yaml` with goccy/go-yaml, not with viper. A value keeps
  the text it is written with. Loading the file prints nothing. A setting
  that fails is an error that names the file, the line and the setting, on
  standard error, and usql goes on. Before, a named connection that failed
  printed a warning only at a terminal.
- usql reads `config.yaml` or `config.yml`. viper also read `config.json`,
  `config.toml` and others, and usql no longer does.
- The settings apply in this order: the defaults, which read `PAGER`,
  `EDITOR`, `VISUAL`, `SSLMODE`, `NO_COLOR` and `TERM_GRAPHICS`, then
  `config.yaml`, then `USQL_PAGER`, `USQL_EDITOR`, `USQL_SSLMODE`,
  `USQL_SHOW_HOST_INFORMATION` and `USQL_TERM_GRAPHICS`, then the command line,
  then `init.sql`, then the session. Outside a terminal, `term_graphics` is
  `none` unless the command line sets it.
- `config.yaml` no longer sets an option of the command line at the top of the
  file, such as `quiet: true`. Such a key is an error that names the section
  where it belongs, as `quiet: move it to usql.quiet`.
- `charts_path` is now `charts.path`. A file that still has `charts_path` gets
  an error, and the default `charts` applies.
- The `env` section adds variables to the environment of each command that
  usql runs: `\!`, a backtick, `\g |command`, `\o |command`, the pager and
  the editor. `\setenv` sets `env` too, and no longer changes the
  environment of usql. `\setenv NAME` removes the variable, where it set it
  to an empty string. `\getenv` reads the same environment as the commands.
- The `aliases` section holds meta commands of the user. With `tables: '\dt+'`,
  `\tables` runs `\dt+`. An alias runs as the text of `-c` runs, but leaves
  a statement in the query buffer. The words after `\NAME` are the variables
  `arg1`, `arg2` and on while the alias runs, and the variables get their
  old values back after it. A word that is not given leaves its variable
  unset. An alias cannot take the name of a meta command, and cannot run more
  than 16 aliases inside each other. Only `config.yaml` sets one.
  `\? commands` lists them.
- A password command gives the password of a connection whose URL has none,
  such as a command of a password manager (W17). Put `password_command` in
  the map of a named connection, or set `usql.password_command` for every
  connection. The command of the connection wins. `password_command` at the
  top of `config.yaml` is an error that says to move it to
  `usql.password_command`. usql runs the command through its shell, for
  `\c`, at start, for `\copy` and for `-W`. The command reads the protocol,
  the host, the port, the database and the username as `KEY=VALUE` lines on
  its standard input, and the first line of its output is the password. A
  status other than 0, or no output, gives no password, and `-W` then asks
  for one. usql stops a command that runs longer than the limit that the
  README states, with an error that names the command. usql runs no command for
  a URL with a password, a database file, a named connection of a driver and
  its parameters, or a dbfwd URL.
- `\? variables` names the section of each group of settings, and lists the
  settings by their names, as psql lists its variables.
- `USQL_SHELL` names the shell, before `SHELL`, as `USQL_PAGER` names the
  pager before `PAGER`. A shell named `cmd` or `cmd.exe` gets `/c`, and any
  other `-c`.
- `ROW_COUNT` is set after every statement, as psql sets it: to the number of
  rows that a query or `\gset` returns, to the number of rows that another
  statement changes, and to 0 when the statement fails. It was set only after
  a statement that returns no rows, so a script read the count of an earlier
  statement.

### The pager

The pager moved out of tblfmt into the new package `pager` of usql (W64).
tblfmt v0.21.0 and later have no pager. All
the output of an entry goes through it: the results of a query, the describe
commands, `\?`, `\drivers`, `\echo`, and the listings of `\config`, `\set`,
`\uset`, `\pset` and `\cset`.

- usql holds the output of an entry until it is as tall as the terminal or
  wider than it. Then it starts the pager, and gives it the held output and the
  rest. Output that fits goes to the terminal when the entry ends. Every format
  pages, CSV and JSON as well.
- The pager writes to the terminal, so less pages, takes its keys and draws its
  colors. Before, it wrote through the line editor and acted like cat.
- The shell runs the pager, so `PAGER="less -S"` works.
- `\pset pager off`, `on` and `always` and `\pset pager_min_lines` apply to all
  output. pager_min_lines is the number of lines the output must have before the
  pager starts, as in psql.
- The pager runs only when standard output is a terminal. `\o`, `\g FILE`,
  `\g |command` and `\watch` do not page.
- `\timing` prints the time after the pager exits, as psql does.
- The pager runs inside rline's `Session.Release`, and usql measures the
  terminal with `Session.Size`. Ctrl-C in the pager goes to the pager, and
  usql keeps running. Ctrl-Z stops both. The editor of `\e` and the shell of
  `\!` run the same way, so Ctrl-C in them no longer ends usql.
- An error goes after the output of its entry, not into the middle of it.
- When the shell cannot run the pager command, usql writes the output of the
  entry to the terminal and reports the error of the pager once. The shell
  exits with 127 when it does not find the command, and with 126 when the
  command is not executable. Before, the output was lost.

### The fields of a driver

What describes a database moved from `drivers.Driver` to dbmeta (D5):

- the lexical forms
- the old password that SQL Server, Vertica and Exasol need
- CQL's batches, which the grammar of usql now keeps as one statement
  (`BEGIN BATCH`, `BEGIN UNLOGGED BATCH` and `BEGIN COUNTER BATCH`). A batch that
  is not finished when `\g` is typed goes to the server as it is, and fails there.
- what happens to a trailing semicolon
- the case of column names
- the INSERT of `\copy`, with its placeholders and its batches (W29),
  whether every statement is a query, and the name of a product with no
  statement for its version
- scanning a column into the type that the driver reports (the MySQL family and
  Databend)

What describes the DSN moved to dburl: the defaults of the MySQL family
(`parseTime`, `loc` and `sql_mode`), SQLite (`loc`), Cassandra (`timeout`) and
Couchbase (`txtimeout`), which a URL can now override. A MySQL or SQLite URL that
writes `loc=UTC` keeps it.

`Process` is gone. The drivers that used it only to run every statement as a
query now come from dbmeta (`EveryStatementIsAQuery`). `BatchAsTransaction` and
`LexerName` are gone.

### Drivers

- `-tags duckdbwasm`, in a build for `GOOS=js`, builds usql with DuckDB
  built for WebAssembly, from github.com/xo/duckdbwasm, in place of the
  `duckdb` driver (W84). It is for usql in a browser. A database is in
  memory, unless the program that runs usql gives the driver a loader and a
  saver, as the demo of usql.app does. Then a database starts from its file,
  and DuckDB writes the file when usql closes it. duckdbwasm fetches
  its module of 40 MB when usql first opens a database, and checks it
  against a SHA-256 that it holds, so usql does not carry it. The module
  links DuckDB's SQLite extension, so `dk:` opens a SQLite file and reads
  its tables. It cannot write to a SQLite file, and a DuckDB in memory reads
  no SQLite file (duckdbwasm's D14). A build for
  another system with the tag links neither DuckDB driver. The README has no
  row for it, because dburl v0.60.0 defines its scheme only under the same
  tag. Under the tag, `duckdb:`, `dk:`, `ddb:` and `duck:` open it.
- `-tags sqlite3wasm` builds usql with SQLite built for WebAssembly, from
  github.com/xo/sqlite3wasm, in place of the `sqlite3` and `moderncsqlite`
  drivers (W84). It is for usql in a browser. A database is in memory, so a
  name such as `books.db` reads and writes no file, unless the program that
  runs usql gives the driver a loader and a saver, as the demo of usql.app
  does. sqlite3wasm v0.2.0 fetches its module when usql first opens a
  database, and checks it against a SHA-256 that it holds. The README has no
  row for it, because dburl v0.59.0 defines its scheme only under the same
  tag.
  The tests of `drivers`, `handler` and the root package pass under the tag.
  usql builds for `GOOS=js`, where the configuration directory is a file
  system in memory. tblfmt v0.24.1 no longer imports consolesize-go, which
  has no files for js. On js, tblfmt reads the width of the terminal as 0,
  as for a pipe, so the wrapped format uses the `columns` pset.
- postgres:// opens through pgx. lib/pq is the libpq driver. A build with
  libpq and no pgx gives postgres:// and its aliases to libpq, as a build
  with moderncsqlite and no sqlite3 does for sqlite3. The README lists pgx and
  postgres in one row, named PostgreSQL, and the package `drivers/postgres`
  is gone. The build tags `postgres` and `no_postgres` select pgx.
- pgx v5.14.0 fixes three vulnerabilities. One reaches a usql URL:
  with `sslmode=verify-ca` and no root certificate, pgx did not check the name
  of the host, so another server with a public certificate got the password.
  usql now refuses that server. A connection with `verify-ca`, no root
  certificate and a certificate for another host name now fails. Set
  `sslrootcert` to keep it.
- `no_pgx` and `no_postgres` leave pgx out of the binary. Redshift,
  CockroachDB, CrateDB and QuestDB then use libpq, through the new package
  `drivers/pgwire`.
- A driver that is built on another driver goes when that driver goes:
  `no_mysql` leaves out memsql, tidb and vitess, and `no_influxdb` leaves out
  influxql. `gen.go` reads this from
  the imports of the driver package.
- PostgreSQL prints more as psql does, with both drivers (W63). float4 has
  the digits of a float4, oid, xid, cid and xid8 are aligned to the right,
  and libpq prints time and timetz as psql does and not as a timestamp.
- A date, a time and a timestamp print as psql prints them, on each
  database where dbmeta v0.52.0 gives the kind of a column from its type
  (W60, dbmeta's D309). These are PostgreSQL, CockroachDB, CrateDB, the MySQL
  family, SQL Server, Oracle, SQLite and DuckDB:

  | Type                     | Before                          | Now                        |
  | ------------------------ | ------------------------------- | -------------------------- |
  | date                     | `2026-10-10T00:00:00Z`          | `2026-10-10`               |
  | timestamp                | `2026-10-10T12:34:56.5Z`        | `2026-10-10 12:34:56.5`    |
  | timestamp with time zone | `2026-10-10T12:34:56+07:00`     | `2026-10-10 12:34:56+07`   |

  An offset has its minutes and its seconds only when they are not zero, as
  in `+05:30`. A fraction of a second has no zeros at its end, and keeps each
  digit that the value holds, so a `datetime2` of SQL Server keeps 7 digits.
  A year before 1 AD ends with `BC`, as in `4713-01-01 BC`. An Oracle DATE
  holds a time of day, so it prints as a timestamp. A value that the driver
  gives as text, such as `infinity` or a time of pgx, prints as that text.
  `\gset` and `\gexec` get the same text as the table. A timestamp with a
  time zone prints in the zone of `\pset timezone`. When that is not set, a
  timestamp of PostgreSQL prints in the `TimeZone` of the session with both
  drivers, as psql prints it, and follows `SET TIME ZONE`. The pgx driver
  reads the zone with a new driver hook, `SessionZone`, because pgx gives
  the value in the zone of the machine. Another driver gives the zone ("Known
  gaps" says which).
  `\pset time` is now unset by default. A Go layout in `\pset time` prints
  every date and time with that layout, as before, and `\pset time
  RFC3339Nano` gives the output of the old default. A column of a type that
  dbmeta gives no kind, and the data of `\chart`, still print in RFC 3339.
  On PostgreSQL 18, pgcompare finds the aligned and unaligned output of
  date, time, timetz, timestamp and timestamptz the same as psql's with both
  drivers. Only the quotes of csv differ.
- `\pset timezone` moves no value of SQLite, because dbmeta gives no SQLite
  type a time zone (W60). It moved a TIMESTAMP column before.
- Both SQLite drivers read a date and a timestamp as SQLite stores them, as
  the `sqlite3` command line prints them (dburl v0.59.2, its D79). Before,
  dburl set `_loc=auto` for go-sqlite3, which moved a value with no offset
  from UTC to the zone of the machine, so that west of UTC a DATE printed
  the day before. It set `_timezone=Local` for moderncsqlite, which moved a
  value with an offset to the zone of the machine. go-sqlite3 now also
  returns a timestamp stored as a Unix integer in UTC. A URL that names
  `_loc=auto` or `_timezone=Local` still gets the old reading.
- An aligned table measures a cell by grapheme cluster (tblfmt v0.19.2), so
  an emoji with a skin tone, a flag, a keycap or U+FE0F keeps its column
  aligned (W63). From tblfmt v0.25.0, go-runewidth v0.0.32 gives the width,
  and tblfmt has no emoji code of its own. U+1F3F3 U+FE0F U+200D with nothing
  joined after it is now 2 columns wide, so its column has 1 column less of
  padding.
- Every format writes what psql 18 writes (tblfmt v0.21.0). An aligned table
  has no space after its last column, a tab becomes spaces, a result with
  columns and no rows has its header, and expanded, html and asciidoc output
  match psql. `\pset format` takes wrapped, latex, latex-longtable and
  troff-ms.
- A binary value prints as psql prints a bytea, on each database where
  dbmeta says which column types are binary: `\x` and lower case hex, and
  `\x` alone for an empty value. dbmeta says it since v0.27.0 (its D258),
  and v0.51.1 says it for Cassandra, SAP HANA, MySQL, Oracle, PostgreSQL,
  Presto, SQL Server, Trino and Vertica. v0.52.0 (its D309) adds a BLOB
  column of SQLite and DuckDB, through the drivers sqlite3, moderncsqlite
  and duckdb, which printed `\x00\xffA` where they now print `\x00ff41`. A
  SQLite expression with no declared type, such as `select x'00ff41'`, has
  no type name, so it still prints as `\x00\xffA`. tblfmt v0.21.1 writes the
  text in every format. usql printed
  a binary value with Go escapes before, as in `"\x15\x1C/\x00"`. An Oracle
  `RAW(16)` whose column name holds `id`, in any case, such as `staff_id`
  or `GUID`, is how Oracle stores a GUID, and prints as a lower case UUID,
  as a PostgreSQL uuid and a SQL Server uniqueidentifier print (dbmeta
  v0.30.1, its D263, with the column length from xo/oracle v0.3.0). Any
  other `RAW`, such as a hash, prints as `\x` and hex.
- A decimal that a driver returns with database/sql's Decompose method
  prints as psql prints a numeric (tblfmt v0.21.2): aligned to the right,
  with no exponent, and as a number in JSON. SAP HANA's DECIMAL failed to
  print before. The decimals of the dbimp drivers, such as ClickHouse,
  Trino and BigQuery, printed as left aligned text with an exponent, as in
  `1.5E+10`.
- A `float8`, and any 64-bit float, prints as psql prints it (tblfmt
  v0.22.1): with no exponent when its decimal exponent is from -4 to 14, so
  `1450817.032` where usql printed `1.450817032e+06`, and `1e+15` and
  `1e-05` otherwise. `numericlocale` groups a float as psql does, and
  expanded output follows `numericlocale`, `time` and `timezone`.
- `\pset format markdown`, or `-M` and `--markdown` on the command line as
  `-J` is for JSON, writes a table in markdown, with each column
  padded and its alignment in the delimiter row (tblfmt v0.22.0). It writes
  no title and no count of rows, and a blank line after each table, so that
  two tables stay apart.
- `\pset header_align` sets where the names of the columns go in the
  aligned, wrapped and markdown formats: `center` as psql (the default),
  `left`, `right`, or `column`, where each name goes to the side of the
  values of its column, as clickhouse-client does. psql has no such
  variable.
- JSON output is compact, one result set on each line, where it was indented
  before. `\pset json_indent N` indents it by N spaces, `on` is two spaces,
  `off` and 0 are compact, and `\pset json_indent` alone switches between
  compact and two spaces. `-P json_indent=2` sets it on the command line.
- A float that is not a number prints as PostgreSQL spells it (tblfmt
  v0.19.0): `NaN`, `+Inf` and `-Inf` print as `NaN`, `Infinity` and
  `-Infinity`. JSON output writes them as strings.
- A `uint` or a `uint64`, such as a MySQL `BIGINT UNSIGNED`, is a string in
  JSON output (tblfmt v0.19.0). The type decides it and not the value, so a
  column has one JSON type in every row.
- Each format writes a result set faster and with fewer allocations, with
  the same output (tblfmt v0.26.0).
- A column is aligned by its database type, as psql aligns it (dbmeta
  v0.18.0, its D245). Numbers, money and numeric identifiers such as oid go
  to the right, and every other type goes to the left. A money column now
  goes to the right in PostgreSQL. dbmeta records the types of 35 dialects.
  For a type that dbmeta does not record, usql aligns the column by its
  values, as before. ArangoDB, Athena, Cosmos, Databricks, InfluxQL,
  MaxCompute, Neo4j, Redshift, Snowflake, Spanner, SurrealDB and Tablestore
  record no types yet.
- Cassandra moves to `github.com/xo/cassandra`, and its scheme is
  `cassandra`, with `cql` as an alias (W45).
- Couchbase and Databend move to `github.com/xo/dbimp`.
- BigQuery, Cosmos DB, Athena, Databricks, Spanner, Snowflake and Exasol move to
  `github.com/xo/dbimp` (W49, W50, W56). Athena's scheme is `athena`, with
  `awsathena`, `s3` and `aws` as aliases. The URLs of Athena, Cosmos DB,
  Databricks, Snowflake and Exasol changed: `athena://key:secret@host/db`,
  `cosmos://user:key@account/db/container`, `databricks://token:pat@workspace/warehouse`,
  `snowflake://user:key@host/database/schema?role=r` (the password is the private
  key as base64url PKCS8 DER) and `exasol://user:password@host:8563/schema`.
  Every earlier URL must change. Cosmos DB reads only. They ran through usql on
  the hosted services, or their emulators, on 2026-10-11 (W55). Check each again
  by hand before the release: a query, a wrong credential, `\dt`, `\d` and `\copy`.
- New drivers:
  - CockroachDB, CrateDB, Neo4j, InfluxDB and InfluxQL
  - SurrealDB and ArangoDB
  - Pinot, rqlite and libSQL
  - Drill, Solr, Elasticsearch, OpenSearch and Druid, all read only
  - DynamoDB, which is dbimp's driver in place of godynamo, so the scheme
    `godynamo` goes and the URL needs a key and a secret (W43)
- Removed drivers:
  - mymysql, adodb, sapase and ignite
  - ql, Netezza, RamSQL and Dameng. A `dameng://`, `dm://` or `dm8://` URL
    now gives the error `unknown database scheme`, because dburl removed the
    schemes (W11). The error changed through dburl, not through a change in
    usql.
  - godror, which needed cgo and Oracle's client library. Use the oracle
    driver, which is pure Go.
  - Db2's ODBC setup in `contrib`
- flightsql moves to arrow-go v18.
- Hive and Impala move to dbimp's hive driver, pure Go, which replaces gohive
  and impala-go. The URL is
  `hive://user:password@host:port/database?httpPath=cliservice`, and
  `impala://` takes the same form. The driver speaks only the HTTP transport
  of HiveServer2. Hive needs `hive.server2.transport.mode=http`. The default
  port is 10001 for Hive and 28000 for Impala. The binary ports, 10000 on
  Hive and 21050 on Impala, no longer work, so every earlier URL must change.
  `auth=`, `service=` and `transport=` in a URL now fail, and a URL with no
  database no longer gets `default`. The driver has no transactions, and
  writes each argument into the text of the statement. Impala does not
  report how many rows a statement changed.
- Oracle moves from sijms/go-ora to `github.com/xo/oracle` v0.4.4, pure Go.
  PL/SQL that raises `NO_DATA_FOUND` now prints ORA-01403, where go-ora
  reported no error, so a script with `ON_ERROR_STOP` set stops there
  (xo/oracle v0.4.3, sijms/go-ora#798). A batch that waits on a lock returns
  on Oracle 19c, and a batch of 65,536 rows runs.
  A wrong user or password now prints ORA-01017, where go-ora printed
  "message code error", and usql prompts for the password. An error no longer
  ends with the line " error occur at position: N". The driver
  builds on 32 bit arm, so the oracle driver is no longer left out there.
  `ORACLE_SID` and `ORASID` no longer give the service name of a URL that has
  none. Write the service name in the path of the URL. usql registers the driver with no hooks,
  and the prompt for a refused password comes from the method
  `AuthenticationRefused` of the driver's errors (W66).
- xo/cassandra v0.2.2 reports a refused credential itself (W66), so usql
  registers Cassandra with no hooks. usql now also prompts for a missing
  password on Cassandra, which it did not before.
- xo/odbc v0.3.0 reports a refused credential itself (W66). usql now also
  prompts for the password when PostgreSQL refuses it through psqlODBC, which
  reports it as state 08001 and not in class 28. A locked or expired login no
  longer prompts on SQL Server and MySQL.
- MaxCompute and Tablestore move to `github.com/xo/dbimp` (dbimp v0.23.0,
  dburl v0.54.0), and dbmeta v0.16.0 reads their metadata. The URLs are
  `maxcompute://id:key@host/project` and
  `tablestore://id:secret@host/instance`, and every earlier URL must change.
  A host that is not `service.<region>.maxcompute.aliyun.com` needs the
  option `region`. A Tablestore host of the form `instance.region` gets the
  suffix `.ots.aliyuncs.com`. The scheme and the build tag of Tablestore are
  `tablestore`, with `ots` and `ot` as aliases, and the tag `ots` is gone.
  Neither driver has parameters or transactions. MaxCompute writes each
  argument into the statement, and the server cuts a result at 10,000 rows
  with no error. Tablestore sends one statement in each request and holds the
  whole result in memory. Neither ran against the hosted service through usql.
  Check each by hand before the release: a query and a wrong credential.
- Avatica moves to `github.com/xo/dbimp` (W39). Its URL is
  `avatica://user:password@host:port` and not `http://`. Check it against
  the standalone server and Phoenix.
- ClickHouse moves to `github.com/xo/dbimp` (W42). It speaks HTTP only, on
  port 8123 or, with `tls=true`, 8443. The native protocol and port 9000 are
  gone, and so are the `+http` and `+https` transports and the options of
  `clickhouse-go`, such as `secure=true`.
- Trino and Presto move to `github.com/xo/dbimp/trino` (W40). A URL with no
  user connects as `user`. `trs://` and `trinos://` are gone. Presto has
  `\copy` now.
- ODBC moves to `github.com/xo/odbc` (W40), which needs no cgo. Its URL is
  `odbc+<driver>://user:pass@host:port/db` with the settings of the ODBC
  driver in the query. dburl no longer adds a port, a host or a ServiceName,
  and a URL with no driver is an error. A URL with no host and a path, such
  as `odbc+sqlite3:/path/to/file.db`, keeps its driver (dburl v0.55.2).
  The path of the URL means what the ODBC driver needs (xo/odbc v0.3.0, its
  D28). SQL Server takes the instance and the database, SQLite and DuckDB
  take the path of the file, and every other driver takes the whole path as
  the name of the database. The driver once kept only the part after the
  last `/`, so `odbc+sqlite://home/ken/a.db` made `a.db` in the current
  directory. That URL has the host `home`, and SQLite and DuckDB now refuse a
  host other than `localhost`, with an error and no file.
- MaxCompute, Tablestore and YDB choose TLS with `tls=true` (W41), and
  `yds://` and `ydbs://` are gone. MaxCompute and Tablestore use TLS by
  default.
- The registry is keyed by the scheme of dburl.

### Where usql keeps its files

usql reads and writes no file of its own in the home directory. It follows
the XDG Base Directory specification on Linux and other Unix systems.

- The history is `$XDG_STATE_HOME/usql/history`, which is
  `~/.local/state/usql/history` when `XDG_STATE_HOME` is not set. It is
  `~/Library/Application Support/usql/history` on macOS and
  `%LocalAppData%\usql\history` on Windows. usql makes the directory.
  `USQL_HISTORY` still names another file.
- `~/.usql_history` is not read, and its entries are not moved. The format
  of rline differs from that of gohxs/readline.
- At a terminal, usql prints a warning at start when it cannot make the
  directory or read the file, and then does not save the history.
- The startup script is `init.sql` in the configuration directory, next to
  `config.yaml`: `$XDG_CONFIG_HOME/usql/init.sql` or
  `~/.config/usql/init.sql`. `USQLRC` still names another file, and `-X`
  still skips it. `~/.usqlrc` is not read.
- When usql starts at a terminal and the configuration directory does not
  exist, it makes the directory, with a `config.yaml` and an `init.sql`. Each
  key of `config.yaml` is commented out and shows its default, and `init.sql`
  holds only comments, so neither changes a setting. When the directory
  exists, usql writes nothing, even when a file is missing. A run that is not
  at a terminal, or that has `-c`, `-f` or `--dump`, writes nothing.
- `config.yaml` no longer runs an `init:` script. usql prints an error, with
  the path of `init.sql`, when the file still holds one.
- The `.usqlpass` password file is gone, with no warning. Named connections in
  `config.yaml` replace it. Tab completion no longer offers its entries.
- `_samples/usqlrc` is now `_samples/init.sql`, and `_samples/usqlpass` is
  gone.

### Other

- The code of the command is the package `github.com/xo/usql/cli` (D9).
  Another program runs usql with `cli.Main`, and gives it the command line,
  the streams, a terminal, the directory and the environment. The demo of
  usql.app runs usql this way, inside the hail shell in a browser (W84).
  `cli.Config` also gives usql the files that it reads and writes, and what
  runs its programs, such as the shell of `\!`, the editor and the pager
  (W94, W105). The demo gives usql the files and the programs of the shell, so
  that `\i`, `\o`, `\w`, `\cd`, `\!`, `\e`, `\chart spec=` and the pager work
  in the browser.
  The history file still uses the process.
- On PostgreSQL, CockroachDB, CrateDB and Redshift, usql names itself as the
  application, as psql does: the server shows `usql` in
  `pg_stat_activity` and `\dconfig` (W46). An `application_name` in the URL
  wins. dburl v0.59.1 adds it.
- `--dump`, or `-D`, writes the connected database as a usql script, to
  standard output or to the file of `-o`, and `usql -f` loads it. It works
  for each database that dbmeta can dump, and dbmeta builds every statement
  (W77). A dump of any other database is refused, and the refusal names the
  databases that can be dumped. The script stops at the first error, and its
  `\restrict` line stops a meta command that a value could smuggle in.
  Hidden long options write only the schema or only the rows, choose schemas
  and tables, and write for another database with `--target`. A dump to a
  file replaces the file only when it is complete.
- A dump of a database with no transactions, such as ClickHouse, Cassandra,
  rqlite or InfluxDB, reads outside a transaction, and a warning says so
  (W102).
- dbmeta reads some databases for a dump but does not write them, such as
  Trino, Elasticsearch and InfluxQL. A dump of one of them must name another
  database with `--target`. Without it, the dump is refused, and the refusal
  names the databases that a dump can be written for. The InfluxQL driver
  gives the name of the series before the columns of each row, and the dump
  drops it.
- A decimal column with no precision, such as a SQLite column declared
  `numeric`, is written as the floating point type of the target, such as
  `DOUBLE` on DuckDB, when the dump has `--allow-lossy`. A warning then says
  that the float is not exact. Without the option, the dump is refused.
  Before, `--allow-lossy` did not help, and a dump of such a column to
  DuckDB, MySQL, SQL Server and the other targets that dbmeta's D320 lists
  was refused.
- usql ends a statement at the first `;` that is not escaped, or at a meta
  command that runs the query buffer, such as `\g`. So a dump writes each `;`
  that would end a statement early as `\;`. A procedure of SQL Server with
  several statements and no `BEGIN ... END` then loads whole. Before, it
  loaded with only its first statement, and the others ran as queries. The
  grammar of the target decides which `;` to escape (W82).
- A dump goes to a temporary file first, and its destination gets it only
  when it is complete, so standard output and a command after `|` get a whole
  script or nothing. When the database fails to read the rows, the dump waits
  and starts again in a new transaction, at most 3 times, and says so on
  standard error. A value that the dump cannot write stops it at once. Oracle refuses with ORA-01466 to read a table that was made a few
  seconds before the transaction started. Inside a transaction that `\begin`
  started, `\dump` writes as it reads, and does not start again.
- A dump prints a warning on standard error for each object that it does not
  write, and for each table or materialized view that it writes without a
  part of it, such as its partitions. Before, only a comment in the script
  named such an object, or a column whose values the copy does not get, such
  as an Oracle REF (W82).
- The banner, `Connected with driver ...`, is written only when usql reads
  from the terminal and writes to it, as psql writes its banner. Before, usql
  wrote it whenever the input was a terminal, so `usql URL -D > dump.sql` at
  a shell put it on the first line of the dump, which then did not load, and
  `usql URL -c ... > out.txt` put it in the output.
- `\dump [OPTIONS] [FILE]` writes the same script from inside usql, to the
  output, to a file, or to a command after `|`. It takes the options of
  `--dump`, written as `-NAME`, from the same table, so the two write the
  same script with the same options (W77). Inside a transaction that
  `\begin` started, it reads in that transaction.
- `\dump -format sql|json|yaml`, and `--format` after `--dump`, choose what
  a dump writes (W77). `sql` is the script, and the default. `json` is
  dbmeta's snapshot of the schema, which dbmeta can read back, and `yaml` is
  the same snapshot as YAML, with the same keys in the same order. A
  snapshot holds no rows. It takes the patterns and `-schema-only`, and
  refuses `-data-only`, `-target`, `-allow-lossy`, `-allow-text` and
  `-restrict-key`. It needs no target, so a database that dbmeta reads but
  does not write, such as Trino, gives a snapshot without `--target`.
- A dump with `-schema-only` keeps the settings at the start of the script,
  as pg_dump does. Before, it left out `SET check_function_bodies = false`,
  so on PostgreSQL a function of LANGUAGE sql failed to load before its
  tables existed. A dump with `-data-only` keeps them too.
- `\gset` with a query that returns no row gives psql's error, `no rows
  returned for \gset`. usql stopped with a panic before.
- `USQL_DSN` names the DSN to open when the command line names none. A
  program that holds a password, such as one that forwards a port, can run
  usql with it and keep the password out of the argument list, which every
  user of the machine can read. A DSN on the command line wins, and `\c`
  never reads the variable. usql removes it from its environment after it
  reads it, so that `\!`, the pager and the editor do not get it. There is
  no variable for the password alone, and `USQL_PASSWORD` is still the
  variable of `-W`.
- usql opens a database in Kubernetes from a URL such as `k://pg.prod/app` or
  `k8s+cnpg://pg.prod/app`, through dbfwd v0.3.2 and `kubectl port-forward`.
  dburl v0.57.0 parses the `k8s` scheme, with the aliases `k`, `kc`, `k8`,
  `kube` and `kubernetes`. The type after `+` takes dburl's aliases, so
  `k+pg://` is PostgreSQL. The password comes from the Secret, so `-W` gives
  an error. The banner and `\conninfo` name what the forward reached, and the
  prompt shows the host from the URL. A lost forward stops each statement
  with its reason, and `\c` with no argument starts it again. usql stops the
  forward on `\c`, `\Z` and at exit.
- dbfwd v0.4.0 reads the CA and the certificate of a TLS endpoint of
  Elasticsearch, OpenSearch, Solr and ArangoDB from the Secret of its
  operator. It reads no key. It sets `tls_ca` and `tls_server_name` in the
  URL, so the driver checks the certificate of the server through the
  forward. A key that the URL already holds wins. dbfwd v0.4.0 also forwards
  to a MaxScale of mariadb-operator.
- The elasticsearch, opensearch, solr and arangodb drivers take `tls_ca`,
  `tls_server_name` and `tls_skip_verify` in the URL (dbimp v0.27.1, its
  D238).
- The Cosmos DB driver writes with `INSERT`, `UPDATE` and `DELETE` (dbimp
  v0.27.2, its D242). `UPDATE` and `DELETE` find a document by its `id`.
  `UPSERT`, `DROP`, `RETURNING` and transactions fail with an error. `\copy`
  and `--dump` still refuse Cosmos DB, because dbmeta reads no tables of it.
- The elasticsearch, opensearch and solr drivers write with `INSERT`,
  `UPDATE` and `DELETE` through the document API (dbimp v0.28.0, its D243).
  `UPDATE` and `DELETE` find one document by its id. dbimp's D243 is still
  proposed.
- The describe commands, `\l` and `\lo_list` take psql 18's modifier `x`,
  which shows one result in expanded mode, such as `\dtx` or `\dSx t`. The
  modifiers go in the order `S`, `x`, `+`, so `\dtx+` works and `\dt+x` does
  not. `\dx` is still the extensions, and `\dxx` shows them expanded.
- `\restrict KEY` and `\unrestrict KEY` work as in psql 18. pg_dump 18
  writes them on the first and the last line of a plain dump. Between them,
  statements run and no meta command does, so a meta command in the data of
  a dump cannot run. Before, usql printed "Invalid command" for both lines.
- `\errverbose` shows the error of the last statement that failed, with every
  field that the driver gives, in psql's verbose layout for every database:
  `ERROR:  CODE: MESSAGE`, then `LINE` and a caret where the server gives a
  position, then one `NAME:  value` line for each other field. PostgreSQL,
  through pgx or lib/pq, matches psql. MySQL gives its SQLSTATE and its own
  number, SQL Server its number, level, state and line, and SQLite its result
  codes. A driver library with no package in usql gives its fields through a
  method `ErrVerbose`, which usql finds with `errors.As`: Oracle (xo/oracle
  v0.4.1), Cassandra (xo/cassandra v0.2.4), ODBC (xo/odbc v0.4.1) and the 27
  drivers of dbimp (v0.25.2). Each library moved to psql's layout on
  2026-11-08, and was checked against a live server. dbimp v0.26.1 adds Hive
  and Impala, through its hive driver, which also has the method. Another
  driver shows the error as usql prints it.
- `\gdesc` shows the name and the type of each column of the query in the
  buffer, without running it, as psql does. It works on PostgreSQL and the
  databases on pgx, which prepare the query and name its types with dbmeta,
  and on SQL Server, through `sp_describe_first_result_set`. Any other
  database refuses it, because it can describe a query only by running it.
- `\df PATTERN TYPES...` lists only the functions whose arguments have the
  types, and `\do PATTERN [LEFT] RIGHT` the operators whose operands do, as
  in psql. `-` means no argument. Only PostgreSQL and CockroachDB match the
  types, and another database says so (dbmeta v0.36.0).
- `\list` and `\html` are psql's long names of `\l` and `\H`.
- At a terminal, `help`, `quit` and `exit` typed alone on a line, with or
  without a `;`, show the help, or quit, as psql does and as usql did before
  the input moved to transit. Inside a statement they are part of the
  statement.
- `\hist [COUNT]`, with the alias `\history`, shows the history of the line
  editor, with the number of each entry, as bash's `history` does. `\s [FILE]`
  shows it as psql does, or writes it to a file.
- `\k` lists the databases that usql can reach in Kubernetes, with the URL
  that `\c` opens. `\k` lists the current namespace, `\k -A` every
  namespace, `-n NAMESPACE` one namespace, and `--context NAME` another
  context. A scope narrows the list, such as `pg*`, `pg*.prod` or `cnpg://*`,
  and its `k://` is optional. `\k+` adds the roles, the ready pods, the
  databases and where the password comes from. No Secret is read. The URLs
  carry `?context=` only when `\k` named a context.
  `\kube` is an alias for `\k`.
- `\e`, `\p` and `\w` take `-raw`, and no longer take `-exec`. Each writes the
  query buffer with its variables replaced, as usql sends it, and `-raw`
  writes it as it was typed. `\e` opened the typed text before, and opens
  the replaced text now. `\p -raw` and `\w -raw` were not read before, and
  `\w -raw FILE` wrote to a file named `-raw`. `\raw` is `\p -raw`, and
  `\exec` is an alias for `\p`.
- `\?` has new sections, closer to psql's order. `\config`, `\pset`, `\uset`
  and `\cset` are in Settings, and the section Variables is gone. `\set`,
  `\unset`, `\prompt`, `\restrict` and `\unrestrict` are in
  Control/Conditional.
  `\k` is the last command of Informational, which starts with the line of
  psql that explains S, x and +.
  `\? commands` has a line of its own, and shows every alias.
- On Windows, a path on the drive `K:`, such as `K:\data\app.db`, now parses
  as a `k8s` URL and fails. Write it as `file:///K:/data/app.db`.
- `\c` closes the connection that it replaces. Before, the pool of the old
  connection stayed open until usql exited. usql also closes the connection
  at exit, and rolls back a transaction that is still open.
- tblfmt v0.23.0: with `numericlocale`, a number uses the digits, the group
  sizes, the decimal point and the minus sign of the locale. On Windows, the
  html, asciidoc, latex, latex-longtable, troff-ms and vertical formats end
  each line with `\r\n`. The unaligned format ends its last line with a
  newline, not with `recordsep`, as psql does. The markdown format writes a
  backslash as `\\`.
- The line editor keeps 500 entries of history as psql does, where it kept
  200, and does not redraw the line while more keys wait, so a paste
  without bracketed paste is no longer slower with each row (rline v0.6.0).
  usql warns once when the history file cannot be read or written. Keys
  typed or pasted right after the start are no longer lost at a terminal
  that does not answer the query for graphics, such as Emacs or a serial
  console (rasterm v0.1.22). Keys typed while usql asks the terminal whether
  it draws images are no longer lost: rasterm v0.1.23 keeps them, and rline
  v0.8.0 reads them first. Before, `select 1;` typed at once ran as `elect
  1;`. usql asks the terminal once, when it starts, and before the line
  editor reads the terminal (rasterm v0.3.1). One write asks for Kitty, the
  name of the terminal, Sixel and the size of a cell. When the terminal has
  more than one protocol, usql uses Kitty, then iTerm, then Sixel. In tmux, usql
  asks tmux for the terminal of its client. Before, usql asked only when it
  drew the logo or a chart, and it read the environment variables first.
  `-O usql.term_graphics=kitty` now draws a chart outside a terminal, as
  the README says. Before, rasterm also needed `TERM_GRAPHICS`. The
  prompt starts after output that did not end its row, as after `\echo -n`,
  and a `[x]` in a prompt stays as it is written.
- An `INSERT`, `UPDATE` or `DELETE` with `RETURNING` prints its rows, as in
  psql, on PostgreSQL, CockroachDB, SQLite, DuckDB, MariaDB and Firebird, and
  so does SQL Server's `OUTPUT` without `INTO`. It printed only its tag.
  dbmeta now decides from the whole statement whether it returns rows (its
  D264), and `drivers/qtype.go`, which looked at the first words only, is
  gone.
- The prompt's `%/` shows the current database, which dbmeta reads after the
  connection and after a `USE` (its D265). On SQL Server with
  `?database=northwind` it was empty, and after `USE master` it showed the
  old database.
- A foreign key to a table outside the search path names its schema, as in
  `REFERENCES hr.departments(id)`, and a name is quoted only when the
  database would not read it back as written, so SQL Server's `Customers`
  has no quotes.
- Input from `-f`, a pipe or `\i` runs a last statement that has no `;`, as
  psql does. Before, it was dropped and usql exited with status 0.
- `\if`, `\elif`, `\else` and `\endif` work as in psql (W36). Before, they
  did nothing, and every branch ran.
  - Blocks nest. The expression is a boolean, read after its variables are
    replaced: true, false, yes, no, on, off, 1 or 0, in any case, or a unique
    prefix of one. Any other value is an error, and the branch does not run.
  - A branch that does not run sends no statement, runs no meta command
    other than these four, and replaces no variable. Its statements do not go into the
    query buffer, and a file that its `\i` names is not read.
  - An `\elif` or `\else` after `\else`, and an `\elif`, `\else` or
    `\endif` with no `\if`, are errors with psql's text.
  - The terminal, the text of `-c`, and each file of `-f` and `\i` have
    their own blocks. When one ends inside a block, usql prints psql's error
    `reached EOF without finding closing \endif(s)`. The exit status does not
    change, as in psql, unless on_error_stop is on.
  - At a terminal, `%R` in the prompt shows `@` in a branch that does not
    run. A statement or a meta command there prints that it is ignored, and
    Ctrl-C leaves the innermost block, as in psql.
  - An unknown meta command prints `Invalid command \foo. Try \? for help.`,
    where it printed `error: unknown command`.
- The `editor` setting runs through the shell, as psql runs it, so it can
  hold arguments, as in `code --wait`. With no editor set, `\e` runs `vi` on
  a new file, where it failed.
- `\uset fetch_count N`, psql's FETCH_COUNT, shows a result in groups of N
  rows, so that a large result does not have to fit in memory. A result of a
  million rows took 627 MB in the aligned format, and takes 71 MB with
  `fetch_count 1000`.
- `\copy` passes each value as its `Value()`, so a NULL reaches a driver
  whose prepared statement takes only plain values, such as csvq's.
- Tab completion folds the typed text as the database folds a name, so `ord`
  and `ORD` both find `orders` on PostgreSQL, and quotes a name that needs it,
  such as `"MyTable"` or `"Order Details"`. After `ALTER` or `DROP` of a
  kind, it offers the names of that kind. After `CREATE`, `ALTER` and `DROP`,
  it offers the words that the grammar of the database allows, so SQLite is
  not offered `DROP DATABASE`.
- A single-quoted argument of a meta command decodes as psql decodes it:
  `'\q'` is `q`, `'\61'` is `1`, `'\x4'` is the byte 4, and `'\u0041'` is
  `u0041`. A variable in a command between backticks is replaced, and
  `:'name'` is quoted for the shell.
- `\d` of a temporary relation is titled `Table`, `View` or `Sequence`, as in
  psql, where usql wrote `Temporary table`.
- `\ss` needs a table. Its help named a QUERY form that did not exist.
- `\pset recordsep` says `Record separator is`, where it said `Field
  separator is`.
- The README says where usql looks for `config.yaml`: `--config`,
  `USQL_CONFIG`, then the configuration directory of the system, which
  follows `XDG_CONFIG_HOME` on Linux and not on macOS. The help names the
  macOS directory with its `/usql`.
- The sample `config.yaml` no longer has a `queries:` section, which nothing
  read.
- A SQL Server `uniqueidentifier` prints in lower case, as a PostgreSQL `uuid`
  does, so that a column of UUIDs prints the same on both. SQL Server's tools
  print it in upper case.
- A SQL Server `real` prints as sqlcmd prints it, `4.9`, where it printed
  `4.900000095367432`. go-mssqldb widens a `real` to a float64, and usql now
  reads it back as a float32.
- A session runs on one connection, as psql runs one (W67). A `SET`, a
  temporary table or a variable of the session holds until the connection
  ends. Before, each statement ran on whichever connection of the pool was
  free, and on SQL Server a `SET` never held, because go-mssqldb resets a
  connection that the pool takes back. When the connection is lost, usql says
  so, opens a new one, and runs the statement again.
- A large statement read from a file, such as an `INSERT` of many rows, no
  longer costs memory with the square of its size (W68). An `INSERT` of 830
  rows ran out of memory at more than 4 GB, and now takes 87 MiB.
- `\conninfo` prints a table titled Connection Information, as psql 18 does:
  the driver, the database, the user, the host, the port, whether a password
  was used, the version of the server, and the URL. pgx adds the backend PID,
  SSL, superuser and hot standby rows of psql. The password shows as xxxxx.
  `\conninfo -password` shows it, and adds the DSN.
- `size.sh` measures what each driver adds to the binary (W32). It measures
  each driver alone, against the build with no driver, and splits that
  build by module (W93).
- `go run gen.go -examples` writes the examples of the README from what usql
  prints, against SQL Server with dbmeta's fixture `examples`. CONTRIBUTING.md
  says how.
- The tests against databases are back, on servers that dbmeta's `dbrun`
  starts (W37). They started containers of their own, and were removed for
  that. `TestConnect`, `TestDescribe` and `TestCopy` in
  `drivers/dbrun_test.go` read the URL of the database from `USQL_TEST_URL`,
  and skip when it is not set. `TestDescribe` records what the describe
  commands print on dbrun's fixture `examples`, in `drivers/testdata/dbrun`,
  for PostgreSQL 18, SQL Server 2025, MySQL 26.7, Oracle 26ai, SQLite,
  moderncsqlite and DuckDB. `TestCopy` runs `\copy` between the database and SQLite, both ways.
  CONTRIBUTING.md says how to run them.
- CI runs these tests through `dbrun` (W38) on each push, for PostgreSQL 18,
  SQL Server 2025, MySQL 26.7, Oracle 26ai, SQLite and DuckDB. Every other
  database is tested locally (W2).
- usql parses its command line with `github.com/xo/ox`, in place of cobra,
  pflag and viper (W83). `usql --help` follows the layout of `psql --help`:
  the usage line `usql [OPTION]... [DSN]`, then the sections "General
  options", "Input and output options", "Output format options" and
  "Connection options", and text at the end. `-?` shows the help, and `-V`
  the version. `--help=commands` lists the meta commands and
  `--help=variables` lists the variables and settings, as in psql. Four options of psql are new: `-d`/`--dbname` names the DSN,
  as the argument does, `-l`/`--list` runs `\l` and exits, `-E`/`--echo-hidden`
  sets `usql.echo_hidden`, and `--output` is the long name of `-o`, with
  `--out` as a hidden alias. The text of the help is in package `text`, for a
  translation later. `-h` still fails at once, because psql's `-h` is the host. An
  error of the command line names the option first, as in `--nope: unknown
  flag`. A stripped build is 692,544 bytes smaller. A `USQL_` variable no
  longer sets an option of the command line, as `USQL_QUIET=true` did
  through viper. `USQL_CONFIG`, `USQL_DSN` and the variables of the
  settings, such as `USQL_PAGER`, still work.
- The message that usql connected goes to the terminal and not to the pager,
  so a long version of the server does not open the pager.
- The Releases badge drops `sort=semver`, on which shields.io times out.
- The README ends with the bar of links to the sister projects.
- `docs/BACKLOG.md` is new. It lists the planned work, each item with a W
  number.
- `internal/cmd/pgcompare` compares the output of every PostgreSQL type with
  psql (W63).
- `gen.go` lists Trino and Presto in a fixed place in the README table of the
  base drivers. Before, the two rows changed places on each run.
- When the command of `\g |command` quits before it reads all the output, usql
  closes the pipe and waits for the command. Before, it left both.
- The Release workflow runs only for a version tag, and builds amd64 and
  arm64 for Linux on runners of their own arch (D7). It builds both arches for
  macOS on an Intel runner. The Test workflow cross builds 32 bit arm on each
  push. Scheduled workflows keep the Homebrew formula and the
  AUR packages `usql` and `usql-bin` at the latest published release, and
  Announce Release only posts to Discord.
- `\chart spec=NAME` draws a Vega-Lite spec from the directory of
  `charts.path`, with the rows of the query as its data. usql reads `NAME`,
  `NAME.json` or `NAME.vl.json`, and refuses a name that leaves the directory.
  `size` and `bg` apply only when the spec has no `width`, `height` or
  `background`, and an option that describes a chart, such as `title` or
  `type`, is an error with `spec`.
  Before, usql read `charts.path` but no command used it.
- `\chart type=` also draws `area`, `scatter`, `histogram`, `heatmap`,
  `boxplot` and `candlestick`. The options `x`, `y`, `color`, `value`, `open`,
  `high`, `low`, `close` and `volume` name the columns. `stack`, `orient` and
  `bins` set the shape. When the columns of a chart are not clear, `\chart`
  prints an error that lists them (W104).
- `\chart source` writes the Vega-Lite spec of a chart, for a file of
  `charts.path`. It needs no terminal graphics and no renderer (W104).
- `\chart` reports an option, a type or a column that it does not know. Before,
  it ignored an unknown option (W104).
- A line chart with dates in order has an axis of time. Before, each date was a
  label such as `2026-01-01T00:00:00Z`, and the labels hid each other. The axis
  title of a chart with one series is the name of its column (W104).
- usql exports the facts of its help for the reference pages of usql.app.
  Package `cmdline` defines the options of the command line, which package
  main uses, and `cmdline.Options` lists them. `help.Sections` of package
  `metacmd/help` lists the meta commands, and `gen.go` writes it with
  `metacmd/descs.go`. `env.HelpSections` lists the sections of the
  configuration with their settings, print options and variables, and
  `env.HelpEnviron` lists the variables of the environment. None of these
  packages links a driver, the handler, rline or the chart renderer. The help
  that usql writes is the same as before.
- `usql -f -` reads the script from standard input, as psql does (W24). An
  error names the input `<stdin>`. A second `-f -` runs nothing. `-c -`
  runs the text `-`, as in psql.
- usql sets psql's automatic variables (W3). After each query it sets
  `ERROR`, `SQLSTATE`, `LAST_ERROR_MESSAGE` and `LAST_ERROR_SQLSTATE`. After
  `\!` and a backtick it sets `SHELL_ERROR` and `SHELL_EXIT_CODE`. On
  connect it sets `DBNAME`, `HOST`, `PORT`, `USER`, `SERVER_VERSION_NAME`
  and `SERVER_VERSION_NUM`, and it unsets them on disconnect. At start it
  sets `VERSION`, `VERSION_NAME` and `VERSION_NUM`. `SQLSTATE` is empty for
  a driver that gives none, such as SQLite and SQL Server.
  `SERVER_VERSION_NUM` is the version as one number, such as 180006 for
  PostgreSQL 18.6, from dbmeta (v0.52.0, its D309). It is not set for a
  database that has no such number, such as SQLite.
- `TestNoDriverWritesProcessState` in `globalstate_test.go` fails when the
  init function of a driver changes global process state, such as the
  default logger, `flag.CommandLine` or `http.DefaultServeMux` (W20). It
  found five drivers that do, and W89 holds them.
- `TestDocNumbers` in `docs_test.go` checks the numbers that the documents
  state against the code (W19).
- `.github/workflows/vuln.yml` runs govulncheck on each push, on each pull
  request and once a day. It fails only for a known vulnerability in code
  that usql calls (W87).
- Each release attaches `usql-VERSION.vex.json`, an OpenVEX document from
  govulncheck. A scanner that reads it can stop reporting a vulnerability in
  code that usql does not call (W87).
- usql has an apt repository for Debian and Ubuntu, at apt.usql.app, for
  amd64 and arm64 (W86). Each package is the static binary of a release, and
  depends on nothing. `.github/workflows/apt.yml` keeps it at the latest
  release, with the packages of the last three releases.
- usql has an RPM repository for RHEL, CentOS Stream, Rocky Linux, AlmaLinux,
  Oracle Linux, Fedora, Amazon Linux and openSUSE, at rpm.usql.app, for
  x86_64 and aarch64 (W91). Each package is the static binary of a release,
  and depends on nothing. `.github/workflows/rpm.yml` keeps it at the latest
  release, with the packages of the last three releases. The packages and the
  index are signed with the key of the apt repository.
- The Release workflow can sign the Windows binary through SignPath
  Foundation, and sign and notarize the macOS binaries with a Developer ID
  (W92). Each is off until a maintainer sets its secrets and its variable,
  `SIGNPATH_ENABLED` or `APPLE_SIGNING_ENABLED`. The Windows binary has a
  version resource, which go-winres writes, with the product name and the
  version. `build.sh -p` packs the binary of an earlier build again, after it
  is signed. The notes of a release link to the code signing policy at
  usql.app when SignPath is on. Both are off for v0.22.1, so its binaries
  are not signed. Signing is planned for v0.23.0.
- `docs/SECURITY.md` is the security policy (W87). A vulnerability is
  reported through the private vulnerability reporting of GitHub, and only
  the latest release gets a fix. The policy says how usql checks its modules
  with govulncheck and the VEX file. The maintainer turned on private
  vulnerability reporting on 2026-12-26.
- Each release archive holds the man page `usql.1`, the static archives too
  (W34). `usql __docs man` writes it, from the options of the command line.
  Its date comes from `SOURCE_DATE_EPOCH`, or from the commit of the version
  tag, so each build of a version writes the same page.
- Each release archive also holds `usql-commands.1` and `usqlrc.5` (W34).
  `usql __docs usql-commands` writes usql-commands(1), the meta commands in
  the sections of `\?`, and the variables and the settings in the sections of
  `\? variables`. `usql __docs usqlrc` writes usqlrc(5), the formats of
  `config.yaml` and `init.sql`, with the default of each setting. It also
  says that usql no longer reads `.usqlpass`, and what replaces it. The names,
  the descriptions and the defaults come from the code, and the prose is
  written in `cli/manpage.go`. The dates are those of `usql.1`.
- A new workflow, `.github/workflows/winget.yml`, adds each release to the
  winget package `usql.usql`, with the zip of windows-amd64 (W10). It does
  nothing until the maintainer forks `microsoft/winget-pkgs`, stores a token,
  submits the first version by hand, and sets `WINGET_ENABLED` to `true`.
  The README says that winget does not have usql yet.
- `\erd` draws an entity relationship diagram of the tables of the current
  schema, with zuzu, in the terminal or to a file as SVG or PNG (W95). Each
  table shows its columns, their types and the primary key, and each foreign
  key is a line. dbmeta gives the schema, the tables, the columns and the
  keys. usql writes the diagram as a Mermaid `erDiagram` or, with
  `syntax=dot`, as Graphviz DOT, and `\erd source` writes that text. The
  default syntax is Mermaid, which the maintainer chose on 2026-12-12.
  `size=WxH` sets the size of the image or of the SVG file. Tables that no
  foreign key joins are packed in rows, not drawn in one long row.
- `\gexec` reads every row of its query before it runs any statement, as
  psql does. On SQL Server, `\gexec` hung when its query returned more than
  a few rows, because go-mssqldb cannot start a query on the connection
  while the rows of another are still open. `TestGexec` runs 64 statements
  on each main database in CI.
- `\chart help` prints its help when the query buffer is empty, as
  `\erd help` does. Before, it printed nothing. It runs no query and leaves
  the query buffer as it is.
- When a program gives usql its own files, as the demo of usql.app does
  (W84), a path that names no driver, such as `usql books.db`, opens the file
  of those files, from the working directory that they give. Before, dburl
  looked for the file in the files of the process, and usql said that it
  does not exist. The URL of the driver holds the absolute path of the file,
  as in `sqlite3wasm:/home/user/books.db`. dburl v0.61.0 gives the options
  for this (dburl's D81). With the files of the process, nothing changes.

### `\copy` and dbmeta's loader

`\copy` builds its INSERT with the loader of dbmeta's package `dump` (W29,
dbmeta's D310). The maintainer decided it on 2026-11-29.

- dbmeta finds the destination table as the database finds it: the search
  path on PostgreSQL and DuckDB, the schema of the session on MySQL, dbo on
  SQL Server, temp and then main on SQLite, and a synonym on Oracle. dbmeta's
  `Dialect.SplitIdentifier` splits the name of the table and of each column
  as the database reads it, so a name between brackets, such as `[dbo].[t]`,
  works on SQL Server and SQLite. A name that is not quoted is folded as the
  database folds it. A name with more than a schema and a table, or with an
  empty part, such as `db..t`, is refused.
- dbmeta reads the columns of the table from the catalog. A column that the
  database computes is left out. A copy that names one fails, and so does a
  copy that names a column twice.
- Each value is converted to the type of its column. A value is read by the
  rules of the driver of the source, so a MySQL `TIMESTAMP` keeps its instant
  when the client is not in UTC, and a SQL Server `UNIQUEIDENTIFIER` keeps the
  order of its bytes. Before, the TIMESTAMP moved by the offset of the client.
- The rows go in batches of one INSERT each, and each batch commits alone.
  Before, all the rows went in one transaction, one INSERT for each row. pgx
  and lib/pq keep the COPY of PostgreSQL, with the converted values.
- A destination that dbmeta cannot read and fill is refused with an error
  that names the driver.
- The `Copy` hook of `drivers.Driver` takes a `drivers.CopyTable` and a
  `*drivers.CopyRows`. `drivers.CopyWithInsert`,
  `drivers.FlexibleCopyWithInsert`, `drivers.CopyWithInsertNoTransaction` and
  `drivers.CopyTarget` are gone.

### Fixes found while writing usql.app

The guides of usql.app ran every command that they show, and these were
wrong. Each fix has a test.

- `\copy` finds a named connection of `\cset` or of `config.yaml`, for the
  source and the destination. Before, it reported `invalid database scheme`.
- `\c DRIVER PARAMS`, `\cset NAME DRIVER PARAMS` and the list form of a
  connection in `config.yaml` connect again. Before, they reported that the
  driver was not available.
- A path with no driver must exist, as the README says. usql reports a missing
  file and names the driver that creates it, as in `sq:books.db`. Before,
  `usql books.db` created an empty SQLite file, and an absolute path opened
  the directory above it as the socket of PostgreSQL.
- `-W` asks for the password of a named connection. Before, it reported that
  the named connection was not a URL.
- `\set` and `\unset` refuse the psql name of a setting, such as
  `ON_ERROR_STOP`, and point to `\uset`, as they do for `pager`. So
  `-v ON_ERROR_STOP=1` fails at startup.
- The error of `\pset format` names `vertical`.
- `\gset` fails when a column names a setting of usql, and a `-c` that ends
  with it exits with 1.
- The prompt escape `%x` shows the state of the transaction, as in psql. It
  reads the state from PostgreSQL and SQLite, and other drivers show `*` only
  inside `\begin`.
- On DuckDB, `\dnS` lists `main` once. dbmeta v0.50.1 shows the primary key
  in `\d`, the columns of `\d` of an index, and `main` in `\dn`.
- `\timing on` in `init.sql` or in a file of `\i` stays on after the file
  ends.
- A failed statement in `init.sql` no longer stops usql, unless
  `on_error_stop` is on. `\i` writes the error of a failed statement once and
  does not fail, as in psql, so the next `-c` runs.
- `\begin -read-only` on SQLite is an error, because neither SQLite driver
  makes the transaction read-only. Before, it began a transaction that could
  write.
- The time zone of `\pset timezone` moves only a timestamp with a time zone.
  A date and a timestamp with no time zone stay as stored. `\pset timezone`
  prints the zone that it set.
- A statement prints a count only when it changes rows. On SQLite,
  `CREATE INDEX`, `BEGIN` and `COMMIT` printed the count of the last
  `INSERT`. `CREATE TABLE ... AS SELECT` no longer prints a count.
- A DuckDB `DECIMAL` keeps every digit of its scale, so `4.50::decimal(8,2)`
  prints `4.50`. DuckDB has a package of its own under `drivers/` for it.
- `\chart bg=` sets the background of the chart. Before, it did nothing.
- A NULL in a column of numbers is a gap in its series. Before, the whole
  column was left out of the chart.
- `\chart file=NAME` writes the chart to a file as SVG without terminal
  graphics, so it works with `TERM_GRAPHICS=none` and in a pipe. Before, it
  reported that the terminal did not support graphics (W12). usql prints
  `Wrote chart to file "NAME".` only after it wrote the file. Before, it
  printed `writing to NAME` and then the error.
- An error of a meta command itself, such as `\chart` or `\gset`, has no
  driver name before it, as in psql: `error: \chart: graphics not supported
  in terminal`. An error of the database keeps the name of the driver.
- A statement or a meta command that fails does not change the exit status
  of a file of `-f`, of a file of `\i` or of input from a pipe, as in psql.
  usql exits with 0, unless `on_error_stop` stops the file. Then usql exits
  with 3, as psql does. Before, the last statement of a file set the exit
  status, and a meta command after a failed statement set it back to 0.
  Typed input that ends after a failed statement also exits with 0.
- Each `-c` sets the exit status, as in psql. A `-c` fails when any of its
  statements or meta commands fails. A `-c` or a `-f` that fails does not
  stop the ones after it, unless `on_error_stop` is on. Before, the first
  one that failed stopped usql.
- `on_error_stop` stops a file at a meta command that fails, as in psql.
  This includes a `\i` whose file it stopped. Before, it stopped a file only
  at a statement.
- `-1` with a file of `-f` that has a failed statement sends COMMIT when
  `on_error_stop` is off, as psql does. Before, it rolled back.
- usql loads the plain output of pg_dump (W79). After a
  `COPY ... FROM STDIN` statement, usql reads the lines that follow it in the
  script as the rows of the copy, up to a line that holds only `\.`, as psql
  does. Before, usql did not finish such a script, and had to be stopped. The
  pgx driver and the lib/pq driver both copy this way. When the copy fails,
  usql drops its rows and does not run them as statements. At a terminal,
  usql asks for the rows with the prompt of the setting prompt3, `>> ` by
  default. dbmeta v0.51.0 decides which
  statements are such a copy (its D307).
- A `COPY ... FROM STDIN` in the text of `-c` reads its rows from the
  standard input of usql, up to a line that holds only `\.` or the end of the
  input, as psql does. So `printf '1\tone\n' | usql -c 'copy t from stdin'`
  loads one row. The text of `-c` holds only statements and meta commands,
  and the lines after the COPY in it run after the copy. At a terminal, usql
  asks for the rows as it does for a COPY typed there. Before, usql read the
  rows from the text of `-c` (W79).
- A `\o` in a file of `\i` stays on after the file ends, as in psql. A file
  of `\i` writes to the output that `\o` set before it, and a `\q` in the
  file ends only the file. Before, the output went back to standard output.
- A `file:` URL of a missing file with a database extension, as in
  `file:/abs/dir/new.sqlite3`, opens the driver of the extension. Before, it
  opened the directory above the file as the socket of PostgreSQL. The fix is
  in dburl v0.59.0, its D75.
- `-1` without `on_error_stop` commits after the last `-c` or `-f`, as psql
  does, and usql exits with the status of the last one. Before, a last `-c`
  that failed rolled the transaction back, and the other cases committed.
- `-W` fails with `no password entered` when the input ends before a
  password. Before, usql printed nothing and exited with the status 0.
- A file of `-f` or `\i` that does not exist is named in the error, as in
  `error: missing.sql: no such file or directory`. Before, `-f` did not name
  it.
- `\conninfo` after `\c sqlite3 FILE`, or any other scheme of a file, shows
  the file as the database and in the URL. Before, the URL was `sqlite3:` and
  there was no database.
- On DuckDB, `\dt`, `\d` and the other describe commands show only the
  objects that the search path makes visible, as psql does. Before, they
  showed the objects of every schema. The fix is in dbmeta v0.51.1, its D308.

## What to check by hand

Use dbmeta's `dbrun` to start a database: `DBMETA_OWNER_NAME=usql go run
./cmd/dbrun start NAME`, in dbmeta's `test` directory. `dbrun dsn --json
NAME` gives the URL. Stop each database when its checks are done. Start no
more than a few at a time.

### macOS

CI does not test usql on macOS. Start the workflow `macos.yml` from the Actions
page on the commit of the release, and make sure that both jobs pass. They run on
an Intel image, so they do not run usql on Apple silicon. If you have a Mac with
Apple silicon, build that commit and run it before you push the tag. The tag
publishes the release (D7).

### Connecting and the banner

For every driver in the build, check that it connects, and that the banner
names the database and its release. On PostgreSQL, check that
`select application_name from pg_stat_activity where pid = pg_backend_pid()`
prints `usql`. Check that the prompt ends in `#` for a superuser and in `>`
for another user, on PostgreSQL, CockroachDB, CrateDB, MySQL, MariaDB, SQL
Server and Oracle, and that `\c` to the other user changes it. PostgreSQL 18
was checked on 2026-11-30. Check that `\echo :SERVER_VERSION_NUM` prints a
number on PostgreSQL, CockroachDB, CrateDB, Redshift, MySQL and MariaDB.
Check that `usql URL -c 'select 1' >
out.txt` and `usql URL -D > dump.sql`, run at a terminal, write no banner
into the file. For the new drivers, check one query and
one error, and a wrong password:

- CockroachDB, CrateDB, Neo4j, InfluxDB and InfluxQL
- SurrealDB and ArangoDB
- Pinot, rqlite and libSQL
- Druid, with `\dtS`, `\d` and a wrong password
- Drill, Solr, Elasticsearch, OpenSearch and DynamoDB, with a statement that
  ends in `;`, and `\dt` on Drill, Solr and Elasticsearch
- Redshift, as a user who is not a superuser: `\dt`, `\d` and `\dv` work, and
  `\dt+` shows no size and rows
- ClickHouse on its HTTP port, and Trino and Presto, with and without a user
- ODBC with a real driver, such as SQL Server's and PostgreSQL's, and
  SQLite's in a build with `-tags libsqlite3`
- Couchbase and Databend on dbimp
- Hive and Impala on dbimp's hive driver, over HTTP: `select version()`,
  `\conninfo`, and `\copy` into a table, which inserts each
  row with no transaction

### Databases in Kubernetes

Start a cluster with `DBMETA_OWNER_NAME=usql go run ./cmd/dbrun start
k8s-1.37`, and set `KUBECONFIG` to the path that `dbrun dsn --json k8s-1.37`
prints. Put a database and its Secret in a namespace of your own.

- Connect with `k://NAME.NAMESPACE/` and with a type, such as
  `k8s+postgres://`, and run a query.
- Check the banner and the prompt at a terminal, and `\conninfo`, which shows
  the forward, the URL, and the local URL with the password hidden.
- Check that a name that does not exist lists each step that was tried.
- Scale the database to zero for more than two minutes, run a statement, and
  check that it reports the lost forward. Scale it up, and check that `\c`
  connects again.
- Check that no `kubectl` process is left after `\q`.
- Run `\k`, `\k+`, `\k -A`, `\k -n NAMESPACE`, `\k pg://*` and
  `\k --context NAME`, and open a listed URL with `\c`.

### Changing passwords

Run `\password` as an ordinary user and as an administrator on each database
that dbmeta can change a password on: cassandra, clickhouse, cockroachdb, cratedb,
databend, exasol, memsql, mysql, oracle, postgres, redshift, snowflake,
sqlserver, tidb and vertica.

- Check that the old password stops working and the new one works.
- On SQL Server, check that usql asks for the old password.
- Use a password that holds a quote, a backslash and a space.

### Input, for each set of lexical forms

The dialects of dbmeta use six sets of lexical forms. Check each set with one
of its databases:

| Forms like | Databases |
| --- | --- |
| postgres | cockroachdb, cratedb, duckdb, postgres, questdb, redshift, snowflake, vertica |
| cassandra | cassandra |
| mysql | memsql, mysql, surrealdb, tidb, vitess |
| sqlite | arangodb, impala, libsql, neo4j, rqlite, sqlite3, ydb |
| standard | clickhouse, couchbase, exasol, firebirdsql, hdb, influxql, oracle, presto, sqlserver, trino |
| plain | databend, hive, influxdb |

For each, check:

- a `;` inside a string, a quoted name, a comment, and, where the dialect
  has them, a dollar quote and a backtick
- a statement over several rows, at a terminal and in a script
- with `\uset prompt2 '%l%R> '`, a statement over several rows at a
  terminal, with a row that starts inside a string, a quoted name, a block
  comment and parentheses, and, where the dialect has them, a dollar quote,
  a backtick and a `[`. `%R` shows the state of the text before each row
- `select 1 \g`, `\g` on an empty buffer, `\gx`, `\gset`, `\gexec`, and
  `\g (format=csv) FILE`
- variables: `:x`, `:'x'`, `:"x"`, `:{?x}`, a value that holds a `;` or a
  quote, and a `::` cast. On PostgreSQL, MySQL and SQL Server, run `\set v
  'a\\b'` and then `select :'v';`, which must print `a\b`. On MySQL, run it
  again on a URL that ends with `?sql_mode=%27NO_BACKSLASH_ESCAPES%27`.
- `\c` to a database with other forms, then a statement that the new forms
  read differently
- CQL: `BEGIN BATCH` … `APPLY BATCH`
- Oracle: a statement with a trailing `;`, and a PL/SQL block that ends with
  `END;`
- Trino and Presto: a statement with a trailing `;`

### Syntax highlighting

Check the color of keywords, strings, comments, variables and meta commands
for each set above, in two styles, at a light and a dark background. One of
them is the default, `onedark`. Check
that `\config editor.color off` removes every color, that `TERM=xterm` with
no `COLORTERM` draws 16 colors, and that `\config editor.style nope` is an
error. Check that `\config editor.styles.keyword 'bold #ff0000'` draws the
keywords in bold red at once, in the input and in `\p`.
Check a long statement of many rows, where each key parses the text again, for
a delay that you can feel. Check that `NO_COLOR=1` starts with highlighting off
(W58). Check that `\p`, `\sv` and `\sf` print in color, through the pager too,
and that they print plain with `\o FILE` and when the output is piped.
On PostgreSQL, type a function in PL/pgSQL, once in dollar quotes and once in
single quotes, and check that its keywords have the colors of keywords and
that its quotes have the color of a string. Run `\sf` on it. Check that a
function in `plpython3u` is one string. Check `EXECUTE IMMEDIATE` on Oracle
and `EXEC('select 1')` on SQL Server the same way.

### The describe commands

For each database that dbmeta has a model for, run `\d`, `\dt`, `\dv`,
`\di`, `\ds`, `\df`, `\dn`, `\l`, `\dp`, `\du`, `\d NAME` on a table with an
index, a check, a foreign key and a trigger, `\sv`, `\sf`, `\ev`, `\ef`,
and `\ss`. Check
upper case and quoted names on Oracle, and on a database that folds to
lower case. Check `\uset echo_hidden on` and `noexec`. On a database with no
model, check that each command says it is not supported.

### Dump

On PostgreSQL, MySQL, MariaDB, SQLite and DuckDB, with a database that holds
tables with keys, indexes, views and rows of several types:

- [ ] `usql URL --dump -o dump.sql`, then `usql NEWURL -f dump.sql` into an
      empty database, gives the same rows. A second dump of the copy is the
      same text, apart from the name of a MySQL database.
- [ ] `--schema-only`, then `--data-only`, into an empty database, gives the
      same as the whole dump. On 2026-11-30, on PostgreSQL 18 with dbmeta's fixture
      `dump`, the schema loaded and the rows did not. The tables
      `parent_a` and `parent_b` have foreign keys to each other, and a dump
      of the rows alone runs with those keys in place. pg_dump has the same
      limit, and warns that such a restore needs `--disable-triggers`.
- [ ] `--target duckdb` from PostgreSQL and `--target sqlite` from MySQL
      warn for each column that is not exact and each view that is not
      translated, and the script loads.
- [ ] A dump that fails, such as `--target nosuchdb -o dump.sql`, leaves
      `dump.sql` as it was.
- [ ] `-D` at a terminal prints the script and asks for nothing.
- [ ] `\dump` at a terminal shows the script in the pager. `\dump FILE` and
      `\dump |gzip > FILE.gz` write the same script as `--dump`. Tab after
      `\dump -` offers the options.
- [ ] `\begin`, an INSERT, then `\dump`, includes the new row, and
      `\rollback` leaves the database as it was.
- [ ] Two dumps with `--format json` of the same database are the same file.
      After `ALTER TABLE ... ADD COLUMN`, a `diff` of a third json file
      against the first shows only the new column. `--format yaml` gives the
      same keys in the same order.

On Trino, and on InfluxDB through an `influxql://` URL, which dbmeta reads for
a dump but does not write:

- [ ] `usql URL --dump` is refused, and the refusal names the databases that
      a dump can be written for.
- [ ] `usql URL --dump --target postgres -o dump.sql`, then
      `usql NEWURL -f dump.sql` into an empty PostgreSQL database, gives the
      same rows. On InfluxDB, no row holds the name of the series as an extra
      value.
- [ ] On Trino, `usql URL --dump --format json` writes the snapshot and needs
      no `--target`.

### The line editor

At a terminal:

- an entry over several rows, and moving between its rows with the keys of
  readline
- Ctrl-C on an open entry of one row and of several rows, which stays on the
  screen with `^C` after it, Ctrl-D, and Ctrl-D on an empty entry, which
  writes `\q`, or only the line end with `-q`, and leaves the shell prompt
  on a row of its own, with `set enable-bracketed-paste` on and off
- the history across a restart, in `$XDG_STATE_HOME/usql/history` and in
  `~/.local/state/usql/history`, and the warning at start when the file is a
  directory
- tab completion of a meta command, a table, a column, a file, and a
  variable, and the numbered menu of completions
- a `~/.inputrc` with a binding under `$if usql`, and one with `set
  editing-mode vi`
- `editor.vi: true` in `config.yaml` with an inputrc that sets emacs mode,
  which starts in vi mode, and `\config editor.vi off`, which goes back to
  emacs mode at the next prompt
- `editor.bindings` with the line `'"\C-o": "\\x on\n"'`, where Ctrl-O runs
  `\x on`
- `history.control: [ignoreboth]`, where a line that starts with a space and
  a line that repeats the one before stay out of the history, and
  `history.ignore: ['\\q']`, where `\q` stays out, across a restart
- `history.size: 3`, where Up reaches only the last three lines
- `\config history.file /tmp/h2` in a session, where Up shows the lines of
  `/tmp/h2`, and the lines after it go to that file, and `\config
  history.control ignorespace`, where the next line that starts with a space
  stays out of the history
- `\prompt`, `\prompt -password`, `\password` and a password prompt at
  connect
- `\echo -n foo` and `\warn -n foo`, which each show `foo(not connected)=> `,
  and keep `foo` while you type at the prompt
- `\e` and `\e FILE`, with editor set, and Ctrl-C in `\! sleep 10`
- help, quit and exit as the first word of an entry
- a terminal that is resized while an entry is open
- an alt-tab away from the terminal and back, while an entry is open, on
  Windows Terminal and on one terminal of Linux or macOS. Typing after it
  inserts the keys, no completion menu opens, and the bell rings at most once
  for each change of focus.
- [ ] With `\uset prompt1 '%l=> '` and `\uset prompt2 '%l-> '`, type
      `select` and Enter. The first row shows `1=> ` and the second row
      shows `2-> `. Type `\e`, write a statement of two rows with no `;`
      in the editor, and save it. The prompt of the next entry shows `3=> `.
- [ ] With `\uset prompt2 '%l%R> '`, type `select 'a`, Enter, `b'`, Enter,
      `|| (1`, Enter, `+ 2) /* x`, Enter, `*/;` and Enter. The rows after
      the first show `2'> `, `3-> `, `4(> ` and `5*> `. Paste the five rows
      at once, and check the same prompts. Recall the entry with Up, close
      the string on the first row, and check that the prompts of the rows
      below it change.
- [ ] Enter a statement over two rows, then another statement. Ctrl-R, a few
      letters, and Ctrl-R again find the newer statement, then the one over
      two rows, whose second row lines up under the prompt, as with Up.
      rline v0.8.1 fixed the second row, which was drawn 15 columns too far
      to the right.
- [ ] Type `select 1 \` and Enter. usql prints `Invalid command \.` and
      shows prompt2. Type `;` and Enter, and usql runs `select 1`.

### The pager

At a terminal, with PAGER unset, with `PAGER=less`, and with
`PAGER="less -S"`:

- a query that fits, one that is taller than the terminal, and one with a row
  that is wider than it
- `\?`, `\drivers`, `\d` on a large schema, and `\pset` with no arguments
- `\pset pager off`, `\pset pager always`, and `\pset pager_min_lines 100`
- q in the pager before the output ends, on a query of a million rows
- Ctrl-C in the pager, and Ctrl-C during a long query, which cancels it
- `\uset pager nosuchpager`, which prints the error of the shell
- CSV and JSON output that is taller than the terminal
- `\timing on` with a query that pages
- on Windows, with PAGER unset, which uses more

### Restricted mode

- Make a plain dump with pg_dump 18, add a line such as `\! echo ran` after
  its `\restrict` line, and run the dump with `usql -f`. Check that usql
  refuses the line, and that `\unrestrict` at the end of the dump passes.

### Scripts, pipes and the command line

- `-c` with a statement, with a meta command, and with several of each
- `-c 'copy t from stdin'` on PostgreSQL, with the rows from a pipe and typed
  at a terminal, against psql
- `-f FILE`, `\i`, `\ir`, a file that ends without a `;`, and Windows line
  endings
- `\if`, `\elif`, `\else` and `\endif` in a file of `-f`, in a file of `\i`
  inside a block, and at the terminal, where the prompt shows `@` in a branch
  that does not run and Ctrl-C leaves the block. Compare the output with
  psql's.
- input from a pipe, output to a pipe, and `-o FILE`
- a script in Windows-1252 and one in Shift JIS with `\uset encoding`, a
  script in UTF-16 that Notepad or PowerShell saved, and the error for a
  script that is not valid UTF-8, with `-f`, `\i` and a pipe
- `-1` with a file, and on_error_stop on and off
- `--set`, `--variable`, `init.sql`, `USQLRC`, and `config.yaml` with named
  connections, and the error for a `config.yaml` that holds `init:`
- `-d DSN`, `-l`, `-E` and `--output FILE`, as psql takes them
- `usql --help` and `usql -?` against `psql --help`, `usql -V`, and the
  completion scripts of `--completion-script-bash`, `-zsh`, `-fish` and
  `-powershell` in each shell
- `\copy` between two databases, and into a database with no transactions,
  such as rqlite. A copy into a name that is not quoted, into a schema that
  the copy does not name, and into a list of columns. A copy into csvq is
  refused with an error that names csvq.

### The configuration

Move the configuration directory away, and run `usql -c 'select 1'
sq::memory:`. Make sure that the directory is still missing. Start usql at a
terminal, and make sure that it makes the directory with `config.yaml` and
`init.sql`, prints nothing, and that `\config` shows the defaults. Remove the
`#` in front of `print:` and `border: 1`, change the value to 2, and start
usql again. The border is 2, and usql does not write the files again. Remove
`init.sql`, start usql, and make sure that usql does not write it again. On
macOS and Windows, make sure that the files are in the directory that the
README names. Put the directory back.

Copy `_samples/config.yaml` to the configuration directory, and start usql
at a terminal. It prints nothing. Run `\config`, `\config -all`,
`\config -all -password`, `\tables` and `\hello`. Set `env.FOO` with
`\setenv FOO bar`, and run `\! echo $FOO` and ``\echo `echo $FOO` ``. Start
usql with a key of the file misspelled, and read the error. Run
`usql -O print.border=2 -c 'select 1'` on SQLite. On Windows, check that
`\!` and the pager get the settings of `env`.

Add the alias `rows: 'select count(*) from :"arg1";'` to `config.yaml`.
`\rows TABLE` prints the count of the rows of TABLE. `\echo :arg1` after it
prints `:arg1`.

Give a named connection a `password_command`, and connect with no password
in its URL:

- `op read ...`, or the command of another password manager, gives the
  password, and usql connects.
- A command that fails, such as `false`, gives no password, and `-W` then
  asks for one.
- `sleep 20` stops at the limit that the README states, with an error that
  names the command.
- On Windows, a command runs under `cmd.exe`.

### The meta commands

Run each meta command in `\?` once, with its options. Check the commands
that read their arguments in a new way most: `\set`, `\echo`, `\o`, `\g`,
`\copy`, `\c`, `\cset`, `\prompt`, `\!` and `\setenv`. Run `\conninfo` and
`\conninfo -password` on pgx, on libpq and on SQLite, and inside a transaction.
Run `\chart` with each type of `\chart help`, in a terminal with graphics and
with `file=`. Run `\chart spec=NAME` with a spec that `\chart source` wrote to
the directory of `charts.path`. Run `\erd` with each syntax, in a
terminal with graphics and with `file=NAME.png`, on PostgreSQL, MySQL and
SQLite, and `\erd source` in a build with `-tags no_charts`.

### Dates and times

On each base database, select a date, a time, a timestamp and a timestamp
with a time zone, with `\pset time` unset. Make sure that each prints as
psql prints its type, and that `\pset timezone America/New_York` moves only
the timestamp with a time zone. This was checked on PostgreSQL 18 with pgx
and libpq, MySQL 26.7, SQL Server 2025, SQLite and DuckDB on 2026-11-30. It
was not checked on Oracle.

### Column alignment

On each base database, select a column of each numeric type and a column of
text, and make sure that the numbers go to the right and the text to the left.
Use a column whose values are all null too. On PostgreSQL, with pgx and with
libpq, a money column goes to the right, and boolean and interval go to the
left, as in psql. This was checked on PostgreSQL 18, Oracle and SQLite on
2026-10-31.

### Builds and packages

- `go build` with no tags, `-tags no_drivers`, `-tags 'no_drivers sqlite3'`
  and `-tags no_sqlite3`, and `\drivers` of each: every driver of the README
  table that has no ‡, none, only sqlite3, and moderncsqlite in place of
  sqlite3
- `go build -tags 'no_drivers chai'`, where `\drivers` lists only chai.
  A build with no tags lists none of chai, flightsql, saphana and ydb, and
  `usql chai://localhost` prints the hint to build with `-tags chai` (W89).
  It lists voltdb
- `man ./usql.1`, `man ./usql-commands.1` and `man ./usqlrc.5` from a
  release archive show the pages, the darwin universal archive too, and
  `usql pg` still reads `pg` as its DSN and connects (W34)
- `\chart` in a build with no tags, and the error of `\chart` in a build with
  `-tags no_charts`
- `\chart` in a build with `CGO_ENABLED=0`, on macOS, Windows and Linux, with
  `type=bar`, `type=line`, `file`, `bg` and `size`
- `./size.sh`, compared with W32 and W93. The chart renderer is now in the
  build.
- `go build -tags 'no_drivers sqlite3'`: the SQL of SQLite in color after
  `\c sq:test.db`, no SQL in color before it, and `--dump --target duckdb`
  fails with the error that names the missing model of duckdb (W93)
- on Linux, an ODBC query through the SQLite ODBC driver in a build with
  `-tags libsqlite3`, and through the PostgreSQL Unicode driver in a build with
  no tags
- the 32 bit arm build of `build.sh`, which leaves out DuckDB, and ChaiSQL
  even when the build names its tag
- the static builds of `build.sh`, for amd64 and arm64
- macOS, Windows and Linux
- the release archives, the Homebrew formula, the AUR packages, the apt
  and RPM repositories and the Docker image
- `otool -L usql` of each macOS archive lists only libraries of the system,
  and no `icu4c`. The README no longer has the macOS FAQ about a missing
  `libicuuc`, because no build tag of a release links ICU
- `brew install xo/xo/usql` with the new formula of `xo/homebrew-xo`
  (W40): `man usql`, `man usql-commands` and `man usqlrc`, `brew test usql`,
  and the caveat about ODBC. Push the formula only after v0.22.1 is
  published, because it cannot build v0.21.6
