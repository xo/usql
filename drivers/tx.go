package drivers

import (
	"github.com/xo/dburl"
)

// TxStatus is the state of the transaction of a connection, which the %x of
// the prompt shows as psql does.
type TxStatus int

// The states of a transaction.
const (
	// TxUnknown is a state that usql cannot read, as when there is no
	// connection.
	TxUnknown TxStatus = iota
	// TxIdle is no transaction.
	TxIdle
	// TxActive is a transaction.
	TxActive
	// TxFailed is a transaction in which a statement failed. Only a
	// rollback ends it.
	TxFailed
)

// String returns the state as the %x of psql's prompt shows it: ? when it is
// not known, nothing when there is no transaction, * in a transaction, and !
// in a transaction that failed.
func (s TxStatus) String() string {
	switch s {
	case TxIdle:
		return ""
	case TxActive:
		return "*"
	case TxFailed:
		return "!"
	}
	return "?"
}

// Transaction returns the state of the transaction of the session conn,
// which a statement such as BEGIN also starts. It is TxUnknown when the
// driver cannot read it.
func Transaction(u *dburl.URL, conn *Session) TxStatus {
	d, ok := drivers[u.SchemeName]
	if !ok || d.TxStatus == nil || conn == nil {
		return TxUnknown
	}
	status := TxUnknown
	if err := conn.Raw(func(driverConn any) error {
		status = d.TxStatus(driverConn)
		return nil
	}); err != nil {
		return TxUnknown
	}
	return status
}
