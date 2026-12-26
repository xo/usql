// Package sqlserver defines and registers usql's Microsoft SQL Server driver.
//
// See: https://github.com/microsoft/go-mssqldb
package sqlserver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"

	sqlserver "github.com/microsoft/go-mssqldb" // DRIVER
	"github.com/microsoft/go-mssqldb/msdsn"
	"github.com/xo/dburl"
	"github.com/xo/usql/drivers"

	// needed for azuresql authentication, named pipes, and shared memory transport protocols
	_ "github.com/microsoft/go-mssqldb/azuread"
	_ "github.com/microsoft/go-mssqldb/namedpipe"
	_ "github.com/microsoft/go-mssqldb/sharedmemory"
)

func init() {
	// the driver of azuresql uses this logger too
	sqlserver.SetContextLogger(messageLogger{})
	drivers.Register("sqlserver", drivers.Driver{
		Open: func(_ context.Context, u *dburl.URL, _, _ func() io.Writer) (func(string, string) (*sql.DB, error), error) {
			// go-mssqldb keeps the connector of azuresql to itself, so a URL
			// of azuresql shows the messages only with log=2
			if u.Driver != "sqlserver" {
				return sql.Open, nil
			}
			return func(_, dsn string) (*sql.DB, error) {
				config, err := msdsn.Parse(dsn)
				if err != nil {
					return nil, err
				}
				config.LogFlags |= msdsn.LogMessages
				return sql.OpenDB(sqlserver.NewConnectorConfig(config)), nil
			}, nil
		},
		Messages: func(ctx context.Context, _ drivers.DB, _ string) (context.Context, func() []string) {
			c := new(collector)
			return context.WithValue(ctx, collectorKey{}, c), c.read
		},
		ColumnTypes: func(col *sql.ColumnType) (interface{}, error) {
			switch col.DatabaseTypeName() {
			case "UNIQUEIDENTIFIER":
				if nullable, ok := col.Nullable(); ok && nullable {
					return new(sql.Null[uniqueIdentifier]), nil
				}
				return new(uniqueIdentifier), nil
			case "REAL":
				// go-mssqldb widens a real to a float64, which then prints
				// 4.9 as 4.900000095367432, and a float32 prints as sqlcmd does
				if nullable, ok := col.Nullable(); ok && nullable {
					return new(sql.Null[float32]), nil
				}
				return new(float32), nil
			}
			return new(interface{}), nil
		},
		Err: func(err error) (string, string) {
			var e sqlserver.Error
			if errors.As(err, &e) {
				return strconv.Itoa(int(e.Number)), e.Message
			}
			return "", err.Error()
		},
		// psql's layout, with the number of the error as the code. The level,
		// the state and the server go in DETAIL, the procedure and the line
		// in CONTEXT, and each other error of the batch in its own DETAIL.
		ErrVerbose: func(err error, _ string) string {
			var e sqlserver.Error
			if !errors.As(err, &e) {
				return ""
			}
			all := e.All
			if len(all) == 0 {
				all = []sqlserver.Error{e}
			}
			first := all[0]
			detail := fmt.Sprintf("level %d, state %d", first.Class, first.State)
			if first.ServerName != "" {
				detail += ", server " + first.ServerName
			}
			context := fmt.Sprintf("line %d", first.LineNo)
			if first.ProcName != "" {
				context = "procedure " + first.ProcName + ", " + context
			}
			fields := [][2]string{{"DETAIL", detail}, {"CONTEXT", context}}
			for _, m := range all[1:] {
				fields = append(fields, [2]string{"DETAIL", fmt.Sprintf("%d: %s", m.Number, m.Message)})
			}
			return drivers.Verbose(strconv.Itoa(int(first.Number)), first.Message, fields...)
		},
		IsPasswordErr: func(err error) bool {
			return strings.Contains(err.Error(), "Login failed for")
		},
	})
}

// messageLogger gives each message of the server, such as the text of PRINT,
// to the collector of the statement that it came from. go-mssqldb passes a
// message to its logger alone, with the context of the statement. The messages
// of a login have no collector, and are dropped.
type messageLogger struct{}

// Log satisfies the sqlserver.ContextLogger interface.
func (messageLogger) Log(ctx context.Context, category msdsn.Log, msg string) {
	if category != msdsn.LogMessages {
		return
	}
	if c, ok := ctx.Value(collectorKey{}).(*collector); ok {
		c.add(msg)
	}
}

// collectorKey is the key of the collector in the context of a statement.
type collectorKey struct{}

// collector holds the messages of one statement. go-mssqldb reads the answer of
// the server in a goroutine of its own.
type collector struct {
	mu   sync.Mutex
	msgs []string
}

// add adds a message.
func (c *collector) add(msg string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.msgs = append(c.msgs, msg)
}

// read returns the messages, and removes them.
func (c *collector) read() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	msgs := c.msgs
	c.msgs = nil
	return msgs
}

// uniqueIdentifier is a uniqueidentifier of SQL Server that prints as a uuid of
// PostgreSQL does, in lower case, so that a column of UUIDs prints the same on
// both. go-mssqldb's UniqueIdentifier reads the bytes in the order that SQL
// Server stores them, and prints in upper case, as SQL Server's tools do.
type uniqueIdentifier struct {
	sqlserver.UniqueIdentifier
}

// String satisfies the fmt.Stringer interface, which tblfmt prints.
func (u uniqueIdentifier) String() string {
	return strings.ToLower(u.UniqueIdentifier.String())
}
