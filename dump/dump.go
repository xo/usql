// Package dump writes the schema and the rows of a database as a usql script,
// which usql runs with -f to make the database again. It also writes the
// schema alone as dbmeta's snapshot, in JSON or YAML, to compare two schemas.
//
// dbmeta's dump package reads the schema and builds every statement. This
// package runs the queries that read the rows, and writes the script. It
// holds no knowledge of a database. See W77 and dbmeta's D274.
package dump

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/xo/dbimp"
	"github.com/xo/dbmeta"
	dbdump "github.com/xo/dbmeta/dump"
	"github.com/xo/dburl"
	"github.com/xo/usql/feed"
)

// The formats of a dump. FormatSQL is a usql script with the schema and the
// rows. FormatJSON and FormatYAML are dbmeta's snapshot of the schema, which
// holds no rows. The YAML is the JSON of dbmeta with the same names, so the
// two hold the same keys for the same schema.
const (
	FormatSQL  = "sql"
	FormatJSON = "json"
	FormatYAML = "yaml"
)

// Formats are the formats of a dump, with the default first.
var Formats = []string{FormatSQL, FormatJSON, FormatYAML}

// Options says what a dump writes.
type Options struct {
	// Format is one of [Formats]. The empty string is FormatSQL.
	Format string
	// Target is the dialect that the script is written for, as a scheme or
	// an alias of dburl, such as duckdb or pg. It is empty for the dialect of
	// the source.
	Target string
	// SchemaOnly writes the schema and no rows. DataOnly writes the rows and
	// no schema.
	SchemaOnly bool
	DataOnly   bool
	// Schemas and Tables are the patterns of the names to dump, and
	// ExcludeSchemas and ExcludeTables the patterns of the names to leave
	// out. A pattern is a pattern of SQL LIKE. A table pattern with a dot,
	// such as app.%, matches the schema and the table together. With Tables,
	// the script makes no schema, so the schema must exist where it runs.
	Schemas        []string
	ExcludeSchemas []string
	Tables         []string
	ExcludeTables  []string
	// Lossy allows a column type in the target that holds less than the
	// source type. Text allows the string type of the target for a type that
	// the target does not have. A dump fails on such a column when it is not
	// allowed.
	Lossy bool
	Text  bool
	// RestrictKey is the key of the \restrict line of the script. It is
	// random when it is empty.
	RestrictKey string
	// Version is the version of usql, for the header of the script.
	Version string
}

// Error is an error of a dump.
type Error string

// Error satisfies the error interface.
func (err Error) Error() string {
	return string(err)
}

// Error values.
const (
	// ErrSchemaAndDataOnly is the error for both --schema-only and
	// --data-only.
	ErrSchemaAndDataOnly Error = "schema-only and data-only cannot be used together"
	// ErrUnknownTarget is the error for a target that names no dialect.
	ErrUnknownTarget Error = "unknown target"
	// ErrCheckFailed is the error for a check that found a fault.
	ErrCheckFailed Error = "check failed"
	// ErrNotBoolean is the error for a switch that is given a value that is
	// not a Boolean.
	ErrNotBoolean Error = "not a Boolean"
	// ErrUnknownFormat is the error for a format that is not one of
	// [Formats].
	ErrUnknownFormat Error = "unknown format"
	// ErrNotForSnapshot is the error for an option that the formats json and
	// yaml cannot use.
	ErrNotForSnapshot Error = "cannot be used with format json or yaml"
	// ErrNoTransactions is the error of [Begin] for a database that has no
	// transactions.
	ErrNoTransactions Error = "the database has no transactions"
)

// CheckFormat returns the format that name names, in lower case. The empty
// name is FormatSQL.
func CheckFormat(name string) (string, error) {
	if name == "" {
		return FormatSQL, nil
	}
	if f := strings.ToLower(name); slices.Contains(Formats, f) {
		return f, nil
	}
	return "", fmt.Errorf("%w: %s (use %s)", ErrUnknownFormat, name, list(Formats, "or"))
}

// snapshot reports whether the format is the snapshot of the schema, json or
// yaml.
func (o Options) snapshot() bool {
	return o.Format == FormatJSON || o.Format == FormatYAML
}

// check returns an error for options that cannot be used together. The
// snapshot of json and yaml is the schema of the source, with no rows, so it
// takes no option for the rows, for a target or for a script.
func (o Options) check() error {
	if o.SchemaOnly && o.DataOnly {
		return ErrSchemaAndDataOnly
	}
	if !o.snapshot() {
		return nil
	}
	for _, c := range []struct {
		set    bool
		name   string
		reason string
	}{
		{o.DataOnly, "data-only", "the snapshot holds no rows"},
		{o.Target != "", "target", "the snapshot is the schema of the source"},
		{o.Lossy, "allow-lossy", "the snapshot is the schema of the source"},
		{o.Text, "allow-text", "the snapshot is the schema of the source"},
		{o.RestrictKey != "", "restrict-key", "the snapshot is not a script"},
	} {
		if c.set {
			return fmt.Errorf("%s %w: %s", c.name, ErrNotForSnapshot, c.reason)
		}
	}
	return nil
}

// Plan reports what a dump with the options does with each column, before
// anything is written. A column whose type in the target is not exact has a
// note, and so does an object that is written as the text of the source.
type Plan struct {
	Source, Target dbmeta.Dialect
	dbdump.Plan
}

// Dumper writes one dump. It holds the snapshot of the schema, which it reads
// once, inside the transaction that reads the rows.
type Dumper struct {
	q      dbmeta.Queryer
	snap   *dbdump.Snapshot
	target dbmeta.Dialect
	policy dbdump.Policy
	opts   Options

	// parser reads each statement of the schema with the grammar of the
	// target, so that a ';' that would end it early is escaped. It is nil for
	// a target with no grammar.
	parser *feed.Parser

	// session is whether the statements that set the session of the source
	// ran.
	session bool
}

// New reads the schema of the database into a snapshot, and makes the plan of
// the dump. q is where the queries run. It must be a transaction that sees one
// state of the database, as Begin opens one, so that the schema and the rows
// agree.
//
// New fails when the dialect cannot be dumped, or cannot be written, and says
// why. It fails with a *dbdump.PlanError, which names every column at once,
// when a column has no type in the target that the options allow.
//
// For the formats json and yaml, New reads the snapshot only. It makes no
// plan, because the snapshot does not depend on a target.
func New(ctx context.Context, m *dbmeta.Meta, q dbmeta.Queryer, opts Options) (*Dumper, error) {
	var err error
	if opts.Format, err = CheckFormat(opts.Format); err != nil {
		return nil, err
	}
	if err := opts.check(); err != nil {
		return nil, err
	}
	source := m.Dialect()
	target := source
	if opts.Target != "" {
		if target, err = Dialect(opts.Target); err != nil {
			return nil, err
		}
	}
	if c := dbdump.Support(source); !c.Source {
		return nil, fmt.Errorf("%s cannot be dumped, and %s can: %w", source, supported(func(c dbdump.Capability) bool { return c.Source }), c.SourceWhy)
	}
	if c := dbdump.Support(target); !c.Target && !opts.snapshot() {
		return nil, fmt.Errorf("a dump cannot be written for %s, and can be for %s: %w", target, supported(func(c dbdump.Capability) bool { return c.Target }), c.TargetWhy)
	}
	snap, err := dbdump.Read(ctx, m, q, dbdump.Filter{
		Schemas:        opts.Schemas,
		Tables:         opts.Tables,
		ExcludeSchemas: opts.ExcludeSchemas,
		ExcludeTables:  opts.ExcludeTables,
	})
	if err != nil {
		return nil, fmt.Errorf("reading the schema: %w", err)
	}
	d := &Dumper{
		q:      q,
		snap:   snap,
		target: target,
		policy: dbdump.Policy{Default: dbdump.Allow{Lossy: opts.Lossy, Text: opts.Text}},
		opts:   opts,
	}
	if opts.snapshot() {
		return d, nil
	}
	if lang, ok := feed.DialectLanguage(target); ok {
		if d.parser, err = feed.NewParser(lang); err != nil {
			return nil, err
		}
	}
	if _, err := d.Plan(); err != nil {
		return nil, err
	}
	return d, nil
}

// Dialect returns the dialect that a scheme or an alias of dburl names, such
// as duckdb, pg or sqlite. A build links the dbmeta model of a dialect only
// with a driver for it, so a scheme whose model the build does not have is an
// unknown target too, and the error says so.
func Dialect(name string) (dbmeta.Dialect, error) {
	scheme, _ := dburl.SchemeNameAndAliases(strings.ToLower(strings.TrimSuffix(name, ":")))
	for _, s := range dburl.BaseSchemes() {
		if s.Name != scheme || scheme == "" {
			continue
		}
		d := dbmeta.Dialect(s.Dialect)
		if d == "" {
			d = dbmeta.Dialect(s.Name)
		}
		if _, ok := d.Info(); ok {
			return d, nil
		}
		return "", fmt.Errorf("%w: %s: this build of usql has no dbmeta model of %s", ErrUnknownTarget, name, d)
	}
	return "", fmt.Errorf("%w: %s", ErrUnknownTarget, name)
}

// Plan returns what the dump does with each column.
func (d *Dumper) Plan() (Plan, error) {
	p, err := dbdump.MakePlan(d.snap, d.target, d.policy)
	if err != nil {
		return Plan{}, err
	}
	return Plan{Source: dbmeta.Dialect(d.snap.Dialect), Target: d.target, Plan: p}, nil
}

// Warnings returns a line for each column whose type in the target is not
// exact, each object that is written as the text of the source, each
// collation that is left out, each object that the reader skipped, each object
// that the script does not write, and each table or materialized view that it
// writes without a part of it. The lines are what a user needs to know before
// they load the script. The script also names each object that it does not
// write, in a comment.
//
// For the formats json and yaml, the lines name only the objects that the
// reader skipped, because no script is written.
func (d *Dumper) Warnings() []string {
	if d.opts.snapshot() {
		return d.skipped(nil)
	}
	var lines []string
	p, err := d.Plan()
	if err != nil {
		return nil
	}
	for _, c := range p.Columns {
		if c.Level != dbdump.Exact {
			lines = append(lines, fmt.Sprintf("column %s: %s is written as %s (%s): %s", c.Name, typeText(c.Source), c.SQL, c.Level, c.Note))
		}
	}
	for _, o := range p.Untranslated {
		lines = append(lines, fmt.Sprintf("%s %s: the %s statement is not translated, and the script holds it as a comment", o.Kind, o.Name, p.Source))
	}
	for _, c := range p.DroppedCollations {
		lines = append(lines, fmt.Sprintf("column %s: the collation is left out, which can change how values compare and sort", c))
	}
	lines = d.skipped(lines)
	for st, err := range dbdump.Script(d.snap, d.target, d.policy) {
		if err != nil {
			break
		}
		if d.skip(st) || st.Note == "" {
			continue
		}
		switch {
		// an object that dbmeta cannot write has no SQL, and the note says why
		case st.SQL == "":
			lines = append(lines, fmt.Sprintf("%s %s is not dumped: %s", st.Kind, st.Name, st.Note))
		// a table or a materialized view that is written without a part of it
		// that the target cannot hold, such as its partitions or its history
		case st.Kind == "table", st.Kind == "materialized view":
			lines = append(lines, fmt.Sprintf("%s %s: %s", st.Kind, st.Name, st.Note))
		}
	}
	return lines
}

// skipped adds a line to lines for each object that the reader skipped.
func (d *Dumper) skipped(lines []string) []string {
	for _, s := range d.snap.Skipped {
		name := s.Name
		if s.Schema != "" {
			name = s.Schema + "." + s.Name
		}
		lines = append(lines, fmt.Sprintf("%s %s is not dumped: %s", s.Kind, name, s.Reason))
	}
	return lines
}

// typeText returns the text of a type, as the source wrote it when it did.
func typeText(t dbdump.Type) string {
	if t.Raw != "" {
		return t.Raw
	}
	return string(t.Kind)
}

// Write writes the script to w: the header, the statements of the schema
// before the rows, the rows of each table, and the statements after the rows.
// It reads the rows with q, a table at a time and a row at a time, so a dump
// holds one batch of rows in memory.
//
// For the formats json and yaml, Write writes the snapshot instead, and reads
// no rows.
func (d *Dumper) Write(ctx context.Context, w io.Writer) error {
	if d.opts.snapshot() {
		return d.writeSnapshot(w)
	}
	key := d.opts.RestrictKey
	if key == "" {
		key = randomKey()
	}
	var stmts []dbdump.Statement
	for st, err := range dbdump.Script(d.snap, d.target, d.policy) {
		if err != nil {
			return err
		}
		stmts = append(stmts, st)
	}
	bw := &errWriter{w: w}
	d.header(bw, key)
	rowsDone := false
	for _, st := range stmts {
		if st.Stage == dbdump.Post && !rowsDone {
			if err := d.rows(ctx, bw, stmts); err != nil {
				return err
			}
			rowsDone = true
		}
		if d.skip(st) {
			continue
		}
		d.statement(bw, st)
		if bw.err != nil {
			return bw.err
		}
	}
	if !rowsDone {
		if err := d.rows(ctx, bw, stmts); err != nil {
			return err
		}
	}
	fmt.Fprintf(bw, "\n\\unrestrict %s\n", key)
	return bw.err
}

// writeSnapshot writes the snapshot of the schema to w as dbmeta writes it in
// JSON. YAML is that JSON converted, with the keys in the same order, so a
// YAML file has the names and the order of the JSON file.
func (d *Dumper) writeSnapshot(w io.Writer) error {
	b, err := d.snap.JSON()
	if err != nil {
		return err
	}
	if d.opts.Format == FormatYAML {
		if b, err = yaml.JSONToYAML(b); err != nil {
			return fmt.Errorf("writing the snapshot as yaml: %w", err)
		}
	}
	_, err = w.Write(b)
	return err
}

// header writes what the script says about itself, and the lines that make
// usql stop at the first error and refuse a backslash command in the rest of
// the script, as pg_dump's \restrict does.
func (d *Dumper) header(w io.Writer, key string) {
	fmt.Fprintln(w, "--")
	fmt.Fprintln(w, "-- usql dump")
	fmt.Fprintln(w, "--")
	if d.opts.Version != "" {
		fmt.Fprintf(w, "-- Dumped by usql %s\n", d.opts.Version)
	}
	fmt.Fprintf(w, "-- Source dialect: %s\n", d.snap.Dialect)
	if d.snap.Server != "" {
		fmt.Fprintf(w, "-- Source version: %s\n", oneLine(d.snap.Server))
	}
	fmt.Fprintf(w, "-- Target dialect: %s\n", d.target)
	switch {
	case d.opts.SchemaOnly:
		fmt.Fprintln(w, "-- Contents: schema only")
	case d.opts.DataOnly:
		fmt.Fprintln(w, "-- Contents: data only")
	}
	fmt.Fprintln(w, "--")
	fmt.Fprintln(w)
	fmt.Fprintln(w, `\uset on_error_stop on`)
	fmt.Fprintf(w, "\\restrict %s\n", key)
}

// skip reports whether the options leave a statement out. The statements
// about the rows are those of the Data stage, the settings after the rows
// that undo the settings before them, the checks of the rows, and the next
// values of the sequences. The settings at the start of the script, before
// the schema, are kept with either option, as pg_dump keeps them, because
// both the schema and the rows can need them. The rest is the schema, which
// holds the settings of a schema, a routine and the schema in use.
//
// A dump of the tables that a pattern names makes no schema, as with pg_dump.
// The snapshot has every schema of the database, and a script that makes one
// that exists stops there.
func (d *Dumper) skip(st dbdump.Statement) bool {
	if st.Kind == "schema" && len(d.opts.Tables) != 0 {
		return true
	}
	data := st.Stage == dbdump.Data
	switch {
	case st.Kind == "setting" && st.Name == "" && st.Stage == dbdump.Pre:
		return false
	case st.Kind == "setting" && st.Name == "" && st.Stage == dbdump.Post,
		st.Kind == "check", st.Kind == "sequence value":
		data = true
	}
	switch {
	case d.opts.SchemaOnly:
		return data
	case d.opts.DataOnly:
		return !data
	}
	return false
}

// statement writes one statement, with a comment that names it. A statement
// in the dialect of the source for another dialect is written as a comment,
// because it was not translated and would stop the script.
//
// usql ends a statement at the first ';' that is not escaped. The body of a
// routine can hold statements with no BEGIN and END around them, as a T-SQL
// procedure can, so each ';' that would end the statement early is written as
// '\;'. The rows need no such escape, because a ';' in a value is in a string.
func (d *Dumper) statement(w *errWriter, st dbdump.Statement) {
	fmt.Fprintln(w)
	name := st.Name
	if name == "" {
		name = "-"
	}
	fmt.Fprintf(w, "-- Name: %s; Type: %s; Stage: %s\n", name, st.Kind, st.Stage)
	if st.Note != "" {
		fmt.Fprintf(w, "-- Note: %s\n", oneLine(st.Note))
	}
	switch {
	case st.SQL == "":
	case st.Untranslated:
		fmt.Fprintf(w, "-- Not translated from %s:\n", d.snap.Dialect)
		for line := range strings.SplitSeq(st.SQL, "\n") {
			fmt.Fprintf(w, "-- %s\n", line)
		}
	default:
		s := terminate(st.SQL)
		if d.parser != nil {
			var err error
			if s, err = feed.OneStatement(d.parser, s); err != nil {
				w.err = fmt.Errorf("writing %s %s: %w", st.Kind, name, err)
				return
			}
		}
		fmt.Fprintln(w, s)
	}
}

// rows writes the rows of each table, in the order of the CREATE TABLE
// statements of the script. A product that checks a foreign key on each row,
// and cannot add one to a table that exists, then finds the rows of a parent
// before the rows of a child.
func (d *Dumper) rows(ctx context.Context, w *errWriter, stmts []dbdump.Statement) error {
	if d.opts.SchemaOnly {
		return nil
	}
	tables := make(map[string][2]string)
	var order [][2]string
	for _, sc := range d.snap.Schemas {
		for _, t := range sc.Tables {
			// a query of the parent returns the rows of its partitions, so the
			// rows of a partition are read only once
			if t.IsPartition() {
				continue
			}
			k := [2]string{sc.Name, t.Name}
			tables[sc.Name+"."+t.Name] = k
			order = append(order, k)
		}
	}
	// the order of the script, then any table that it does not create, as in
	// a dump of data only
	var seq [][2]string
	seen := make(map[[2]string]bool)
	for _, st := range stmts {
		if k, ok := tables[st.Name]; ok && st.Kind == "table" && !seen[k] {
			seq, seen[k] = append(seq, k), true
		}
	}
	for _, k := range order {
		if !seen[k] {
			seq = append(seq, k)
		}
	}
	for _, k := range seq {
		if err := d.table(ctx, w, k[0], k[1]); err != nil {
			return fmt.Errorf("dumping the rows of %s.%s: %w", k[0], k[1], err)
		}
	}
	return nil
}

// table writes the rows of one table, a batch to each INSERT, between the
// statements that the target runs before and after them.
func (d *Dumper) table(ctx context.Context, w *errWriter, schema, table string) error {
	l, err := dbdump.NewLoader(d.snap, schema, table, d.target, d.policy)
	if err != nil {
		return err
	}
	if err := d.sourceSession(ctx, l); err != nil {
		return err
	}
	// an error of the database while it reads is one that a new try of the
	// dump, in a new transaction, can avoid. An error of a value is not.
	rows, err := d.q.QueryContext(ctx, l.SelectAll())
	if err != nil {
		return Retryable(err)
	}
	defer rows.Close()
	// the InfluxQL driver puts the name of the series before the columns of
	// each row. The loader takes the columns only.
	lead := l.LeadingColumns()
	n := lead + len(l.Columns())
	size := max(l.BatchSize(), 1)
	batch := make([][]any, 0, size)
	first := true
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if first {
			fmt.Fprintf(w, "\n-- Name: %s.%s; Type: data; Stage: data\n", schema, table)
			if !l.Ordered() {
				fmt.Fprintln(w, "-- Note: the rows are in the order that the source gave, and not in the order of a primary key")
			}
			// SQL Server takes a value for an identity column only after SET
			// IDENTITY_INSERT
			if s := l.Prologue(); s != "" {
				fmt.Fprintln(w, terminate(s))
			}
			first = false
		}
		s, err := l.Insert(batch)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, terminate(s))
		batch = batch[:0]
		return w.err
	}
	for rows.Next() {
		vals, ptrs := make([]any, n), make([]any, n)
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return Retryable(err)
		}
		if batch = append(batch, vals[lead:]); len(batch) == size {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	if err := rows.Err(); err != nil {
		return Retryable(err)
	}
	if err := flush(); err != nil {
		return err
	}
	if s := l.Epilogue(); s != "" && !first {
		fmt.Fprintln(w, terminate(s))
	}
	return w.err
}

// sourceSession runs the statements that dbmeta gives for the session of the
// source, once, before the first table is read. MySQL sets the zone of the
// session to UTC, so that a TIMESTAMP is read as the loader writes it. The
// setting stays on the connection after the dump.
func (d *Dumper) sourceSession(ctx context.Context, l *dbdump.Loader) error {
	if d.session {
		return nil
	}
	d.session = true
	for _, stmt := range l.SourceSession() {
		rows, err := d.q.QueryContext(ctx, stmt)
		if err != nil {
			return fmt.Errorf("setting the session of the source: %w", err)
		}
		if err := rows.Close(); err != nil {
			return fmt.Errorf("setting the session of the source: %w", err)
		}
	}
	return nil
}

// supported returns the dialects whose capability for a dump has ok, in a
// sorted list such as "duckdb, mysql and postgres", so that a refusal names the
// dialects that work.
func supported(ok func(dbdump.Capability) bool) string {
	var names []string
	for _, d := range dbmeta.Dialects() {
		if ok(dbdump.Support(d)) {
			names = append(names, string(d))
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		return "no other"
	}
	return list(names, "and")
}

// list joins names as "a, b and c", with the word conj before the last.
func list(names []string, conj string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " " + conj + " " + names[len(names)-1]
}

// terminate ends a statement with a semicolon. The semicolon goes on a line of
// its own when the last line holds a line comment, because a semicolon at the
// end of the comment is part of the comment. The text of a view of SQL Server
// can end in a comment such as "--ORDER BY City;". When the "--" is inside a
// string instead, the extra semicolon is an empty statement, which usql skips.
func terminate(s string) string {
	s = strings.TrimRight(s, " \t\r\n")
	last := s[strings.LastIndexByte(s, '\n')+1:]
	switch {
	case strings.Contains(last, "--"):
		return s + "\n;"
	case strings.HasSuffix(s, ";"):
		return s
	}
	return s + ";"
}

// oneLine joins the lines of s, for a comment.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// randomKey returns a key for \restrict, of 32 letters and digits, as pg_dump
// writes one.
func randomKey() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return string(b)
}

// errWriter keeps the first error of a writer, so that a run of writes checks
// it once.
type errWriter struct {
	w   io.Writer
	err error
}

// Write satisfies io.Writer.
func (e *errWriter) Write(p []byte) (int, error) {
	if e.err != nil {
		return 0, e.err
	}
	n, err := e.w.Write(p)
	e.err = err
	return n, err
}

// Begin opens a transaction that reads one state of the database, so that the
// schema and the rows of a dump agree. It asks for a read only transaction at
// the isolation level repeatable read, which is a snapshot in PostgreSQL and
// MySQL. A driver that refuses the level, or a read only transaction, gets the
// strongest that it takes. When the driver says that the database has no
// transactions, the error is ErrNoTransactions.
func Begin(ctx context.Context, db interface {
	BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
},
) (*sql.Tx, error) {
	var errs []error
	for _, opts := range []*sql.TxOptions{
		{Isolation: sql.LevelRepeatableRead, ReadOnly: true},
		{Isolation: sql.LevelSnapshot, ReadOnly: true},
		{ReadOnly: true},
		nil,
	} {
		tx, err := db.BeginTx(ctx, opts)
		if err == nil {
			return tx, nil
		}
		if opts == nil && errors.Is(err, dbimp.ErrNotSupported) {
			return nil, ErrNoTransactions
		}
		errs = append(errs, err)
	}
	return nil, errors.Join(errs...)
}
