<div align="center">
  <img src="https://raw.githubusercontent.com/xo/usql-logo/main/usql.png" height="120">
</div>

<div align="center">
  <a href="https://usql.app" title="Documentation">Documentation</a> |
  <a href="#installing" title="Installing">Installing</a> |
  <a href="#building" title="Building">Building</a> |
  <a href="#database-support" title="Database Support">Database Support</a> |
  <a href="#using" title="Using">Using</a> |
  <a href="#features-and-compatibility" title="Features and Compatibility">Features and Compatibility</a> |
  <a href="https://github.com/xo/usql/releases" title="Releases">Releases</a> |
  <a href="#contributing" title="Contributing">Contributing</a>
</div>

<br/>

`usql` is a universal command-line interface for PostgreSQL, MySQL, Oracle
Database, SQLite3, Microsoft SQL Server, [and many other databases][databases]
including NoSQL and non-relational databases!

`usql` works with [SQL and NoSQL databases][databases] from a command line
modelled on PostgreSQL's `psql`. `usql` supports most of the
core `psql` features, such as [variables][variables], [backticks][backticks],
[backslash commands][commands] and has additional features that `psql` does
not, such as [multiple database support][databases], [copying between databases][copying],
[context-based completion][completion],
and [terminal graphics][termgraphics].

Database administrators and developers that would prefer to work with a tool
like `psql` with non-PostgreSQL databases, will find `usql` intuitive,
easy-to-use, and a great replacement for the command-line clients/tools
for other databases.

The documentation of `usql`, with guides and a reference, is at
[usql.app][usql-app].

[![Unit Tests][usql-ci-status]][usql-ci]
[![Go Reference][goref-usql-status]][goref-usql]
[![Releases][release-status]][Releases]
[![Discord Discussion][discord-status]][discord]

[usql-ci]: https://github.com/xo/usql/actions/workflows/test.yml "Test CI"
[usql-ci-status]: https://github.com/xo/usql/actions/workflows/test.yml/badge.svg "Test CI"
[goref-usql]: https://pkg.go.dev/github.com/xo/usql "Go Reference"
[goref-usql-status]: https://pkg.go.dev/badge/github.com/xo/usql.svg "Go Reference"
[release-status]: https://img.shields.io/github/v/release/xo/usql?display_name=tag "Latest Release"
[discord]: https://discord.gg/WDWAgXwJqN "Discord Discussion"
[discord-status]: https://img.shields.io/discord/829150509658013727.svg?label=Discord&logo=Discord&colorB=7289da&style=flat-square "Discord Discussion"
[installing]: #installing "Installing"
[databases]: #database-support "Database Support"
[releases]: https://github.com/xo/usql/releases "Releases"
[usql-app]: https://usql.app "usql.app"

## Installing

`usql` can be installed [via Release][], [via apt][], [via dnf][], [via
Homebrew][], [via AUR][], [via Go][] or [via Docker][]:

[via Release]: #installing-via-release
[via apt]: #installing-via-apt-debian-and-ubuntu
[via dnf]: #installing-via-dnf-rhel-fedora-and-others
[via Homebrew]: #installing-via-homebrew-macos-and-linux
[via AUR]: #installing-via-aur-arch-linux
[via Go]: #installing-via-go
[via Docker]: #installing-via-docker

### Installing via Release

1. [Download a release for your platform][releases]
2. Extract the `usql` or `usql.exe` file from the `.tar.bz2` or `.zip` file
3. Move the extracted executable to somewhere on your `$PATH` (Linux/macOS) or
   `%PATH%` (Windows)

Each archive also holds three man pages. `usql.1` is the command line,
`usql-commands.1` is the meta commands and the variables, and `usqlrc.5` is
the configuration files. On Linux and macOS, copy `usql.1` and
`usql-commands.1` to `/usr/local/share/man/man1`, and `usqlrc.5` to
`/usr/local/share/man/man5`. Then `man usql`, `man usql-commands` and
`man usqlrc` show them.

The executables of v0.22.1 are not signed. From v0.23.0, the Windows
executable is to be signed by SignPath Foundation, and the macOS executables
are to be signed with a Developer ID and notarized by Apple. Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by
[SignPath Foundation](https://signpath.org). See the
[Code signing policy](https://usql.app/project/code-signing-policy/).

The Windows Package Manager (`winget`) does not have `usql` yet. When the
package `usql.usql` is published there, this command installs `usql`:

```powershell
# install usql, once the package is published
winget install usql.usql
```

### Installing via apt (Debian and Ubuntu)

Install `usql` from the apt repository at `apt.usql.app`, for amd64 and arm64.
The package holds the static binary of a release, so it depends on nothing,
and one package installs on every release of Debian and Ubuntu:

```sh
# add the signing key and the repository
$ sudo install -d -m 0755 /etc/apt/keyrings
$ sudo curl -fsSLo /etc/apt/keyrings/usql.gpg https://apt.usql.app/usql.gpg
$ echo 'deb [signed-by=/etc/apt/keyrings/usql.gpg] https://apt.usql.app stable main' \
    | sudo tee /etc/apt/sources.list.d/usql.list

# install usql
$ sudo apt update
$ sudo apt install usql
```

The fingerprint of the signing key is
`4C6300F4960A98D408109437FB6FCA29DBB4FBA2`. `gpg --show-keys
/etc/apt/keyrings/usql.gpg` shows the fingerprint of the key that you
installed. `apt upgrade` installs each new release.

### Installing via dnf (RHEL, Fedora and others)

Install `usql` from the RPM repository at `rpm.usql.app`, for x86_64 and
aarch64. It works with dnf and yum on RHEL, CentOS Stream, Rocky Linux,
AlmaLinux, Oracle Linux, Fedora and Amazon Linux, and with zypper on
openSUSE. The package holds the static binary of a release, so it depends on
nothing:

```sh
# add the repository
$ sudo curl -fsSLo /etc/yum.repos.d/usql.repo https://rpm.usql.app/usql.repo

# install usql
$ sudo dnf install usql
```

On openSUSE, add the repository with `sudo zypper addrepo
https://rpm.usql.app/usql.repo`, then run `sudo zypper install usql`.

dnf asks to import the signing key the first time. It is the key of the apt
repository, with the fingerprint `4C6300F4960A98D408109437FB6FCA29DBB4FBA2`.
`sudo dnf upgrade` installs each new release.

### Installing via Homebrew (macOS and Linux)

Install `usql` from the [`xo/xo` tap][xo-tap] in the usual way with the [`brew`
command][homebrew]:

```sh
# install usql
$ brew install xo/xo/usql
```

`usql` includes the driver for [ODBC databases][databases], and the formula
needs no option for it. To connect through ODBC, install an ODBC driver
manager, such as `unixodbc`, and the ODBC driver of your database.

### Installing via AUR (Arch Linux)

Install `usql` from the [Arch Linux AUR][aur-bin] in the usual way with the
[`yay` command][yay]:

```sh
# install usql
$ yay -S usql-bin
```

`usql-bin` installs the released binary. To build from source instead, use the
[`usql`][aur] package, which takes considerably longer because it compiles
every driver:

```sh
# build usql from source
$ yay -S usql
```

Alternately, build and [install using `makepkg`][arch-makepkg]:

```sh
$ git clone https://aur.archlinux.org/usql.git && cd usql
$ makepkg -si
```

### Installing via Go

Install `usql` in the usual Go fashion:

```sh
# install the latest usql version, with every driver except the opt-in drivers
$ go install github.com/xo/usql@latest
```

See [below for information](#building) on the build tags that leave drivers
out.

### Installing via Docker

An [official container image (`docker.io/usql/usql`)][docker-hub] is maintained
by the `usql` team, and can be used with Docker, Podman, or other container
runtime.

[docker-hub]: https://hub.docker.com/r/usql/usql

Install `usql` with Docker, Podman, or other container runtime:

```sh
# run interactive shell and mount the $PWD/data directory as a volume for use
# within the container
$ docker run --rm -it --volume $(pwd)/data:/data docker.io/usql/usql:latest sqlite3://data/test.db
Trying to pull docker.io/usql/usql:latest...
Getting image source signatures
Copying blob af48168d69d8 done   |
Copying blob efc2b5ad9eec skipped: already exists
Copying config 917ceb411d done   |
Writing manifest to image destination
Connected with driver sqlite3 (SQLite3 3.45.1)
Type "help" for help.

sq:data/test.db=> \q

# run postgres locally
$ docker run --detach --rm --name=postgres --publish=5432:5432 --env=POSTGRES_PASSWORD=P4ssw0rd docker.io/usql/postgres

# connect to local postgres instance
$ docker run --rm --network host -it docker.io/usql/usql:latest postgres://postgres:P4ssw0rd@localhost
Connected with driver postgres (PostgreSQL 16.3 (Debian 16.3-1.pgdg120+1))
Type "help" for help.

pg:postgres@localhost=> \q

# run specific usql version
$ docker run --rm -it docker.io/usql/usql:0.21.5
```

## Building

usql has one build. A `go build` or `go install` with no build tags includes
[every driver][databases], except the opt-in drivers, and the [chart
renderer][chart-command]:

```sh
# build/install with every driver except the opt-in drivers
$ go install github.com/xo/usql@main
```

Each driver has a build tag, which the [table of drivers][databases] lists in
its `Scheme / Tag` column. The build tag `no_<tag>` leaves that driver out:

```sh
# build/install every driver except Avatica, Couchbase and PostgreSQL
$ go install -tags 'no_avatica no_couchbase no_postgres' github.com/xo/usql@main
```

The build tag `no_drivers` leaves out every driver. Name a driver by its tag
to put it back:

```sh
# build/install with only the SQLite3 driver
$ go install -tags 'no_drivers sqlite3' github.com/xo/usql@main

# build/install with only the PostgreSQL and MySQL drivers
$ go install -tags 'no_drivers pgx mysql' github.com/xo/usql@main
```

`no_drivers` also leaves out the chart renderer. Add the tag `charts` to keep
it. The tag `no_charts` leaves it out of any build.

A build has the metadata of a database, which the describe commands read, and
the grammar that colors its SQL, only when it has a driver for that database.
So a build with only the SQLite3 driver colors only the SQL of SQLite, and
`\dump` writes a script only for SQLite.

The [table of drivers][databases] marks the opt-in drivers with ‡. A build
includes an opt-in driver only when it names the tag of that driver, with or
without `no_drivers`. The release builds of usql do not include them. Each
opt-in driver changes the global state of the process when it loads, and usql
does not permit that. Each one leaves usql if its upstream project does not
fix this.

```sh
# build/install with every driver and the opt-in chai driver
$ go install -tags chai github.com/xo/usql@main

# build/install with only the opt-in SAP HANA driver
$ go install -tags 'no_drivers saphana' github.com/xo/usql@main
```

## Database Support

`usql` works with all Go standard library compatible SQL drivers supported by
[`github.com/xo/dburl`][dburl].

The list of drivers that `usql` was built with can be displayed with the
[`\drivers` command][commands]:

<!-- EXAMPLE drivers -->
```sh
$ cd $GOPATH/src/github.com/xo/usql

# build with only the cassandra, moderncsqlite and mysql drivers
$ go build -tags 'no_drivers cassandra moderncsqlite mysql'

# show built driver support
$ ./usql -c '\drivers'
Available Drivers:
  cassandra [ca, cql, scy, cass, scylla, datastax]
  moderncsqlite [mq, sq, sqlite, sqlite3, modernsqlite]
  mysql [my, maria, aurora, mariadb, percona]
```

The above shows that `usql` was built with only the `cassandra`,
`moderncsqlite` and `mysql` drivers. Each line names the scheme of a driver,
and its aliases in `[...]`. Without `sqlite3`, `moderncsqlite` also answers to
the `sqlite3` scheme and its aliases.

### Supported Database Schemes and Aliases

The following are the [Go SQL drivers][go-sql] that `usql` supports, the
associated database, scheme / build tag, and scheme aliases:

<!-- DRIVER DETAILS START -->

| Database             | Scheme / Tag    | Scheme Aliases                                   | Driver Package / Notes                                                                               |
| -------------------- | --------------- | ------------------------------------------------ | ---------------------------------------------------------------------------------------------------- |
| PostgreSQL           | `pgx`           | `postgres`, `pg`, `pgsql`, `postgresql`, `px`    | [github.com/jackc/pgx/v5/stdlib][d-pgx]                                                              |
| MySQL                | `mysql`         | `my`, `maria`, `aurora`, `mariadb`, `percona`    | [github.com/go-sql-driver/mysql][d-mysql]                                                            |
| Microsoft SQL Server | `sqlserver`     | `ms`, `mssql`, `azuresql`                        | [github.com/microsoft/go-mssqldb][d-sqlserver]                                                       |
| Oracle Database      | `oracle`        | `or`, `ora`, `oci`, `oci8`, `odpi`, `odpi-c`     | [github.com/xo/oracle][d-oracle]                                                                     |
| SQLite3              | `sqlite3`       | `sq`, `sqlite`, `file`                           | [github.com/mattn/go-sqlite3][d-sqlite3] <sup>[†][f-cgo]</sup> <sup>[§][f-embedded]</sup>            |
| DuckDB               | `duckdb`        | `dk`, `ddb`, `duck`, `file`                      | [github.com/duckdb/duckdb-go/v2][d-duckdb] <sup>[†][f-cgo]</sup> <sup>[§][f-embedded]</sup>          |
|                      |                 |                                                  |                                                                                                      |
| Alibaba MaxCompute   | `maxcompute`    | `mc`                                             | [github.com/xo/dbimp/maxcompute][d-maxcompute] <sup>[¶][f-hosted]</sup>                              |
| Alibaba Tablestore   | `tablestore`    | `ot`, `ots`                                      | [github.com/xo/dbimp/tablestore][d-tablestore] <sup>[¶][f-hosted]</sup>                              |
| Amazon Athena        | `athena`        | `s3`, `aws`, `awsathena`                         | [github.com/xo/dbimp/athena][d-athena] <sup>[¶][f-hosted]</sup>                                      |
| Amazon Redshift      | `redshift`      | `rs`                                             | [github.com/jackc/pgx/v5/stdlib][d-redshift] <sup>[¶][f-hosted]</sup>                                |
| Apache Avatica       | `avatica`       | `av`, `phoenix`                                  | [github.com/xo/dbimp/avatica][d-avatica]                                                             |
| Apache Drill         | `drill`         | `dl`                                             | [github.com/xo/dbimp/drill][d-drill]                                                                 |
| Apache Druid         | `druid`         | `dr`                                             | [github.com/xo/dbimp/druid][d-druid]                                                                 |
| Apache Hive          | `hive`          | `hi`, `hive2`                                    | [github.com/xo/dbimp/hive][d-hive]                                                                   |
| Apache Impala        | `impala`        | `im`                                             | [github.com/xo/dbimp/hive][d-impala]                                                                 |
| Apache Pinot         | `pinot`         | `pi`                                             | [github.com/xo/dbimp/pinot][d-pinot]                                                                 |
| Apache Solr          | `solr`          | `so`                                             | [github.com/xo/dbimp/solr][d-solr]                                                                   |
| ArangoDB             | `arangodb`      | `ar`, `arango`                                   | [github.com/xo/dbimp/arangodb][d-arangodb]                                                           |
| Azure Cosmos DB      | `cosmos`        | `cm`                                             | [github.com/xo/dbimp/cosmos][d-cosmos] <sup>[¶][f-hosted]</sup>                                      |
| Cassandra            | `cassandra`     | `ca`, `cql`, `scy`, `cass`, `scylla`, `datastax` | [github.com/xo/cassandra][d-cassandra]                                                               |
| ChaiSQL              | `chai`          | `ci`, `genji`, `chaisql`                         | [github.com/chaisql/chai][d-chai] <sup>[§][f-embedded]</sup> <sup>[‡][f-opt-in]</sup>                |
| ClickHouse           | `clickhouse`    | `ch`                                             | [github.com/xo/dbimp/clickhouse][d-clickhouse]                                                       |
| CockroachDB          | `cockroachdb`   | `cr`, `cdb`, `crdb`, `cockroach`                 | [github.com/jackc/pgx/v5/stdlib][d-cockroachdb]                                                      |
| Couchbase            | `couchbase`     | `n1`, `n1ql`                                     | [github.com/xo/dbimp/couchbase][d-couchbase]                                                         |
| CrateDB              | `cratedb`       | `ct`, `crate`                                    | [github.com/jackc/pgx/v5/stdlib][d-cratedb]                                                          |
| CSVQ                 | `csvq`          | `cs`, `csv`, `tsv`, `json`                       | [github.com/mithrandie/csvq-driver][d-csvq] <sup>[§][f-embedded]</sup>                               |
| Databend             | `databend`      | `dd`, `bend`                                     | [github.com/xo/dbimp/databend][d-databend]                                                           |
| Databricks           | `databricks`    | `br`, `brick`, `bricks`, `databrick`             | [github.com/xo/dbimp/databricks][d-databricks] <sup>[¶][f-hosted]</sup>                              |
| DynamoDB             | `dynamodb`      | `dy`, `dyn`, `dynamo`                            | [github.com/xo/dbimp/dynamodb][d-dynamodb]                                                           |
| Elasticsearch        | `elasticsearch` | `es`, `elastic`                                  | [github.com/xo/dbimp/elasticsearch][d-elasticsearch]                                                 |
| Exasol               | `exasol`        | `ex`, `exa`                                      | [github.com/xo/dbimp/exasol][d-exasol]                                                               |
| Firebird             | `firebird`      | `fb`, `firebirdsql`                              | [github.com/nakagami/firebirdsql][d-firebird]                                                        |
| FlightSQL            | `flightsql`     | `fl`, `flight`                                   | [github.com/apache/arrow-go/v18/arrow/flight/flightsql/driver][d-flightsql] <sup>[‡][f-opt-in]</sup> |
| Google BigQuery      | `bigquery`      | `bq`                                             | [github.com/xo/dbimp/bigquery][d-bigquery] <sup>[¶][f-hosted]</sup>                                  |
| Google Spanner       | `spanner`       | `sp`                                             | [github.com/xo/dbimp/spanner][d-spanner] <sup>[¶][f-hosted]</sup>                                    |
| InfluxDB             | `influxdb`      | `in`, `influx`                                   | [github.com/xo/dbimp/influxdb][d-influxdb]                                                           |
| InfluxDB InfluxQL    | `influxql`      | `iq`                                             | [github.com/xo/dbimp/influxdb][d-influxql]                                                           |
| libSQL               | `libsql`        | `ls`, `turso`                                    | [github.com/xo/dbimp/libsql][d-libsql]                                                               |
| ModernC SQLite3      | `moderncsqlite` | `mq`, `modernsqlite`                             | [modernc.org/sqlite][d-moderncsqlite] <sup>[§][f-embedded]</sup>                                     |
| Neo4j                | `neo4j`         | `nj`, `neo`, `n4j`                               | [github.com/xo/dbimp/neo4j][d-neo4j]                                                                 |
| ODBC                 | `odbc`          | `od`                                             | [github.com/xo/odbc][d-odbc]                                                                         |
| OpenSearch           | `opensearch`    | `os`, `open`                                     | [github.com/xo/dbimp/opensearch][d-opensearch]                                                       |
| PostgreSQL lib/pq    | `libpq`         | `pq`                                             | [github.com/lib/pq][d-libpq]                                                                         |
| Presto               | `presto`        | `pr`, `prestodb`                                 | [github.com/xo/dbimp/trino][d-presto]                                                                |
| QuestDB              | `questdb`       | `qs`                                             | [github.com/jackc/pgx/v5/stdlib][d-questdb]                                                          |
| rqlite               | `rqlite`        | `rq`                                             | [github.com/xo/dbimp/rqlite][d-rqlite]                                                               |
| SAP HANA             | `saphana`       | `sa`, `sap`, `hana`, `hdb`                       | [github.com/SAP/go-hdb/driver][d-saphana] <sup>[‡][f-opt-in]</sup>                                   |
| SingleStore MemSQL   | `memsql`        | `me`                                             | [github.com/go-sql-driver/mysql][d-memsql]                                                           |
| Snowflake            | `snowflake`     | `sf`                                             | [github.com/xo/dbimp/snowflake][d-snowflake] <sup>[¶][f-hosted]</sup>                                |
| SurrealDB            | `surrealdb`     | `sr`, `sur`, `surreal`                           | [github.com/xo/dbimp/surrealdb][d-surrealdb]                                                         |
| TiDB                 | `tidb`          | `ti`                                             | [github.com/go-sql-driver/mysql][d-tidb]                                                             |
| Trino                | `trino`         | `tr`                                             | [github.com/xo/dbimp/trino][d-trino]                                                                 |
| Vertica              | `vertica`       | `ve`                                             | [github.com/vertica/vertica-sql-go][d-vertica]                                                       |
| Vitess Database      | `vitess`        | `vt`                                             | [github.com/go-sql-driver/mysql][d-vitess]                                                           |
| VoltDB               | `voltdb`        | `vo`, `vdb`, `volt`                              | [github.com/VoltDB/voltdb-client-go/voltdbclient][d-voltdb]                                          |
| YDB                  | `ydb`           | `yd`                                             | [github.com/ydb-platform/ydb-go-sdk/v3][d-ydb] <sup>[‡][f-opt-in]</sup>                              |
|                      |                 |                                                  |                                                                                                      |
| **NO DRIVERS**       | `no_drivers`    |                                                  | _leave out every driver that is not named by its tag_                                                |
| **NO &lt;TAG&gt;**   | `no_<tag>`      |                                                  | _leave out the driver with `<tag>`_                                                                  |

[d-arangodb]: https://github.com/xo/dbimp
[d-athena]: https://github.com/xo/dbimp
[d-avatica]: https://github.com/xo/dbimp
[d-bigquery]: https://github.com/xo/dbimp
[d-cassandra]: https://github.com/xo/cassandra
[d-chai]: https://github.com/chaisql/chai
[d-clickhouse]: https://github.com/xo/dbimp
[d-cockroachdb]: https://github.com/jackc/pgx
[d-cosmos]: https://github.com/xo/dbimp
[d-couchbase]: https://github.com/xo/dbimp
[d-cratedb]: https://github.com/jackc/pgx
[d-csvq]: https://github.com/mithrandie/csvq-driver
[d-databend]: https://github.com/xo/dbimp
[d-databricks]: https://github.com/xo/dbimp
[d-drill]: https://github.com/xo/dbimp
[d-druid]: https://github.com/xo/dbimp
[d-duckdb]: https://github.com/duckdb/duckdb-go
[d-dynamodb]: https://github.com/xo/dbimp
[d-elasticsearch]: https://github.com/xo/dbimp
[d-exasol]: https://github.com/xo/dbimp
[d-firebird]: https://github.com/nakagami/firebirdsql
[d-flightsql]: https://github.com/apache/arrow-go/tree/main/arrow/flight/flightsql/driver
[d-hive]: https://github.com/xo/dbimp
[d-impala]: https://github.com/xo/dbimp
[d-influxdb]: https://github.com/xo/dbimp
[d-influxql]: https://github.com/xo/dbimp
[d-libpq]: https://github.com/lib/pq
[d-libsql]: https://github.com/xo/dbimp
[d-maxcompute]: https://github.com/xo/dbimp
[d-memsql]: https://github.com/go-sql-driver/mysql
[d-moderncsqlite]: https://gitlab.com/cznic/sqlite
[d-mysql]: https://github.com/go-sql-driver/mysql
[d-neo4j]: https://github.com/xo/dbimp
[d-odbc]: https://github.com/xo/odbc
[d-opensearch]: https://github.com/xo/dbimp
[d-oracle]: https://github.com/xo/oracle
[d-pgx]: https://github.com/jackc/pgx
[d-pinot]: https://github.com/xo/dbimp
[d-presto]: https://github.com/xo/dbimp
[d-questdb]: https://github.com/jackc/pgx
[d-redshift]: https://github.com/jackc/pgx
[d-rqlite]: https://github.com/xo/dbimp
[d-saphana]: https://github.com/SAP/go-hdb
[d-snowflake]: https://github.com/xo/dbimp
[d-solr]: https://github.com/xo/dbimp
[d-spanner]: https://github.com/xo/dbimp
[d-sqlite3]: https://github.com/mattn/go-sqlite3
[d-sqlserver]: https://github.com/microsoft/go-mssqldb
[d-surrealdb]: https://github.com/xo/dbimp
[d-tablestore]: https://github.com/xo/dbimp
[d-tidb]: https://github.com/go-sql-driver/mysql
[d-trino]: https://github.com/xo/dbimp
[d-vertica]: https://github.com/vertica/vertica-sql-go
[d-vitess]: https://github.com/go-sql-driver/mysql
[d-voltdb]: https://github.com/VoltDB/voltdb-client-go
[d-ydb]: https://github.com/ydb-platform/ydb-go-sdk

<!-- DRIVER DETAILS END -->

[f-cgo]: #f-cgo "Requires CGO"
[f-embedded]: #f-embedded "Embedded"
[f-hosted]: #f-hosted "Hosted service"
[f-opt-in]: #f-opt-in "Opt-in"

<p>
  <i>
    <a id="f-cgo"><sup>†</sup> Requires CGO</a><br>
    <a id="f-embedded"><sup>§</sup> Embedded, with no server to run</a><br>
    <a id="f-hosted"><sup>¶</sup> Hosted service, with no server you can run</a><br>
    <a id="f-opt-in"><sup>‡</sup> Opt-in: only a build that names its tag includes it</a>
  </i>
</p>

Any of the protocol schemes/aliases above can be used in conjunction when
connecting to a database via the command-line or with the [`\connect` and
`\copy` commands][commands]:

```sh
# connect to a vitess database:
$ usql vt://user:pass@host:3306/mydatabase

$ usql
(not connected)=> \c vitess://user:pass@host:3306/mydatabase

$ usql
(not connected)=> \copy csvq://. pg://localhost/ 'select * ....' 'myTable'
```

See [the section below on connecting to databases][connecting] for further
details building DSNs/URLs for use with `usql`.

## Using

After [installing][], `usql` can be used similarly to the following:

```sh
# connect to a postgres database
$ usql postgres://booktest@localhost/booktest

# connect to an oracle database
$ usql oracle://user:pass@host/oracle.sid

# connect to a postgres database and run the commands contained in script.sql
$ usql pg://localhost/ -f script.sql
```

### Command-line Options

Supported command-line options:

<!-- EXAMPLE help -->
```sh
$ usql --help
usql, the universal command-line interface for SQL databases

Usage:
  usql [OPTION]... [DSN]

General options:
  -c, --command=COMMAND    run only single command (SQL or internal) and exit
  -d, --dbname=DSN         database url or connection name to connect to
  -f, --file=FILE          execute commands from file, then exit
  -l, --list               list available databases, then exit
  -v, --set=, --variable=NAME=VALUE
                           set script variable NAME to VALUE (see \set command)
  -O, --option=NAME=VALUE  set configuration option NAME (SECTION.NAME) to VALUE (see \config command)
  -U, --uset=NAME=VALUE    set setting NAME of usql to VALUE (see \uset command)
  -N, --cset=NAME=DSN      set named connection NAME to DSN (see \cset command)
  -D, --dump               write the database as a usql script to standard output or to the file of -o, then exit
      --config=FILE        config file
  -V, --version            output version information, then exit
  -X, --no-init            do not execute initialization scripts
  -1, --single-transaction
                           execute as a single transaction (if non-interactive)
  -?, --help[=options]     show this help, then exit
      --help=commands      list backslash commands, then exit
      --help=variables     list variables and settings, then exit

Input and output options:
  -a, --echo-all           echo all input from script
  -b, --echo-errors        echo failed commands
  -e, --echo-queries       echo commands sent to server
  -E, --echo-hidden        display queries that internal commands generate
  -o, --output=FILE        send query results to file
  -q, --quiet              run quietly (no messages, only query output)

Output format options:
  -A, --no-align           unaligned table output mode
  -C, --csv                CSV output mode
  -F, --field-separator=STRING
                           field separator for unaligned and CSV output (default "|" and ",")
  -G, --vertical           vertical output mode
  -H, --html               HTML table output mode
  -J, --json               JSON output mode
  -M, --markdown           markdown output mode
  -P, --pset=VAR=ARG       set printing option VAR to ARG (see \pset command)
  -R, --record-separator=STRING
                           record separator for unaligned and CSV output (default \n)
  -t, --tuples-only        print rows only
  -T, --table-attr=TEXT    set HTML table tag attributes (e.g., width, border)
  -x, --expanded           turn on expanded table output
  -z, --field-separator-zero
                           set field separator for unaligned and CSV output to zero byte
  -0, --record-separator-zero
                           set record separator for unaligned and CSV output to zero byte

Connection options:
  -w, --no-password        never prompt for password
  -W, --password           force password prompt (should happen automatically)

For more information, type "\?" (for internal commands) or "\help" (for SQL
commands) from within usql, or see https://github.com/xo/usql.
```

### Connecting to Databases

`usql` opens a database connection by [parsing a URL][dburl] and passing the
resulting connection string to [a database driver][databases]. Database
connection strings (aka "data source name" or DSNs) have the same parsing rules
as URLs, and can be passed to `usql` via command-line, or to the [`\connect`,
`\c`, and `\copy` commands][commands].

Database connections can be defined with [the `\cset` command][connection-vars]
or in [the `config.yaml` configuration file][config].

#### Database Connection Strings

Database connection strings look like the following:

```txt
  driver+transport://user:pass@host/dbname?opt1=a&opt2=b
  driver:/path/to/file
  /path/to/file
  name
```

Where the above are:

| Component                       | Description                                                                          |
| ------------------------------- | ------------------------------------------------------------------------------------ |
| `driver`                        | driver scheme name or scheme alias                                                   |
| `transport`                     | `tcp`, `udp`, `unix` or driver name <i>(for ODBC and ADODB)</i>                      |
| `user`                          | username                                                                             |
| `pass`                          | password                                                                             |
| `host`                          | hostname                                                                             |
| `dbname` <sup>[±][f-path]</sup> | database name, instance, or service name/ID                                          |
| `?opt1=a&...`                   | additional database driver options (see respective SQL driver for available options) |
| `/path/to/file`                 | a path on disk                                                                       |
| `name`                          | a connection name set by [`\cset`][connection-vars] or in [`config.yaml`][config]    |

[f-path]: #f-path "URL Paths for Databases"

<p>
  <i>
    <a id="f-path">
      <sup>±</sup> Some databases, such as Microsoft SQL Server, or Oracle
      Database support a path component (ie, <code>/dbname</code>) in the form
      of <code>/instance/dbname</code>, where <code>/instance</code> is the
      optional service identifier (aka "SID") or database instance
    </a>
  </i>
</p>

#### Driver Aliases

`usql` supports the same driver names and aliases as [the `dburl`
package][dburl]. Databases have at least one or more aliases. See [`dburl`'s
scheme documentation][dburl-schemes] for a list of all supported aliases.

##### Short Aliases

All database drivers have a short form of 2 characters, which is usually the
first 2 letters of the database driver. For example, `pg` for `postgres`, `my`
for `mysql`, `ms` for `sqlserver`, `or` for `oracle`, or `sq` for `sqlite3`.

#### Passing Driver Options

Driver options are specified as standard URL query options in the form of
`?opt1=a&opt2=b`. Refer to the [relevant database driver's documentation][databases]
for available options.

#### Paths on Disk

If a URL does not have a `driver:` scheme, `usql` will check if it is a path on
disk. If the path exists, `usql` will attempt to use an appropriate database
driver to open the path.

When the path is a Unix Domain Socket, `usql` will attempt to open it with the
MySQL driver. When the path is a directory, `usql` will attempt to open it
using the PostgreSQL driver. And, lastly, when the path is a regular file,
`usql` will attempt to open the file using the SQLite3 or DuckDB drivers.

#### Driver Defaults

As with URLs, most components in the URL are optional and many components can
be left out. `usql` will attempt connecting using defaults where possible:

```sh
# connect to postgres using the local $USER and the unix domain socket in /var/run/postgresql
$ usql pg://
```

See the relevant documentation [on database drivers][databases] for more
information.

#### The `USQL_DSN` Environment Variable

When the command line names no DSN, `usql` opens the DSN in the `USQL_DSN`
environment variable. A program or a script that holds a password can use it
to keep the password out of the argument list, which every user of the
machine can read:

```sh
$ USQL_DSN="pg://app:$PASSWORD@localhost:15432/app" usql
```

The variable holds a full DSN or the name of a connection. A DSN on the
command line wins, and `usql` then does not read the variable. `usql` removes
the variable from its own environment after it reads it, so that `\!`, the
pager and the editor do not get the password. `\c` never reads the variable.

`usql` has no environment variable for the password alone.

#### Databases in Kubernetes

`usql` opens a database that runs in Kubernetes through a port forward. The
[`dbfwd`][dbfwd] package finds the database and its credentials, and runs
`kubectl port-forward` to it. `kubectl` must be on the `PATH`, and it uses the
current context of the kubeconfig, or the one that `?context=` names:

```sh
# the Service, StatefulSet or pod pg in the namespace prod
$ usql k://pg.prod/app

# the CloudNativePG cluster pg, with another context
$ usql 'k8s+cnpg://pg.prod/app?context=staging'
```

The URL holds no password. `dbfwd` reads it from the Secret of the operator or
of the pod, so `-W` does not apply. The banner and `\conninfo` name what the
forward reached, such as `Service pg-rw in context kind-prod, namespace prod,
owned by CloudNativePG Cluster pg`, and the prompt shows the host from the URL,
such as `pg`, in place of the local address and port. When the pod restarts,
the forward follows it, and the first statement after that fails as it does
after a server restart. When no pod runs for two minutes, the forward is lost,
and `\c` with no argument starts it again.

`\k` lists the databases that `usql` can reach, with the URL that `\c` opens:

```txt
=> \k -A
    List of Kubernetes databases in context kind-prod, every namespace
 Namespace | Name |   Type   |  Kind   |     Operator     |      URL
-----------+------+----------+---------+------------------+----------------
 prod      | pg   | postgres | Cluster | CloudNativePG    | k://pg.prod/
 prod      | shop | mariadb  | MariaDB | mariadb-operator | k://shop.prod/
(2 rows)
```

`\k` lists the current namespace, `-A` every namespace, `-n NAMESPACE` one
namespace, and `--context NAME` another context. A scope narrows the list,
such as `pg*`, `pg*.prod` or `cnpg://*`, and its `k://` is optional. Only `*`
is a wildcard. `\k+` adds the roles, the ready pods, the databases, and where
the password comes from. `\k` reads no Secret.

On Linux and FreeBSD, if `usql` is killed, `kubectl` stops with it. On other
systems, a `kubectl port-forward` can keep running after `usql` is killed with
`SIGKILL`, and it must be stopped by hand.

See `dbfwd`'s [URL rules][dbfwd-url] for the types and the parts of the URL, and
its [lookup rules][dbfwd-lookup] for how it finds a database from a name.

[dbfwd]: https://github.com/xo/dbfwd
[dbfwd-url]: https://github.com/xo/dbfwd/blob/main/docs/URL.md
[dbfwd-lookup]: https://github.com/xo/dbfwd/blob/main/docs/LOOKUP.md

### Connection Examples

The following are example connection strings and additional ways to connect to
databases using `usql`:

```sh
# connect to a postgres database
$ usql pg://user:pass@host/dbname
$ usql pgsql://user:pass@host/dbname
$ usql postgres://user:pass@host:port/dbname
$ usql pg://
$ usql /var/run/postgresql
$ usql pg://user:pass@host/dbname?sslmode=disable # Connect without SSL

# connect to a mysql database
$ usql my://user:pass@host/dbname
$ usql mysql://user:pass@host:port/dbname
$ usql my://
$ usql /var/run/mysqld/mysqld.sock

# connect to a sqlserver database
$ usql sqlserver://user:pass@host/instancename/dbname
$ usql ms://user:pass@host/dbname
$ usql ms://user:pass@host/instancename/dbname
$ usql mssql://user:pass@host:port/dbname
$ usql ms://

# connect to a sqlserver database using Windows domain authentication
$ runas /user:ACME\wiley /netonly "usql mssql://host/dbname/"

# connect to a oracle database
$ usql or://user:pass@host/sid
$ usql oracle://user:pass@host:port/sid
$ usql or://

# connect to a cassandra database
$ usql ca://user:pass@host/keyspace
$ usql cassandra://host/keyspace
$ usql cassandra://host/
$ usql ca://

# connect to an alibaba maxcompute project over https, or over http with tls=false:
$ usql "mc://accessid:accesskey@service.cn-hangzhou.maxcompute.aliyun.com/myproject"
$ usql "mc://accessid:accesskey@host/myproject?region=cn-hangzhou&tls=false"

# connect to an alibaba tablestore instance, where the host
# myinstance.cn-hangzhou becomes myinstance.cn-hangzhou.ots.aliyuncs.com:
$ usql "tablestore://accessid:accesssecret@myinstance.cn-hangzhou/myinstance"

# connect to a sqlite database that exists on disk
$ usql dbname.sqlite3

# Note: when connecting to a SQLite database, if the "driver://" or
# "driver:" scheme/alias is omitted, the file must already exist on disk.
#
# if the file does not yet exist, the URL must incorporate file:, sq:, sqlite3:,
# or any other recognized sqlite3 driver alias to force usql to create a new,
# empty database at the specified path:
$ usql sq://path/to/dbname.sqlite3
$ usql sqlite3://path/to/dbname.sqlite3
$ usql file:/path/to/dbname.sqlite3

# connect to a named connection in config.yaml (see Configuration below for
# where it is on each system)
$ cat $HOME/.config/usql/config.yaml
connections:
  my_named_connection: sqlserver://user:pass@localhost/
$ usql my_named_connection

# connect with ODBC driver (needs the ODBC driver manager of the system)
$ cat /etc/odbcinst.ini
[PostgreSQL ANSI]
Description=PostgreSQL ODBC driver (ANSI version)
Driver=psqlodbca.so
Setup=libodbcpsqlS.so
Debug=0
CommLog=1
UsageCount=1

# connect to a postgres database using the odbc config above
$ usql odbc+PostgreSQL+ANSI://user:pass@localhost/dbname?TraceFile=/path/to/trace.log
```

See the [section on connection variables][connection-vars] for information on
defining connection names.

### Executing Queries and Commands

The interactive interpreter reads queries and [backslash meta (`\`) commands][commands],
sending the query to the connected database:

<!-- EXAMPLE queries -->
```sh
$ usql sqlserver://sa:pass@localhost
Connected with driver sqlserver (Microsoft SQL Server 2025 17.0.5005.3, RTM-CU9, Enterprise Developer Edition (64-bit))
Type "help" for help.

ms:sa@localhost/master=# select * from authors;
 author_id |     name
-----------+--------------
         1 | Isaac Asimov
         2 | Stephen King
(2 rows)

ms:sa@localhost/master=# select title from books
ms:sa@localhost/master-# where author_id = 2
ms:sa@localhost/master-# \p
select title from books
where author_id = 2
ms:sa@localhost/master-# \g
 title
--------
 Carrie
 Cujo
(2 rows)

ms:sa@localhost/master=#
```

A command takes one or more parameters. A parameter can be quoted with either
`'` or `"`, and [can also be backticked][backticks].

#### How input becomes statements

`usql` reads input as `psql` does, on every database:

- A statement ends at a `;` that is outside a string, a quoted name and a
  comment, or at a meta command such as `\g`.
- Write `\;` for a `;` that must not end the statement. `usql` sends it as `;`.
- The body of a stored program between `BEGIN` and `END`, and on Oracle an
  anonymous block, stays in one statement, so its `;` need no escape. Inside a
  PL/SQL package, or in the declarations of a unit before its `BEGIN`, write
  each `;` as `\;`.
- A line with only `/` and SQL Server's `GO` are not separators. They are
  text of the statement, as in `psql`.
- Input that is not typed, from `-c`, `-f`, a pipe or `\i`, runs a last
  statement that has no `;`.
- `\if`, `\elif`, `\else` and `\endif` choose the lines that run, as in
  `psql`. A branch that does not run sends no statement, runs no other meta
  command and replaces no variable, and the prompt's `%R` shows `@` there.

#### Line editing

The interactive interpreter edits lines with [`rline`][rline], which reads
`~/.inputrc` (or the file that `INPUTRC` names) as GNU Readline does. For
example, `set editing-mode vi` turns on vi mode, and
`"\e[A": history-search-backward` makes Up search the history for entries
that start with what is typed. Settings inside `$if usql` ... `$endif` apply
only to `usql`.

The section `editor` of [`config.yaml`][config] sets the line editor, with the
same keys as the shell [hail][hail]. Its keys win over `~/.inputrc`:

| Key               | Default   | Description                                                                            |
| ----------------- | --------- | -------------------------------------------------------------------------------------- |
| `editor.vi`       | `false`   | edits in vi mode                                                                       |
| `editor.color`    | `true`    | colors the input, and the text of `\p`, `\sv` and `\sf`                                |
| `editor.style`    | `onedark` | the style of the colors, as [Syntax Highlighting][highlighting] describes              |
| `editor.styles`   |           | the style of one kind of word, by the capture name of the grammar                      |
| `editor.bindings` |           | key bindings, as the lines of an inputrc file, read after the inputrc file of the user |

```yaml
editor:
  vi: true
  bindings:
    - '"\C-o": "\\x on\n"'
    - 'set completion-ignore-case on'
```

`editor.vi` and `editor.bindings` are not `usql.editor`, which names the
external editor of `\e`.

### Backslash Commands

`usql` supports interleaved backslash (`\`) meta commands to modify or alter
the way that `usql` interprets queries, formats its output, and changes the
resulting interactive flow.

```sh
(not connected)=> \c postgres://user:pass@localhost
pg:user@localhost=> select * from my_table \G
```

Available backslash meta commands can be displayed with `\?`:

<!-- EXAMPLE commands -->
```sh
$ usql
Type "help" for help.

(not connected)=> \?
General
  \q                                quit usql
  \copyright                        show usage and distribution terms for usql
  \errverbose                       show most recent error message at maximum verbosity
  \drivers                          show database drivers available to usql

Help
  \?                                show help on usql's meta (backslash) commands
  \? commands                       as \?, but shows all command aliases
  \? options                        show help on usql command-line options
  \? variables                      show help on special usql variables
  \? styles                         show usql syntax highlighting styles

Connection
  \c DSN or \c NAME                 connect to dsn or named database connection
  \c DRIVER PARAMS...               connect to database with driver and parameters
  \conninfo [-password]             display information about the current database connection,
                                    with the password when -password is given
  \Z                                close (disconnect) database connection
  \password [USER]                  change password for user

Query Execute
  \g [(OPTIONS)] [FILE] or ;        execute query (and send results to file or |pipe)
  \G [(OPTIONS)] [FILE]             as \g, but forces vertical output mode
  \gx [(OPTIONS)] [FILE]            as \g, but forces expanded output mode
  \gexec                            execute query and execute each value of the result
  \gset [PREFIX]                    execute query and store results in usql variables
  \gdesc                            describe result of query, without executing it
  \bind [PARAM]...                  set query parameters
  \timing [on|off]                  toggle timing of commands

Query View
  \crosstab [(OPTIONS)] [COLUMNS]   execute query and display results in crosstab
  \chart CHART [(OPTIONS)]          execute query and display results as a chart
  \watch [(OPTIONS)] [INTERVAL]     execute query every specified interval

Query Buffer
  \e [-raw] [FILE] [LINE]           edit the query buffer (or file) with external editor (-raw
                                    for the non-interpolated buffer)
  \ef [FUNCNAME [LINE]]             edit function definition with external editor
  \ev [VIEWNAME [LINE]]             edit view definition with external editor
  \p [-raw]                         show the contents of the query buffer (-raw for the
                                    non-interpolated buffer)
  \raw                              as \p, but forces raw mode
  \w [-raw] FILE                    write the query buffer to file (-raw for the
                                    non-interpolated buffer)
  \r                                reset (clear) the query buffer
  \s [FILE]                         display history or save it to file
  \hist [COUNT]                     show the history, or its last COUNT entries

Informational
  (options: S = show system objects, x = expanded mode, + = additional detail)
  \d[Sx+] [NAME]                    list tables, views, and sequences or describe table, view,
                                    sequence, or index
  \da[Sx+] [PATTERN]                list aggregates
  \dA[x+] [PATTERN]                 list access methods
  \dAc[x+] [AMPTRN [TYPEPTRN]]      list operator classes
  \dAf[x+] [AMPTRN [TYPEPTRN]]      list operator families
  \dAo[x+] [AMPTRN [PATTERN]]       list operators of operator families
  \dAp[x+] [AMPTRN [PATTERN]]       list support functions of operator families
  \db[x+] [PATTERN]                 list tablespaces
  \dc[Sx+] [PATTERN]                list conversions
  \dconfig[x+] [PATTERN]            list configuration parameters
  \dC[x+] [PATTERN]                 list casts
  \dd[Sx] [PATTERN]                 show object descriptions not displayed elsewhere
  \dD[Sx+] [PATTERN]                list domains
  \ddp[x] [PATTERN]                 list default privileges
  \dE[Sx+] [PATTERN]                list foreign tables
  \des[x+] [PATTERN]                list foreign servers
  \det[x+] [PATTERN]                list foreign tables and their servers
  \deu[x+] [PATTERN]                list user mappings
  \dew[x+] [PATTERN]                list foreign-data wrappers
  \df[anptw][Sx+] [NAME [TYPES]]    list [only agg/normal/procedure/trigger/window] functions
  \dF[x+] [PATTERN]                 list text search configurations
  \dFd[x+] [PATTERN]                list text search dictionaries
  \dFp[x+] [PATTERN]                list text search parsers
  \dFt[x+] [PATTERN]                list text search templates
  \dg[Sx+] [PATTERN]                list roles
  \di[Sx+] [PATTERN]                list indexes
  \dl[x+]                           list large objects, same as \lo_list
  \dL[Sx+] [PATTERN]                list procedural languages
  \dm[Sx+] [PATTERN]                list materialized views
  \dn[Sx+] [PATTERN]                list schemas
  \do[Sx+] [NAME [TYPES]]           list operators
  \dO[Sx+] [PATTERN]                list collations
  \dp[Sx] [PATTERN]                 list table, view, and sequence access privileges
  \dP[itn][x+] [PATTERN]            list [only index/table] partitioned relations [n=nested]
  \drds[x] [ROLEPTRN [DBPTRN]]      list per-database role settings
  \drg[Sx] [PATTERN]                list role grants
  \dRp[x+] [PATTERN]                list replication publications
  \dRs[x+] [PATTERN]                list replication subscriptions
  \ds[Sx+] [PATTERN]                list sequences
  \dt[Sx+] [PATTERN]                list tables
  \dT[Sx+] [PATTERN]                list data types
  \du[Sx+] [PATTERN]                list roles
  \dv[Sx+] [PATTERN]                list views
  \dx[x+] [PATTERN]                 list extensions
  \dX[x] [PATTERN]                  list extended statistics
  \dy[x+] [PATTERN]                 list event triggers
  \l[x+] [PATTERN]                  list databases
  \z[Sx] [PATTERN]                  same as \dp
  \sf[+] FUNCNAME                   show a function's definition
  \sv[+] VIEWNAME                   show a view's definition
  \ss[+] TABLE [k]                  show stats for the columns of a table
  \erd [(OPTIONS)]                  draw an entity relationship diagram of the current schema
  \k[+] [OPTIONS] [SCOPE]           list databases in Kubernetes, with the URL for \c (OPTIONS:
                                    -A, -n NAMESPACE, --context NAME)

Settings
  \config [OPTIONS] [NAME [VALUE]]  set configuration option NAME (SECTION.NAME), or show the
                                    settings of usql and print if no parameters (OPTIONS: -all
                                    shows every section, -password shows passwords)
  \pset [NAME [VALUE]]              set table print formatting option, or show all print
                                    formatting options if no parameters
  \uset [NAME [VALUE]]              set usql configuration option, or show all usql settings if
                                    no parameters
  \cset [NAME [URL]]                set named connection, or show all named connections if no
                                    parameters
  \cset NAME DRIVER PARAMS...       set named connection for driver and parameters

Input/Output
  \echo [-n] [MESSAGE]...           write message to standard output (-n for no newline)
  \qecho [-n] [MESSAGE]...          write message to \o output stream (-n for no newline)
  \warn [-n] [MESSAGE]...           write message to standard error (-n for no newline)
  \o [FILE]                         send all query results to file or |pipe
  \copy SRC DST QUERY TABLE         copy results of query from source database into table on
                                    destination database
  \copy SRC DST QUERY TABLE(A,...)  copy results of query from source database into table's
                                    columns on destination database
  \dump [OPTIONS] [FILE]            write the database as a usql script, or its schema as json
                                    or yaml, to the output, a file or |pipe (OPTIONS: -format
                                    FORMAT, -target DRIVER, -schema-only, -data-only, -schema
                                    PATTERN, -exclude-schema PATTERN, -table PATTERN,
                                    -exclude-table PATTERN, -allow-lossy, -allow-text,
                                    -restrict-key KEY)

Control/Conditional
  \set [NAME [VALUE]]               set script variable, or show all script variables if no
                                    parameters
  \unset NAME                       unset (delete) script variable
  \prompt [-TYPE] VAR [PROMPT]      prompt user to set script variable
  \i FILE                           execute commands from file
  \ir FILE                          as \i, but relative to location of current script
  \if EXPR                          begin conditional block
  \elif EXPR                        alternative within current conditional block
  \else                             final alternative within current conditional block
  \endif                            end conditional block
  \restrict RESTRICT_KEY            enter restricted mode with provided key
  \unrestrict RESTRICT_KEY          exit restricted mode if key matches

Transaction
  \begin [-read-only [ISOLATION]]   begin transaction, with optional isolation level
  \commit                           commit current transaction
  \rollback                         rollback (abort) current transaction

Operating System/Environment
  \! [COMMAND]                      execute command in shell or start interactive shell
  \cd [DIR]                         change the current working directory
  \getenv VARNAME ENVVAR            fetch environment variable
  \setenv NAME [VALUE]              set or unset environment variable of the commands that usql
                                    runs
(not connected)=>
```

Parameters passed to commands [can be backticked][backticks].

## Features and Compatibility

An overview of `usql`'s features, functionality, and compatibility with `psql`:

- [Configuration][config]
- [Variables][variables]
- [Backticks][backticks]
- [Copying Between Databases][copying]
- [Dumping a Database][dumping]
- [Syntax Highlighting][highlighting]
- [Time Formatting][timefmt]
- [Context Completion][completion]
- [Host Connection Information](#host-connection-information)
- [Startup Script][init]
- [History][history]

The `usql` project's goal is to support as much of `psql`'s core features and
functionality, and aims to be as compatible as possible.
[Contributions are always appreciated][contributing]!

#### Configuration

Every setting of `usql` has a name with a section in front of it, as in
`print.border`. The sections are:

| Section       | What it holds                                                          | Command    |
| ------------- | ---------------------------------------------------------------------- | ---------- |
| `usql`        | the [settings][settings] of `usql`, such as the pager and the prompts | `\uset`    |
| `print`       | the [display formatting settings][print-vars]                          | `\pset`    |
| `vars`        | the [script variables][runtime-vars]                                   | `\set`     |
| `charts`      | the settings of `\chart`: `charts.path` names the directory of charts | `\config`  |
| `env`         | variables of the environment of the commands that `usql` runs          | `\setenv`  |
| `connections` | the [named connections][connection-vars]                               | `\cset`    |
| `history`     | the [history][history] of the input                                    | `\config`  |
| `editor`      | the [line editor][line-editing], and the colors of the input           | `\config`  |
| `aliases`     | meta commands of the user, set only in `config.yaml`                   |            |

The `\config` [meta command][commands] shows and sets any setting by its full
name. Each command in the table sets only its own section. On the command
line, `--option NAME=VALUE`, or `-O NAME=VALUE`, sets a setting by its full
name. `-v`, `-U`, `-N` and `-P` set the sections `vars`,
`usql`, `connections` and `print`.

<!-- EXAMPLE config -->
```sh
(not connected)=> \config print.border 2
Border style is 2.
(not connected)=> \config print.border
print.border 2
(not connected)=> \config vars
vars.FOO                 'bar'
vars.LAST_ERROR_MESSAGE  ''
vars.LAST_ERROR_SQLSTATE '00000'
vars.VERSION             'usql 0.0.0-dev on linux/amd64, compiled by go1.27.5'
vars.VERSION_NAME        '0.0.0-dev'
vars.VERSION_NUM         '0'
(not connected)=>
```

`\config` with no arguments shows the sections `usql` and `print`.
`\config -all` shows every section, and `\config SECTION` shows one
section. The password of a connection URL shows as `xxxxx`, unless
`-password` is given. Nothing that `\config` sets is saved.

##### The `config.yaml` File

`usql` reads its settings from a [YAML][yaml] file,
[`config.yaml`](_samples/config.yaml), when it starts. It reads the first of
these:

1. The file that `--config` names.
2. The file that the `USQL_CONFIG` environment variable names.
3. `usql/config.yaml`, or `usql/config.yml`, in the configuration directory of
   the system: `%AppData%\usql\config.yaml` on Windows,
   `$HOME/Library/Application Support/usql/config.yaml` on macOS, and
   `$XDG_CONFIG_HOME/usql/config.yaml` on Linux and other Unix systems, which
   is `$HOME/.config/usql/config.yaml` when `XDG_CONFIG_HOME` is not set.
   macOS does not read `XDG_CONFIG_HOME`. Set `USQL_CONFIG` to use another
   file there.

When `usql` starts at a terminal and its configuration directory does not
exist, it makes the directory. It writes a `config.yaml` in which each key is
commented out and shows its default, and an `init.sql` that holds only
comments. To change a key, remove the `#` in front of it and in front of its
section. When the directory exists, `usql` writes nothing, even when a file is
missing. A run that is not at a terminal, or that has `-c`, `-f` or
`--dump`, writes nothing.

Each section of the file is a map of names and values:

```yaml
usql:
  pager: less -S
  on_error_stop: on
print:
  border: 2
  null: (null)
vars:
  SCHEMA: public
charts:
  path: charts
env:
  PGAPPNAME: usql
connections:
  my_couchbase_conn: couchbase://Administrator:P4ssw0rd@localhost
  my_oracle_conn:
    protocol: oracle
    username: system
    password: P4ssw0rd
    hostname: localhost
    port: 1521
    database: free
history:
  size: 10000
  control: [ignoreboth, erasedups]
editor:
  style: dracula
aliases:
  tables: '\dt+'
```

A value keeps the text that it is written with, so `on` stays `on` and `0123`
keeps its zero. Loading the file prints nothing. A setting that `usql` cannot
set is an error that names the file, the line and the setting, and `usql` goes
on with the other settings. A key at the top of the file that is not a section
is an error that names the section where it belongs.

The settings apply in this order, and a later one wins over an earlier one:

1. The defaults of `usql`, which read `PAGER`, `EDITOR`, `VISUAL`, `SSLMODE`
   and `NO_COLOR`, and `TERM_GRAPHICS` at a terminal.
2. `config.yaml`.
3. The `USQL_PAGER`, `USQL_EDITOR`, `USQL_SSLMODE`,
   `USQL_SHOW_HOST_INFORMATION` and `USQL_TERM_GRAPHICS` environment
   variables.
4. The command line, in the order of its options.
5. [`init.sql`][init].
6. The commands of the session.

##### `connections:`

[Named connection DSNs][connecting] are defined under `connections:` as a URL,
as a list of a driver and its parameters, or as a map of the parts of a URL,
as above. A named connection can be used on the command-line, and with
`\connect`, `\c`, `\copy`, and [other commands][commands]:

```sh
$ usql my_oracle_conn
Connected with driver oracle (Oracle Database 23.0.0.0.0)
Type "help" for help.

or:system@localhost/free=>
```

##### Password Commands

A password command is a command that writes the password of a connection, such
as a command of a password manager. `usql` runs it when it opens a connection
whose URL has no password. Put `password_command` in the map of a named
connection, or set `usql.password_command` for every connection:

```yaml
usql:
  password_command: pass show databases/default
connections:
  ora-prod:
    protocol: oracle
    username: system
    hostname: ora-prod.example.com
    port: 1521
    database: free
    password_command: op read op://Databases/ora-prod/password
```

The command of a named connection wins over `usql.password_command`. `usql`
runs the command through the shell, as it runs `\!`. The command reads the
parts of the URL on its standard input, with one `KEY=VALUE` line for each
part, as git gives them to its credential helpers:

```text
protocol=oracle
host=ora-prod.example.com
port=1521
database=free
username=system
```

`protocol` is the full name of the driver. A key with no value is left out.
When the URL has no user name, `username` is the user of the system.

The first line of the standard output of the command is the password. The
standard error of the command goes to the standard error of `usql`. When the
command exits with a status other than 0, or writes nothing, `usql` connects
with no password, and `-W` asks for one. When the command runs for more than 10
seconds, `usql` stops it, writes an error that names the command, and connects
with no password. `usql` does not show the password, and does not put it in a
variable.

`\connect`, `\copy` and `-W` run the command. `usql` runs no command for a URL
that has a password, for a database file such as a SQLite file, for a named
connection of a driver and its parameters, or for a connection that
[`dbfwd`][dbfwd] forwards.

##### `env:`

The settings of `env` are added to the environment of each command that `usql`
runs: a shell command of `\!`, a backtick, `\g |command`, `\o |command`, the
pager and the editor. They do not change the environment of `usql` itself, so
`env.USQL_PAGER` does not set the pager. `\setenv NAME VALUE` sets
`env.NAME`, and `\setenv NAME` removes `NAME` from the environment of the
commands.

##### `aliases:`

An alias is a meta command of the user. With the alias `tables: '\dt+'`, the
input `\tables` runs `\dt+`. The text of an alias can be meta commands, SQL,
or several lines, and runs as the text of `-c` does. An alias cannot take the
name of a meta command of `usql`. Only `config.yaml` sets an alias.
`\? commands` lists the aliases after the meta commands.

The words after the name of an alias are its arguments. `usql` reads them as
it reads the arguments of `\set`. Quotes are removed, a variable is replaced
by its value, and a command between backticks runs. While the alias runs, the
first word is the variable `arg1`, the second is `arg2`, and so on. The text
uses them as other variables, as `:arg1`, `:'arg1'` and `:"arg1"`:

```yaml
aliases:
  rows: 'select count(*) from :"arg1";'
```

With this alias, `\rows books` runs `select count(*) from "books";`. A word
that is not given leaves its variable unset, so `:arg2` stays as it is
written, as in `psql`. An alias with no words also runs, and then no `argN`
variable is set. An alias that runs another alias gives it its own words.

When the alias ends, each `argN` variable gets back the value that it had
before the alias, and a variable that was not set is unset again. A statement
that the alias leaves in the query buffer stays there. Its variables are
replaced when it is sent, after `arg1` and the others have their old values
again. To use a word in a statement, end the statement with `;` in the text of
the alias.

#### Variables

`usql` has [script][runtime-vars] variables, [connection][connection-vars]
variables, [display formatting][print-vars] variables, and [settings][settings]
of its own. They are set with `\set`, `\cset`, `\pset` and `\uset`
respectively, or with [`\config`][config] by their full names, such as
`vars.FOO` and `print.border`. `\set` is only for scripts: a setting such as
`pager` is not a variable, and `\set pager less` is an error that says to use
`\uset`.

##### Runtime Variables

Script variables are managed with the `\set` and `\unset` [commands][commands]:

<!-- EXAMPLE set-unset -->
```sh
(not connected)=> \unset FOO
(not connected)=> \set FOO bar
(not connected)=>
```

Script variables can be displayed with `\set`:

<!-- EXAMPLE set-show -->
```sh
(not connected)=> \set
FOO = 'bar'
LAST_ERROR_MESSAGE = ''
LAST_ERROR_SQLSTATE = '00000'
VERSION = 'usql 0.0.0-dev on linux/amd64, compiled by go1.27.5'
VERSION_NAME = '0.0.0-dev'
VERSION_NUM = '0'
(not connected)=>
```

###### Variable Interpolation

When a script variable `NAME` has been `\set`, then `:NAME`, `:'NAME'`, and
`:"NAME"` will be interpolated into the query buffer:

<!-- EXAMPLE interpolate -->
```sh
ms:sa@localhost/master=# \set FOO 'Stephen King'
ms:sa@localhost/master=# select * from authors where name = :'FOO';
 author_id |     name
-----------+--------------
         2 | Stephen King
(1 row)

ms:sa@localhost/master=#
```

Where a runtime variable is used as `:'NAME'` or `:"NAME"`, the interpolated
value is quoted as a string literal or as a quoted name, as the database of
the connection reads it. On SQL Server, `:'NAME'` gives `N'...'` and
`:"NAME"` gives `[...]`. On MySQL, `:"NAME"` gives a name between backticks.
On PostgreSQL, a value with a backslash gives ` E'...'`, as in `psql`. When
`usql` is not connected, the value is quoted with `'` or `"`, and each `'` or
`"` in it is doubled. When a value cannot be quoted for the database, `usql`
reports an error and leaves the variable as it is written:

<!-- EXAMPLE interpolate-quoted -->
```sh
ms:sa@localhost/master=# \set TBLNAME authors
ms:sa@localhost/master=# \set COLNAME name
ms:sa@localhost/master=# \set FOO 'Isaac Asimov'
ms:sa@localhost/master=# select * from :TBLNAME where :"COLNAME" = :'FOO'
ms:sa@localhost/master-#
```

The query buffer and interpolated values can be displayed with `\p` and
`\print`, or the raw query buffer can be displayed with `\raw`:

<!-- EXAMPLE interpolate-print -->
```sh
ms:sa@localhost/master=# select * from :TBLNAME where :"COLNAME" = :'FOO'
ms:sa@localhost/master-# \p
select * from authors where [name] = N'Isaac Asimov'
ms:sa@localhost/master-# \raw
select * from :TBLNAME where :"COLNAME" = :'FOO'
ms:sa@localhost/master-#
```

<hr/>

> **Note**
>
> Variables contained within other strings <b><u>will not</b></u> be interpolated:

<!-- EXAMPLE not-interpolated -->
```sh
ms:sa@localhost/master=# select ':FOO' as foo;
 foo
------
 :FOO
(1 row)

ms:sa@localhost/master=# \p
select ':FOO' as foo;
ms:sa@localhost/master=#
```

<hr/>

##### Connection Variables

Connection variables work similarly to runtime variables, and are managed with
`\cset`. Connection variables can be used with the `\c`, `\connect`, `\copy`,
or [other commands][commands]:

<!-- EXAMPLE cset-connect -->
```sh
(not connected)=> \cset my_conn sqlserver://sa:pass@localhost
(not connected)=> \c my_conn
Connected with driver sqlserver (Microsoft SQL Server 2025 17.0.5005.3, RTM-CU9, Enterprise Developer Edition (64-bit))
ms:sa@localhost/master=#
```

Connection variables are not interpolated into queries. See the [configuration
section for information on defining persistent connection variables][config].

Connection variables can be displayed with `\cset`:

<!-- EXAMPLE cset-show -->
```sh
(not connected)=> \cset
my_conn 'postgres://user:xxxxx@localhost'
(not connected)=>
```

##### Display Formatting (Print) Variables

Display formatting variables can be set using `\pset` and [other
commands][commands]:

<!-- EXAMPLE pset-set -->
```sh
(not connected)=> \pset time Kitchen
Time display is "Kitchen" ("3:04PM").
(not connected)=> \a
Output format is unaligned.
(not connected)=>
```

Display formatting variables can be displayed with `\pset`:

<!-- EXAMPLE pset-show -->
```sh
(not connected)=> \pset
border                   1
columns                  0
csv_fieldsep             ","
expanded                 off
fieldsep                 "|"
fieldsep_zero            off
footer                   on
format                   aligned
header_align             center
json_indent              0
linestyle                ascii
locale                   C
null                     ""
numericlocale            off
pager                    off
pager_min_lines          0
recordsep                "\n"
recordsep_zero           off
tableattr
time                     Kitchen
timezone
title
tuples_only              off
unicode_border_linestyle single
unicode_column_linestyle single
unicode_header_linestyle single
xheader_width            full
(not connected)=>
```

##### Settings

The settings of `usql`, such as the pager, the editor, the prompts and
`on_error_stop`, are managed with the `\uset` [command][commands], which works as
`\pset` does. Without arguments it shows every setting, with a name it shows
that setting, and with a name and a value it sets it. The value is read as the
other meta commands read an argument: it can be quoted, `:name` is interpolated
and a backtick runs a command.

<!-- EXAMPLE uset -->
```sh
(not connected)=> \uset pager "less -R"
pager is "less -R"
(not connected)=> \uset on_error_stop on
on_error_stop is on
(not connected)=> \uset
echo                  none
echo_hidden           off
editor                ""
encoding              utf-8
fetch_count           0
on_error_stop         on
pager                 "less -R"
password_command      ""
prompt1               "%S%N%m%/%R%# "
prompt2               "%S%N%m%/%R%# "
prompt3               ">> "
quiet                 off
show_host_information true
sslmode               retry
term_graphics
(not connected)=>
```

A setting can also be given on the command line with `--uset NAME=VALUE`, or
`-U NAME=VALUE`, or `-O usql.NAME=VALUE`, and `-q` is `--uset quiet=on`. The
environment variables `PAGER`, `EDITOR` and `VISUAL` give the default value of
their settings, which [`config.yaml`][config] can change. The environment
variables `USQL_PAGER`, `USQL_EDITOR`, `USQL_SSLMODE`,
`USQL_SHOW_HOST_INFORMATION` and `USQL_TERM_GRAPHICS` win over `config.yaml`.

A script read with `-f`, `\i`, `\ir`, `init.sql` or from a pipe is UTF-8 unless
it starts with the byte order mark of UTF-16 or UTF-32, as a file that Windows
Notepad or PowerShell saved can. For a script in another encoding, set
`encoding` to its name in the [WHATWG Encoding Standard][whatwg-encoding], such
as `windows-1252`, `shift_jis`, `euc-kr` or `gb18030`:

```sh
$ usql --uset encoding=windows-1252 -f legacy.sql pg://
```

A file takes the setting when it is opened, and a pipe when it is first read. A
script that is not valid UTF-8 in its encoding stops `usql` with an error that
names the file and the line.

Use the `\? variables` [command][commands] to display help information and to
list the variables and the settings recognized by `usql`:

```sh
(not connected)=> \? variables
```

#### Backticks

[Backslash (`\`) meta commands][commands] support backticks on parameters:

<!-- EXAMPLE backticks-echo -->
```sh
(not connected)=> \echo Welcome `echo $USER` -- 'running on:' "(" `uname -s` ")"
Welcome user -- running on: ( Linux )
(not connected)=>
```

`usql` passes a backticked parameter, exactly as written, to the shell that
`USQL_SHELL` or else `SHELL` names. A backticked parameter can be combined with
`\set`:

<!-- EXAMPLE backticks-set -->
```sh
(not connected)=> \set MYVAR `uname -s`
(not connected)=> \set
LAST_ERROR_MESSAGE = ''
LAST_ERROR_SQLSTATE = '00000'
MYVAR = 'Linux'
SHELL_ERROR = 'false'
SHELL_EXIT_CODE = '0'
VERSION = 'usql 0.0.0-dev on linux/amd64, compiled by go1.27.5'
VERSION_NAME = '0.0.0-dev'
VERSION_NUM = '0'
(not connected)=> \echo :MYVAR
Linux
(not connected)=>
```

#### Copying Between Databases

`usql` provides a `\copy` command that reads data from a source database DSN
and writes to a destination database DSN:

```sh
(not connected)=> \cset PGDSN postgres://user:pass@localhost
(not connected)=> \cset MYDSN mysql://user:pass@localhost
(not connected)=> \copy PGDSN MYDSN 'select book_id, author_id from books' 'books(id, author_id)'
```

As demonstrated above, the `\copy` command does not require being connected to
a database, and will not modify or change the current open database connection
or state.

Any valid URL or DSN name can be used for the source and destination database:

```sh
(not connected)=> \cset MYDSN mysql://user:pass@localhost
(not connected)=> \copy postgres://user:pass@localhost MYDSN 'select book_id, author_id from books' 'books(id, author_id)'
```

`usql` writes the rows to the destination in batches, and each batch commits
alone. If a copy fails, the rows of the batches before the error stay in the
table. The destination must be a database whose tables
[dbmeta](https://github.com/xo/dbmeta) can read and fill, and `\copy` refuses
any other database with an error that names it.

<hr/>

> **Note**
>
> `usql`'s `\copy` is distinct from and <b><u>does not</u></b> function like
> `psql`'s `\copy`.

<hr/>

##### Copy Parameters

The `\copy` command has two parameter forms:

```txt
\copy SRC DST QUERY TABLE
\copy SRC DST QUERY TABLE(COL1, COL2, ..., COLN)
```

Where:

- `SRC` - is the [source database URL][connecting] to connect to, and where the
  `QUERY` will be executed
- `DST` - is the [destination database URL][connecting] to connect to, and where
  the destination `TABLE` resides
- `QUERY` - is the query to execute on the `SRC` connection, the results of which
  will be copied to `TABLE`
- `TABLE` - is the destination table name, followed by an optional SQL-like column
  list of the form `(COL1, COL2, ..., COLN)`
- `(COL1, COL2, ..., COLN)` - a list of the destination column names, 1-to-N

The usual rules for [variables, interpolation, and quoting][variables] apply to
`\copy`'s parameters.

###### Quoting

`QUERY` and `TABLE` **_must_** be quoted when containing spaces:

```sh
$ usql
(not connected)=> \echo :SOURCE_DSN :DESTINATION_DSN
pg://postgres:P4ssw0rd@localhost/ mysql://localhost
(not connected)=> \copy :SOURCE_DSN :DESTINATION_DSN 'select * from mySourceTable' 'myDestination(colA, colB)'
COPY 2
```

###### Column Counts

The `QUERY` **_must_** return the same number of columns as defined by
the `TABLE` expression:

```sh
$ usql
(not connected)=> \copy csvq:. sq:test.db 'select * from authors' authors
error: the query gives 2 columns, and the copy into authors fills 1: name
(not connected)=> \copy csvq:. sq:test.db 'select name from authors' authors(name)
COPY 2
```

###### Datatype Compatibility and Casting

`usql` finds `TABLE` as the destination database finds it, and reads its
columns from the catalog of the destination. It converts each value to the
type of its column, such as the text `1` to an integer. It reads each value by
the rules of the driver of the source, so a MySQL `TIMESTAMP` keeps its
instant in any time zone of the client, and a SQL Server `UNIQUEIDENTIFIER`
keeps the order of its bytes. A value that the column cannot hold stops the
copy with an error that names the column and the row.

If a `QUERY` returns a value that `usql` cannot convert, the `QUERY` can use
the conversion functions of the source database to cast the column to a type
that `TABLE`'s column takes:

```sh
$ usql
(not connected)=> \copy postgres://user:pass@localhost mysql://user:pass@localhost 'SELECT uuid_column::TEXT FROM myPgTable' myMyTable
COPY 1
```

###### Importing Data from CSV

The `\copy` command is capable of importing data from CSV's (or any other
database!) using the `csvq` driver:

<!-- EXAMPLE copy-csv -->
```sh
$ cat authors.csv
author_id,name
1,Isaac Asimov
2,Stephen King
$ cat books.csv
book_id,author_id,title
1,1,I Robot
2,2,Carrie
3,2,Cujo
$ usql
Type "help" for help.

(not connected)=> -- setting variables to make connections easier
(not connected)=> \set SOURCE_DSN csvq://.
(not connected)=> \set DESTINATION_DSN sqlite3:booktest.db
(not connected)=> -- connecting to the destination and creating the schema
(not connected)=> \c :DESTINATION_DSN
Connected with driver sqlite3 (SQLite 3.54.1)
sq:booktest.db=> create table authors (author_id integer, name text);
CREATE TABLE
sq:booktest.db=> create table books (book_id integer not null primary key autoincrement, author_id integer, title text);
CREATE TABLE
sq:booktest.db=> -- adding an extra row to books prior to copying
sq:booktest.db=> insert into books (author_id, title) values (1, 'Foundation');
INSERT 1
sq:booktest.db=> -- disconnecting to demonstrate that \copy opens new database connections
sq:booktest.db=> \disconnect
(not connected)=> -- copying data from SOURCE -> DESTINATION
(not connected)=> \copy :SOURCE_DSN :DESTINATION_DSN 'select * from authors' authors
COPY 2
(not connected)=> \copy :SOURCE_DSN :DESTINATION_DSN 'select author_id, title from books' 'books(author_id, title)'
COPY 3
(not connected)=> \c :DESTINATION_DSN
Connected with driver sqlite3 (SQLite 3.54.1)
sq:booktest.db=> select * from authors;
 author_id |     name
-----------+--------------
         1 | Isaac Asimov
         2 | Stephen King
(2 rows)

sq:booktest.db=> select * from books;
 book_id | author_id |   title
---------+-----------+------------
       1 |         1 | Foundation
       2 |         1 | I Robot
       3 |         2 | Carrie
       4 |         2 | Cujo
(4 rows)

sq:booktest.db=>
```

<hr/>

> **Note**
>
> When importing large datasets (> 1GiB) from one database to another, it is
> better to use a database's native clients and tools.

<hr/>

###### Reusing Connections with Copy

The `\copy` command (and all `usql` commands) [works with variables][variables].
When scripting, or when needing to perform multiple `\copy` operations from/to
multiple sources/destinations, the best practice is to `\set` connection
variables either in a script or in [the `init.sql` startup script][init].

Similarly, passwords can be kept out of scripts by defining [named
connections][connection-vars] in [the `config.yaml` file][config].

For example:

```sh
$ cat $HOME/.config/usql/config.yaml
connections:
  pglocal: postgres://postgres:P4ssw0rd@localhost:49153?sslmode=disable
  orlocal: oracle://system:P4ssw0rd@localhost:1521/orasid
$ usql
Type "help" for help.

(not connected)=> \copy pglocal orlocal 'select staff_id, first_name from staff' 'staff(staff_id, first_name)'
COPY 18
```

#### Dumping a Database

`usql` writes a database as a `usql` script, which `usql -f` runs to make the
database again. The script holds the schema and the rows, in the order that
pg_dump writes them. `--target` writes it for another database, such as
DuckDB.

`--format json` and `--format yaml` write the schema with no rows, as
[dbmeta] reads it. This is dbmeta's snapshot of the schema. It lists
the tables, columns, indexes, views and other objects in a fixed order, so the
same database gives the same file. A `diff` of two files shows how two schemas
differ. The YAML file has the keys of the JSON file, in the same order. The
default format is `sql`, the script.

On the command line, `--dump`, or `-D`, writes the dump to standard output, or
to the file that `-o` names, and then exits. Inside `usql`, `\dump` writes it
to the output, to a file, or to a command after `|`:

```sh
$ usql pg://localhost/app --dump -o app.sql
$ usql pg://localhost/app --dump --target duckdb --exclude-table 'audit%'
$ usql pg://localhost/app --dump --format json -o app.json
(not connected)=> \c pg://localhost/app
pg:user@localhost/app=> \dump -schema-only schema.sql
pg:user@localhost/app=> \dump -table 'app.%' |gzip > app.sql.gz
pg:user@localhost/app=> \dump -format yaml app.yaml
```

`--dump` and `\dump` take the same options. The command line writes them as
`--NAME`, and `\dump` as `-NAME`:

| Option                   | What it does                                                         |
| ------------------------ | -------------------------------------------------------------------- |
| `format FORMAT`          | `sql`, the default, or `json` or `yaml` for the schema with no rows  |
| `target DRIVER`          | write the dump for another database, such as `duckdb`                |
| `schema-only`            | dump the schema and no rows                                          |
| `data-only`              | dump the rows and no schema                                          |
| `schema PATTERN`         | dump the schemas that match the pattern, which can repeat            |
| `exclude-schema PATTERN` | do not dump the schemas that match the pattern, which can repeat     |
| `table PATTERN`          | dump the tables that match the pattern, which can repeat             |
| `exclude-table PATTERN`  | do not dump the tables that match the pattern, which can repeat      |
| `allow-lossy`            | allow a type of the target that holds less than the source type      |
| `allow-text`             | allow the string type of the target for a type that it does not have |
| `restrict-key KEY`       | the key of the `\restrict` line of the dump, random by default       |

A pattern is a pattern of SQL `LIKE`. A table pattern with a dot, such as
`app.%`, matches the schema and the table together. With `table`, the script
has no `CREATE SCHEMA`, as with `pg_dump`. If the schema does not exist where you
run the script, create it first.

The formats `json` and `yaml` take the patterns and `schema-only`. They refuse
`data-only`, `target`, `allow-lossy`, `allow-text` and `restrict-key`, because
the snapshot holds no rows, is not written for a target and is not a script.

The dump reads the schema and the rows in one transaction, so that they agree.
Inside a transaction that `\begin` started, `\dump` reads in that
transaction, and so it includes the changes that are not committed yet.
Outside such a transaction, the dump goes to a temporary file that only its
owner can read, and its destination gets the dump only when it is complete. So
standard output or a command gets a whole script or nothing. When the database
fails to read the rows, the dump waits and starts again in a new transaction,
at most 3 times. A value that the dump cannot write stops it at once. Oracle refuses to read a table that was made a few seconds before the
transaction started, and a new try a little later reads it. A file is written
whole or not at all, and only its owner can read it. `--dump` runs
no `init.sql`. Neither form reads its options from `config.yaml`, `-O` or a
`USQL_` variable, so that a setting cannot change what a dump writes.

#### Syntax Highlighting

Interactive input is highlighted as you type it. `usql` parses the input with
the grammar of [transit][transit], and the SQL of each statement with the grammar
of the dialect of the connection. The body of a PostgreSQL function or `DO`
block in PL/pgSQL or SQL, and the SQL in a string of `EXECUTE IMMEDIATE`,
`EXEC` or `PREPARE`, have the colors of their own grammar. A body in another
language, such as PL/Python, is a string. The colors come from a [style][styles] of
transit, which has the styles of Chroma. The section `editor` of
[`config.yaml`][config] controls highlighting:

| Key             | Default   | Description                                                                            |
| --------------- | --------- | -------------------------------------------------------------------------------------- |
| `editor.color`  | `true`    | turns highlighting on and off                                                          |
| `editor.style`  | `onedark` | the [name of a style][styles], or the path of a style file of transit                  |
| `editor.styles` |           | the style of one kind of word, by the capture name of the grammar, over `editor.style` |

`\config` sets them in a session, and the change shows at once. `\? styles`
lists the names of the styles, and names the style in use. A relative path of
`editor.style` is relative to the directory of `config.yaml`. The line editor
finds the depth of the colors of the terminal, and a `NO_COLOR` variable turns
them off.

A value of `editor.styles` is a style of transit, such as `bold #c678dd`, or a
style of [`rline`][rline], such as `bold ansi-fuchsia`. An empty value takes the
color off. `\config editor.styles.NAME VALUE` sets one of them:

```yaml
editor:
  style: dracula
  styles:
    keyword: 'bold #ff79c6'
    comment: 'italic #6272a4'
```

<!-- EXAMPLE syntax-highlighting -->
```sh
$ usql
Type "help" for help.

(not connected)=> \config editor.style dracula
(not connected)=> \config editor.style
editor.style "dracula"
(not connected)=> \config editor.color off
(not connected)=>
```

#### Context Completion

When using the interactive shell, context completion is available in `usql` by
hitting the `<Tab>` key. For example, hitting `<Tab>` can complete some parts
of `SELECT` queries on a SQL Server database:

<!-- EXAMPLE completion-select -->
```sh
$ usql sqlserver://sa:pass@localhost
Connected with driver sqlserver (Microsoft SQL Server 2025 17.0.5005.3, RTM-CU9, Enterprise Developer Edition (64-bit))
Type "help" for help.

ms:sa@localhost/master=# select * f
 1 from
 2 fetch
 3 full outer join
```

Or, for example completing [backslash commands][commands] while connected to a
database:

<!-- EXAMPLE completion-meta -->
```sh
$ usql sqlserver://sa:pass@localhost
Connected with driver sqlserver (Microsoft SQL Server 2025 17.0.5005.3, RTM-CU9, Enterprise Developer Edition (64-bit))
Type "help" for help.

ms:sa@localhost/master=# \g
 1 \g        4 \gset     7 \getenv
 2 \go       5 \gdesc
 3 \gx       6 \gexec
```

Not all commands, contexts, or databases support completion. To help improve
it, see [the section below on contributing][contributing].

Command completion can be canceled with `<Control-C>`.

#### Time Formatting

By default, `usql` prints a date, a time and a timestamp as `psql` prints them,
on every database that it knows the time types of:

| Type                     | Display                     |
| ------------------------ | --------------------------- |
| date                     | `2026-10-10`                |
| time                     | `12:34:56.5`                |
| time with time zone      | `12:34:56+05:30`            |
| timestamp                | `2026-10-10 12:34:56.5`     |
| timestamp with time zone | `2026-10-10 12:34:56+07`    |

A fraction of a second has no zeros at its end. An offset has its minutes only
when they are not zero. A timestamp with a time zone prints in the zone that
`\pset timezone` sets. When it is not set, a timestamp of PostgreSQL prints in
the time zone of the session, as psql prints it, and `SET TIME ZONE` changes
that zone. On another database, it prints in the zone that the driver gives
it. A value of a column whose type `usql` does not know
prints in [RFC3339Nano][go-time].

`\pset time FORMAT` prints every time/date column with one [Go time
format][go-time] instead. `\pset time ''` goes back to the default:

<!-- EXAMPLE time -->
```sh
$ usql sqlserver://sa:pass@localhost
Connected with driver sqlserver (Microsoft SQL Server 2025 17.0.5005.3, RTM-CU9, Enterprise Developer Edition (64-bit))
Type "help" for help.

ms:sa@localhost/master=# \pset time
Time display is unset. Each date and time prints as psql prints its type.
ms:sa@localhost/master=# select cast('2026-10-31 09:41:27.123456' as datetime2) as stamp;
           stamp
----------------------------
 2026-10-31 09:41:27.123456
(1 row)

ms:sa@localhost/master=# \pset time Kitchen
Time display is "Kitchen" ("3:04PM").
ms:sa@localhost/master=# select cast('2026-10-31 09:41:27.123456' as datetime2) as stamp;
 stamp
--------
 9:41AM
(1 row)

ms:sa@localhost/master=#
```

`usql`'s time format supports any [Go supported time format][go-time], or can
be any standard Go const name, such as `Kitchen` above. See below for an
overview of the [available time constants](#time-constants).

##### Time Constants

The following are the time constant names available in `usql`, corresponding
time format value, and example display output:

| Constant    |                                Format |        Display <sup>[↓][f-ts]</sup> |
| ----------- | ------------------------------------: | ----------------------------------: |
| ANSIC       |            `Mon Jan _2 15:04:05 2006` |          `Wed Aug  3 20:12:48 2022` |
| UnixDate    |        `Mon Jan _2 15:04:05 MST 2006` |      `Wed Aug  3 20:12:48 UTC 2022` |
| RubyDate    |      `Mon Jan 02 15:04:05 -0700 2006` |    `Wed Aug 03 20:12:48 +0000 2022` |
| RFC822      |                 `02 Jan 06 15:04 MST` |               `03 Aug 22 20:12 UTC` |
| RFC822Z     |               `02 Jan 06 15:04 -0700` |             `03 Aug 22 20:12 +0000` |
| RFC850      |      `Monday, 02-Jan-06 15:04:05 MST` | `Wednesday, 03-Aug-22 20:12:48 UTC` |
| RFC1123     |       `Mon, 02 Jan 2006 15:04:05 MST` |     `Wed, 03 Aug 2022 20:12:48 UTC` |
| RFC1123Z    |     `Mon, 02 Jan 2006 15:04:05 -0700` |   `Wed, 03 Aug 2022 20:12:48 +0000` |
| RFC3339     |           `2006-01-02T15:04:05Z07:00` |              `2022-08-03T20:12:48Z` |
| RFC3339Nano | `2006-01-02T15:04:05.999999999Z07:00` |       `2022-08-03T20:12:48.693257Z` |
| Kitchen     |                              `3:04PM` |                            `8:12PM` |
| Stamp       |                     `Jan _2 15:04:05` |                   `Aug  3 20:12:48` |
| StampMilli  |                 `Jan _2 15:04:05.000` |               `Aug  3 20:12:48.693` |
| StampMicro  |              `Jan _2 15:04:05.000000` |            `Aug  3 20:12:48.693257` |
| StampNano   |           `Jan _2 15:04:05.000000000` |         `Aug  3 20:12:48.693257000` |

[f-ts]: #f-ts "Timestamp Value"

<p>
  <i>
    <a id="f-ts"><sup>↓</sup> Generated using timestamp <code>2022-08-03T20:12:48.693257Z</code></a><br>
  </i>
</p>

#### Host Connection Information

By default, `usql` displays connection information when it connects to a
database. Some databases and connections do not work with this. Set the
environment variable `USQL_SHOW_HOST_INFORMATION` to `false` to turn it off:

<!-- EXAMPLE host-information-env -->
```sh
$ export USQL_SHOW_HOST_INFORMATION=false
$ usql sqlserver://sa:pass@localhost
Type "help" for help.

ms:sa@localhost/master=#
```

`show_host_information` is a [setting][settings] of `usql`, and is set with
`\uset`. Additionally, it can be passed via the command-line using `--uset`:

<!-- EXAMPLE host-information-uset -->
```sh
$ usql --uset show_host_information=false sqlserver://sa:pass@localhost
Type "help" for help.

ms:sa@localhost/master=# \uset show_host_information true
show_host_information is true
ms:sa@localhost/master=# \connect sqlserver://sa:pass@localhost
Connected with driver sqlserver (Microsoft SQL Server 2025 17.0.5005.3, RTM-CU9, Enterprise Developer Edition (64-bit))
ms:sa@localhost/master=#
```

#### Terminal Graphics

`usql` supports terminal graphics for [Kitty][kitty-graphics], [iTerm][iterm-graphics],
and [Sixel][sixel-graphics] enabled terminals using the [`github.com/kenshaw/rasterm` package][rasterm].
Terminal graphics are on only in an interactive session, unless the command
line turns them on, as described below.

##### Detection and Support

When it starts at a terminal, `usql` asks the terminal which graphics it
draws, and waits up to 250 ms for the answer. In tmux, it asks tmux for the
terminal of its client. When the terminal does not answer, `usql` reads
`TERM`, `TERM_PROGRAM` and the other environment variables of the terminal.
`USQL_TERM_GRAPHICS` and `TERM_GRAPHICS` choose the graphics with no query.
Keys typed while `usql` waits for the answer go to the line editor.

When support is available, the logo will be displayed at the start of an
interactive session:

<div style="padding-left: 20px;">
  <img src="https://raw.githubusercontent.com/xo/usql-logo/main/usql-interactive.png" height="120">
</div>

##### Charts and Graphs

The [`\chart` command][commands] can be used to display a chart
directly in the terminal:

<div style="padding-left: 20px;">
  <img src="https://raw.githubusercontent.com/xo/usql-logo/main/chart-example.png" height="120">
</div>

`\chart help` lists the charts and their options. `\chart file=NAME` writes
the chart to a file as SVG, and does not need a terminal with graphics.
See [`_samples/chart.sql`](_samples/chart.sql) for a sample that makes a
PostgreSQL table and draws it.

`type` sets the type of the chart, and other options name the columns:

| Type          | Columns                                          | Shows                              |
| ------------- | ------------------------------------------------ | ---------------------------------- |
| `bar`         | `x`, `y`, `color`                                | a number for each label            |
| `line`        | `x`, `y`, `color`                                | a number over time                 |
| `area`        | `x`, `y`, `color`                                | the parts of a total over time     |
| `scatter`     | `x`, `y`, `color`                                | two numbers against each other     |
| `histogram`   | `x`, `color`                                     | how often the values of `x` occur  |
| `heatmap`     | `x`, `y`, `value`                                | a number for each pair of labels   |
| `boxplot`     | `x`, `y`                                         | the median, the quartiles and the outliers of `y` |
| `candlestick` | `x`, `open`, `high`, `low`, `close`, `volume`    | prices                             |

For example, this query draws a line for each city:

```sql
select day, city, temperature from weather order by day
\chart type=line x=day y=temperature color=city
```

With no `type`, a result with a column of labels is a bar chart, and a result
of numbers is a line chart. usql finds a column that no option names from the
types of the columns. If the choice is not clear, `\chart` prints an error that
names the options and the columns. `y` of a bar, line or area chart takes more
than one column, as in `y=coffee,tea`.

`stack=on` puts the series of a bar chart on top of each other, and
`stack=share` shows them as shares of the total. `orient=horizontal` draws the
bars or the boxes from left to right. `bins=NUM` sets the largest number of
steps of a histogram.

An axis that goes below zero can have labels on each side of zero and none at
zero, such as `-0.6` and `0.4`. `zero=on` puts a label at zero. A tall chart can
then have more labels.

The renderer is [zuzu][zuzu], which draws charts in pure Go, so a build with
`CGO_ENABLED=0` has the renderer too. The text of a chart uses the IBM Plex
Sans font that zuzu holds, so a chart looks the same on every machine.
Every build has it, unless its build tags leave it out. The tag `no_charts`
leaves it out, and so does `no_drivers` unless the tag `charts` is also given.
A build without it reports that it has no chart renderer.

##### Charts from a Vega-Lite File

`\chart spec=NAME` draws a [Vega-Lite][vega-lite] spec that you write, with
the rows of the query as its data. usql reads the file `NAME`, `NAME.json` or
`NAME.vl.json`, in that order, in the directory of the setting `charts.path`.
That directory is `charts` in the directory of the configuration file, unless
the setting names another.

usql sets the `data` of the spec to the rows, with one object for each row
and the column names as the keys. A column of numbers gives numbers, and a
NULL in it gives `null`. Every other column gives strings, and a NULL in it
gives an empty string. `size` and `bg` apply only when the spec has no
`width`, `height` or `background`, and `zero=on` only when its `config` has no
`zuzu.zeroLabel`. The options that describe a chart, such as
`title`, `type` and `x`, cannot be used with `spec`. `file` and the terminal
graphics work as for any chart.

`\chart source` writes the spec of a chart that usql makes, without its data,
and does not draw it. With `file=NAME`, it writes the spec to a file. Put that
file in the directory of `charts.path`, change it, and draw it with `spec`.

For example, put this spec in `charts/bars.json`:

```json
{
  "mark": "bar",
  "encoding": {
    "x": {"field": "fruit", "type": "nominal"},
    "y": {"field": "sold", "type": "quantitative"}
  }
}
```

Then this query writes a bar chart to `out.svg`:

```sql
select 'Apples' as fruit, 28 as sold union all select 'Figs', 81
\chart spec=bars file=out.svg
```

zuzu draws the marks `bar`, `line`, `area`, `point`, `circle`, `square`,
`tick`, `rect`, `rule`, `text`, `arc` and `trail`, and the composite marks
`boxplot`, `errorbar` and `errorband`. It leaves out a feature of the spec that
it does not support, and usql does not report it.

##### Entity Relationship Diagrams

`\erd` draws an entity relationship diagram of the tables of the schema that
the connection uses by default, such as `public` on PostgreSQL. Each table is a
box with its columns, their types and their keys. Each foreign key is a line
between two tables. Tables that no foreign key joins are packed in rows.
`schema=NAME` draws another schema.

usql writes the diagram as the source of a Mermaid `erDiagram`, or of a graph
of Graphviz DOT with `syntax=dot`, and zuzu draws it. `\erd source` writes the
source and does not draw it, so it also works in a build without the chart
renderer. `file`, `bg` and `title` work as for `\chart`. A file whose name ends
in `.png` gets a PNG image, and any other file gets SVG. `size=WxH` sets the
size of the image or of the SVG file, and scales the diagram to fit in it.
`\erd help` lists the options.

```sql
\erd file=northwind.png
\erd syntax=dot source file=northwind.dot
```

The tables, the columns, the keys and the foreign keys come from dbmeta, so
`\erd` works on a database that dbmeta has a model for.

##### Enabling/Disabling Terminal Graphics

Terminal graphics can be forced enabled or disabled by setting the
`USQL_TERM_GRAPHICS` or the `TERM_GRAPHICS` environment variable:

```sh
# disable
$ USQL_TERM_GRAPHICS=none usql

# force iterm graphics
$ TERM_GRAPHICS=iterm usql
```

| Name                                       | Default                                        | Values                                  |
| ------------------------------------------ | ---------------------------------------------- | --------------------------------------- |
| `USQL_TERM_GRAPHICS`, `TERM_GRAPHICS`      | found out at a terminal, and `none` otherwise  | empty, `kitty`, `iterm`, `sixel`, `none` |
| the setting `usql.term_graphics`           | the value of the variables                      | the same                                 |

`USQL_TERM_GRAPHICS` wins over `TERM_GRAPHICS`. An empty value finds out what
the terminal draws. Outside a terminal, only the command line can turn the
graphics on, as in `-O usql.term_graphics=kitty`.

##### Terminals with Graphics Support

The following terminals have been tested with `usql`:

- [WezTerm][wezterm] is a cross-platform terminal for Windows, macOS, Linux, and
  many other platforms that supports [iTerm][iterm-graphics] graphics

- [iTerm2][iterm2] is a macOS terminal that supports [iTerm][iterm-graphics]
  graphics

- [kitty][kitty] is a terminal for Linux, macOS, and various BSDs that supports
  [Kitty][kitty-graphics] graphics

- [foot][foot] is a Wayland terminal for Linux (and other Wayland hosts) that
  supports [Sixel][sixel-graphics] graphics

Additional terminals that support [Sixel][sixel-graphics] graphics are
catalogued on the [Are We Sixel Yet?][arewesixelyet] website.

#### Startup Script

`usql` runs the file `init.sql` in [its configuration directory][config] at
startup, as `psql` runs `~/.psqlrc`. It runs after `usql` opens the connection
named on the command line, and before any `-c` / `--command` or `-f` / `--file`
flag and before the first prompt:

1. `$XDG_CONFIG_HOME/usql/init.sql` on Linux and other Unix systems, which is
   `$HOME/.config/usql/init.sql` when `XDG_CONFIG_HOME` is not set.
2. `$HOME/Library/Application Support/usql/init.sql` on macOS.
3. `%AppData%\usql\init.sql` on Windows.

The `USQLRC` environment variable names another file. `usql` reads the file as
it reads a file passed with `-f` / `--file`, so it can hold any meta command
and any SQL statement. A statement runs on the connection named on the command
line, and fails with `error: not connected` when there is none. `usql` writes
the error of a failed statement and goes on, unless `on_error_stop` is on.
The file is commonly used to set [variables][variables] and settings:

```sh
$ cat $HOME/.config/usql/init.sql
\echo WELCOME TO THE JUNGLE `date`
\config editor.style paraiso-dark

-- set a color prompt (the default prompt is "%S%N%m%/%R%# ")
\uset prompt1 "\033[32m%S%m%/%R%#\033[0m"
$ usql
WELCOME TO THE JUNGLE Thu Jun 14 02:36:53 WIB 2018
Type "help" for help.

(not connected)=> \config editor.style
editor.style "paraiso-dark"
(not connected)=>
```

See [`_samples/init.sql`](_samples/init.sql) for a sample.

Pass `-X` or `--no-init` on the command-line to skip the file:

```sh
$ usql --no-init pg://
```

`usql` no longer reads `$HOME/.usqlrc`, the `init:` script of `config.yaml` or
the `$HOME/.usqlpass` password file. Move the script to `init.sql`, and
[define named connections][connection-vars] in [the `config.yaml`
file][config] in place of the password file.

#### History

At a terminal, `usql` keeps the history of what was typed in the file
`history` in its state directory:

1. `$XDG_STATE_HOME/usql/history` on Linux and other Unix systems, which is
   `$HOME/.local/state/usql/history` when `XDG_STATE_HOME` is not set.
2. `$HOME/Library/Application Support/usql/history` on macOS.
3. `%LocalAppData%\usql\history` on Windows.

The `USQL_HISTORY` environment variable names another file. `usql` prints a
warning at startup when it cannot read the file, and then does not save the
history. It does not read `$HOME/.usql_history`.

The section `history` of [`config.yaml`][config] sets the history, with the
meanings of the history variables of bash. The shell [hail][hail] reads the
same keys. `\config` changes them in a session, and a new `history.file` reads
that file:

| Key                 | Default                          | Description                                                                           |
| ------------------- | -------------------------------- | ------------------------------------------------------------------------------------- |
| `history.file`      | `history` in the state directory | the history file, as `HISTFILE`. `USQL_HISTORY` wins over it                          |
| `history.size`      | `500`                            | the lines that the history holds, as `HISTSIZE`. A negative number holds all of them  |
| `history.file_size` | the size of the history          | the lines that the history file holds, as `HISTFILESIZE`                              |
| `history.control`   |                                  | a list of `ignorespace`, `ignoredups`, `ignoreboth` and `erasedups`, as `HISTCONTROL` |
| `history.ignore`    |                                  | a list of patterns, as `HISTIGNORE`. A line that one matches stays out of the history |
| `history.extglob`   | `false`                          | reads the forms of extglob in `history.ignore`, such as `@(a\|b)`                     |

With no `history.control`, every line goes into the history, as in bash with
`HISTCONTROL` unset. `psql`'s variables `HISTFILE`, `HISTSIZE` and
`HISTCONTROL` are plain variables in `usql`, and do not set the history:

```yaml
history:
  size: 10000
  control: [ignoreboth, erasedups]
  ignore: ['\\q', '\\x']
```

## Additional Notes

The following are additional notes and miscellania related to `usql`:

### Release Builds

[Release builds][releases] include every driver except the opt-in drivers,
and are built with
additional [SQLite3 build tags (see: `build.sh`)](build.sh). The 32 bit arm
build leaves out ChaiSQL and DuckDB.

### ODBC FAQ

#### Why does the SQLite ODBC driver crash on Linux?

On Linux, the first query through the SQLite ODBC driver crashes `usql` in a
build that links both the `sqlite3` driver and DuckDB, as a build with every
driver does. The DuckDB bindings export the `sqlite3_*` functions of the SQLite
that the `sqlite3` driver carries. The SQLite ODBC driver then gets some of its
`sqlite3_*` functions from `usql` and some from the system SQLite, and the two
copies do not match. The [odbc project explains it in full][odbc-crash].

If you need the SQLite ODBC driver, build with the tag `libsqlite3`. The
`sqlite3` driver then uses the SQLite of the system, and exports no `sqlite3_*`
function. Add the tag to a build with every driver, or build with only the
ODBC driver:

```sh
# every driver, with the SQLite of the system
$ go install -tags libsqlite3 github.com/xo/usql@main

# only the ODBC driver
$ go install -tags 'no_drivers odbc libsqlite3' github.com/xo/usql@main
```

The other ODBC drivers work without the tag. The PostgreSQL Unicode driver was
checked against PostgreSQL 18.

[odbc-crash]: https://github.com/xo/odbc#why-does-my-program-crash-when-it-links-go-sqlite3-and-duckdb

### Couchbase FAQ

#### Why does a transaction fail to commit with error 17007?

The server could not meet the durability that the transaction asked for. By
default a transaction asks for `majority`, which a single-node server cannot
meet. `usql` does not change the durability unless you ask it to. Set
`durability_level=none` in the URL for a single-node server, such as a local
development server:

```sh
$ usql "couchbase://user:pass@localhost/?durability_level=none"
```

The other values are `majority`, `majorityAndPersistActive` and
`persistToMajority`.

#### Why does a transaction stay open longer than the server's default?

The server ends a transaction after 15 seconds by default, which is too short
for a person typing into one. `usql` sets `txtimeout=30m` when the URL does not
set `txtimeout`. Set it in the URL to choose another value:

```sh
$ usql "couchbase://user:pass@localhost/?txtimeout=2m"
```

## Contributing

`usql` is currently a WIP, and is aiming towards a 1.0 release soon. Report a
bug, ask a question, or propose a feature in [GitHub
Discussions][discussions]. The repository takes no issues and no pull
requests. For [technical details, see CONTRIBUTING.md](CONTRIBUTING.md).

<br/>

<div align="center">
  <a href="https://github.com/xo/usql" title="A command line client for many databases, this project">usql</a> |
  <a href="https://github.com/xo/dburl" title="Database connection URLs">dburl</a> |
  <a href="https://github.com/xo/dbmeta" title="Database metadata">dbmeta</a> |
  <a href="https://github.com/xo/dbimp" title="Database drivers in pure Go">dbimp</a> |
  <a href="https://github.com/xo/cassandra" title="A database/sql driver for Cassandra">cassandra</a> |
  <a href="https://github.com/xo/dbtpl" title="Go code generated from a database">dbtpl</a> |
  <a href="https://github.com/xo/tblfmt" title="Tables of database results">tblfmt</a> |
  <a href="https://github.com/xo/rline" title="The line editor of usql">rline</a> |
  <a href="https://github.com/xo/transit" title="tree-sitter in pure Go">transit</a>
</div>

[dburl]: https://github.com/xo/dburl
[dburl-schemes]: https://github.com/xo/dburl#protocol-schemes-and-aliases
[go-time]: https://pkg.go.dev/time#pkg-constants
[go-sql]: https://pkg.go.dev/database/sql
[homebrew]: https://brew.sh/
[xo-tap]: https://github.com/xo/homebrew-xo
[discussions]: https://github.com/xo/usql/discussions
[aur]: https://aur.archlinux.org/packages/usql
[aur-bin]: https://aur.archlinux.org/packages/usql-bin
[yay]: https://github.com/Jguer/yay
[arch-makepkg]: https://wiki.archlinux.org/title/makepkg
[backticks]: #backticks "Backticks"
[config]: #configuration "Configuration"
[commands]: #backslash-commands "Backslash Commands"
[zuzu]: https://github.com/xo/zuzu "zuzu"
[vega-lite]: https://vega.github.io/vega-lite/ "Vega-Lite"
[completion]: #context-completion "Context Completion"
[connecting]: #connecting-to-databases "Connecting to Databases"
[contributing]: #contributing "Contributing"
[copying]: #copying-between-databases "Copying Between Databases"
[dumping]: #dumping-a-database "Dumping a Database"
[highlighting]: #syntax-highlighting "Syntax Highlighting"
[transit]: https://github.com/xo/transit "transit"
[dbmeta]: https://github.com/xo/dbmeta "dbmeta"
[styles]: https://github.com/xo/transit/tree/master/styles/chroma "Styles of transit"
[termgraphics]: #terminal-graphics "Terminal Graphics"
[timefmt]: #time-formatting "Time Formatting"
[init]: #startup-script "Startup Script"
[whatwg-encoding]: https://encoding.spec.whatwg.org/#names-and-labels "WHATWG Encoding Standard: names and labels"
[history]: #history "History"
[variables]: #variables "Variables"
[settings]: #settings "Settings"
[runtime-vars]: #runtime-variables "Runtime Variables"
[connection-vars]: #connection-variables "Connection Variables"
[print-vars]: #display-formatting-print-variables "Display Formatting (Print) Variables"
[kitty-graphics]: https://sw.kovidgoyal.net/kitty/graphics-protocol.html
[iterm-graphics]: https://iterm2.com/documentation-images.html
[sixel-graphics]: https://saitoha.github.io/libsixel/
[rasterm]: https://github.com/kenshaw/rasterm
[wezterm]: https://wezfurlong.org/wezterm/
[iterm2]: https://iterm2.com
[foot]: https://codeberg.org/dnkl/foot
[kitty]: https://sw.kovidgoyal.net/kitty/
[arewesixelyet]: https://www.arewesixelyet.com
[chart-command]: #charts-and-graphs "Charts and Graphs"
[yaml]: https://yaml.org
[rline]: https://github.com/xo/rline
[hail]: https://github.com/xo/hail
[line-editing]: #line-editing "Line editing"
