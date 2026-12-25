module github.com/xo/usql

go 1.27.4

// v0.22.0 is a tag with no release and no programs to download. Use v0.22.1.
retract v0.22.0

require (
	github.com/SAP/go-hdb v1.24.0
	github.com/VoltDB/voltdb-client-go v1.0.20
	github.com/apache/arrow-go/v18 v18.9.0
	github.com/chaisql/chai v0.18.0
	github.com/duckdb/duckdb-go/v2 v2.20001.0
	github.com/go-git/go-billy/v5 v5.9.2
	github.com/go-sql-driver/mysql v1.11.0
	github.com/goccy/go-yaml v1.19.2
	github.com/jackc/pgx/v5 v5.14.0
	github.com/jeandeaual/go-locale v0.0.0-20250612000132-0ef82f21eade
	github.com/kenshaw/colors v0.2.4
	github.com/kenshaw/rasterm v0.4.0
	github.com/lib/pq v1.12.3
	github.com/mattn/go-isatty v0.0.24
	github.com/mattn/go-runewidth v0.0.34
	github.com/mattn/go-sqlite3 v1.14.55
	github.com/microsoft/go-mssqldb v1.12.0
	github.com/mithrandie/csvq v1.18.1
	github.com/mithrandie/csvq-driver v1.7.0
	github.com/nakagami/firebirdsql v0.9.26
	github.com/vertica/vertica-sql-go v1.4.0
	github.com/xo/cassandra v0.3.1
	github.com/xo/dbfwd v0.4.0
	github.com/xo/dbimp v0.29.0
	github.com/xo/dbmeta v0.55.15
	github.com/xo/dburl v0.61.0
	github.com/xo/duckdbwasm v0.4.0
	github.com/xo/odbc v0.4.3
	github.com/xo/oracle v0.4.8
	github.com/xo/ox v0.10.4
	github.com/xo/rline v0.19.6
	github.com/xo/rline/config v0.3.1
	github.com/xo/sqlite3wasm v0.2.1
	github.com/xo/tblfmt v0.26.1
	github.com/xo/transit v0.14.1
	github.com/xo/transit/grammars/clickhouse v0.14.1
	github.com/xo/transit/grammars/cql v0.14.1
	github.com/xo/transit/grammars/duckdb v0.14.1
	github.com/xo/transit/grammars/mysql v0.14.1
	github.com/xo/transit/grammars/neo4j v0.14.1
	github.com/xo/transit/grammars/oracle v0.14.1
	github.com/xo/transit/grammars/postgres v0.14.1
	github.com/xo/transit/grammars/sql v0.14.1
	github.com/xo/transit/grammars/sqlite3 v0.14.1
	github.com/xo/transit/grammars/sqlserver v0.14.1
	github.com/xo/transit/grammars/surrealdb v0.14.1
	github.com/xo/transit/grammars/trino v0.14.1
	github.com/xo/transit/grammars/usql v0.14.1
	github.com/xo/transit/grammars/ydb v0.14.1
	github.com/xo/transit/styles v0.14.1
	github.com/xo/zuzu v0.14.5
	github.com/ydb-platform/ydb-go-sdk/v3 v3.161.0
	github.com/yookoala/realpath v1.0.0
	golang.org/x/text v0.45.0
	modernc.org/sqlite v1.64.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azcore v1.24.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azidentity v1.15.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/internal v1.13.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/azkeys v1.6.0 // indirect
	github.com/AzureAD/microsoft-authentication-library-for-go v1.10.1 // indirect
	github.com/DataDog/zstd v1.5.7 // indirect
	github.com/RaduBerinde/axisds v0.1.0 // indirect
	github.com/RaduBerinde/btreemap v0.0.0-20260105202824-d3184786f603 // indirect
	github.com/aclements/go-perfevent v0.0.0-20240703205258-f34bb3e1a4e4 // indirect
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/apache/cassandra-gocql-driver/v2 v2.2.0 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/buger/jsonparser v1.7.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/cockroachdb/apd/v3 v3.2.3 // indirect
	github.com/cockroachdb/crlib v0.0.0-20261124235842-79757bfad8dc // indirect
	github.com/cockroachdb/datadriven v1.0.3 // indirect
	github.com/cockroachdb/errors v1.14.0 // indirect
	github.com/cockroachdb/logtags v0.0.0-20241215232642-bb51bb14a506 // indirect
	github.com/cockroachdb/metamorphic v0.0.0-20231120015718-884f2746775a // indirect
	github.com/cockroachdb/pebble/v2 v2.1.7 // indirect
	github.com/cockroachdb/redact v1.1.8 // indirect
	github.com/cockroachdb/swiss v0.0.0-20260820225851-333444432258 // indirect
	github.com/cockroachdb/tokenbucket v0.0.0-20250429170803-42689b6311bb // indirect
	github.com/cyphar/filepath-securejoin v0.7.0 // indirect
	github.com/dromara/carbon/v2 v2.7.2 // indirect
	github.com/duckdb/duckdb-go-bindings v0.20001.0 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/elastic/go-sysinfo v1.16.0 // indirect
	github.com/elastic/go-windows v1.0.2 // indirect
	github.com/getsentry/sentry-go v0.50.1 // indirect
	github.com/go-errors/errors v1.5.1 // indirect
	github.com/go-viper/mapstructure/v2 v2.6.0 // indirect
	github.com/goccy/go-json v0.12.0 // indirect
	github.com/gogo/protobuf v1.3.2 // indirect
	github.com/golang-jwt/jwt/v4 v4.5.2 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/golang-sql/civil v0.0.0-20220223132316-b832511892a9 // indirect
	github.com/golang-sql/sqlexp v0.1.0 // indirect
	github.com/golang/snappy v1.0.0 // indirect
	github.com/google/flatbuffers v26.12.11+incompatible // indirect
	github.com/google/pprof v0.0.0-20261202234627-4b15199a2382 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/jonboulle/clockwork v0.5.0 // indirect
	github.com/kardianos/osext v0.0.0-20190222173326-2bc1f35cddc0 // indirect
	github.com/klauspost/compress v1.21.0 // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/kylelemons/godebug v1.1.0 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-sixel v0.0.14 // indirect
	github.com/minio/minlz v1.3.3 // indirect
	github.com/mitchellh/go-homedir v1.1.0 // indirect
	github.com/mithrandie/go-file/v2 v2.1.0 // indirect
	github.com/mithrandie/go-text v1.6.0 // indirect
	github.com/mithrandie/ternary v1.1.1 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/nakagami/chacha20 v0.1.0 // indirect
	github.com/ncruces/go-strftime v1.2.2 // indirect
	github.com/onsi/gomega v1.44.0 // indirect
	github.com/pandatix/go-abnf v0.5.5 // indirect
	github.com/pierrec/lz4/v4 v4.2.0 // indirect
	github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/prometheus/client_golang v1.25.0 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/common v0.74.0 // indirect
	github.com/prometheus/procfs v0.23.0 // indirect
	github.com/rekby/fixenv v0.7.1 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/rs/zerolog v1.35.1 // indirect
	github.com/shopspring/decimal v1.6.0 // indirect
	github.com/soniakeys/quant v1.0.0 // indirect
	github.com/spaolacci/murmur3 v1.1.0 // indirect
	github.com/stretchr/objx v0.8.0 // indirect
	github.com/tetratelabs/wazero v1.12.0 // indirect
	github.com/xo/hail/pattern v0.1.0 // indirect
	github.com/xo/inputrc v0.11.6 // indirect
	github.com/xo/okage v0.27.1 // indirect
	github.com/xo/terminfo v1.3.1 // indirect
	github.com/ydb-platform/ydb-go-genproto v0.0.0-20261203151458-31e18c080d07 // indirect
	github.com/zeebo/xxh3 v1.2.1 // indirect
	gitlab.com/nyarla/go-crypt v0.0.0-20160106005555-d9a5dc2b789b // indirect
	go.duckdb.org/libduckdb/darwin-amd64 v0.20001.0 // indirect
	go.duckdb.org/libduckdb/darwin-arm64 v0.20001.0 // indirect
	go.duckdb.org/libduckdb/linux-amd64 v0.20001.0 // indirect
	go.duckdb.org/libduckdb/linux-arm64 v0.20001.0 // indirect
	go.duckdb.org/libduckdb/windows-amd64 v0.20001.0 // indirect
	go.uber.org/mock v0.6.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.28.0 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/exp v0.0.0-20261221221335-b60be12c2001 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261221170044-6871568f69e5 // indirect
	google.golang.org/grpc v1.86.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/inf.v0 v0.9.1 // indirect
	howett.net/plist v1.0.1 // indirect
	modernc.org/gc/v3 v3.2.1 // indirect
	modernc.org/libc v1.83.5 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.13.2 // indirect
)
