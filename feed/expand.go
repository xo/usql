package feed

import (
	"errors"
	"fmt"
	"strings"
)

// Lookup returns the value of a variable, and false when it is not set.
type Lookup func(name string) (string, bool)

// Quote returns v as a string literal, for :'name', or as a quoted name, for
// :"name" when ident is set.
type Quote func(v string, ident bool) (string, error)

// Double is the Quote of usql when it is not connected. It puts v between
// single quotes, or between double quotes when ident is set, and doubles each
// such quote in v. psql refuses :'name' and :"name" when it is not connected.
func Double(v string, ident bool) (string, error) {
	q := "'"
	if ident {
		q = `"`
	}
	return q + strings.ReplaceAll(v, q, q+q) + q, nil
}

// Expand returns the text of a statement with each variable replaced by its
// value, as psql does:
//
//   - :name is the value.
//   - :'name' is the value as a string literal, as quote writes it.
//   - :"name" is the value as a quoted name, as quote writes it.
//   - :{?name} is TRUE when the variable is set and FALSE when it is not.
//
// A variable that is not set is left as it is written. A value is never
// read again as input, so a ';' or a quote in it ends nothing.
//
// When quote returns an error, the variable is left as it is written, and
// the error is returned with the text, as psql reports the error and sends
// the statement. The error joins one error for each such variable.
//
// The escapes \; and \: become ; and :, outside strings and comments.
func (it Item) Expand(lookup Lookup, quote Quote) (string, error) {
	var b strings.Builder
	var errs []error
	pos := 0
	for _, p := range it.Parts {
		b.WriteString(unescape(it.Text[pos:p.Start]))
		pos = p.End
		raw := it.Text[p.Start:p.End]
		if p.Kind != Variable {
			b.WriteString(raw)
			continue
		}
		v, ok := lookup(p.Name)
		switch {
		case p.Quote == '?':
			if ok {
				b.WriteString("TRUE")
			} else {
				b.WriteString("FALSE")
			}
		case !ok:
			b.WriteString(raw)
		case p.Quote == '\'' || p.Quote == '"':
			s, err := quote(v, p.Quote == '"')
			if err != nil {
				errs = append(errs, fmt.Errorf("variable %s: %w", raw, err))
				s = raw
			}
			b.WriteString(s)
		default:
			b.WriteString(v)
		}
	}
	b.WriteString(unescape(it.Text[pos:]))
	return b.String(), errors.Join(errs...)
}

// unescape turns \; and \: in SQL text into ; and :.
func unescape(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	return strings.NewReplacer(`\;`, `;`, `\:`, `:`).Replace(s)
}
