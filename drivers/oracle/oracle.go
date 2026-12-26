// Package oracle defines and registers usql's Oracle Database driver.
//
// See: https://github.com/xo/oracle
package oracle

import (
	"context"

	"github.com/xo/oracle" // DRIVER
	"github.com/xo/usql/drivers"
)

func init() {
	drivers.Register("oracle", drivers.Driver{
		Messages: messages,
	})
}

// messages reads the lines that a PL/SQL block wrote with DBMS_OUTPUT. Oracle
// holds them in the session, and only for a session that enabled them. Each of
// the two takes a round trip, so no other statement pays for them. A user can
// lack the right to run DBMS_OUTPUT, and then there is nothing to read.
func messages(ctx context.Context, conn drivers.DB, typ string) (context.Context, func() []string) {
	switch typ {
	case "BEGIN", "DECLARE", "CALL":
	default:
		return ctx, nil
	}
	if err := oracle.EnableOutput(ctx, conn, 0); err != nil {
		return ctx, nil
	}
	return ctx, func() []string {
		lines, err := oracle.ReadOutput(ctx, conn)
		if err != nil {
			return nil
		}
		return lines
	}
}
