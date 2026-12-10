package agent

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"dbear/internal/config"
	"dbear/internal/transfer"

	_ "modernc.org/sqlite"
)

var (
	readFirst = map[string]bool{"select": true, "show": true, "explain": true, "with": true, "describe": true, "desc": true}
	// Any of these anywhere (outside quotes/comments) means the statement can write, e.g. a
	// data-modifying CTE, EXPLAIN ANALYZE DELETE, SELECT INTO, SELECT ... FOR UPDATE.
	writeWords = map[string]bool{"insert": true, "update": true, "delete": true, "drop": true, "alter": true, "create": true,
		"truncate": true, "grant": true, "revoke": true, "merge": true, "replace": true, "copy": true, "call": true, "do": true,
		"attach": true, "detach": true, "vacuum": true, "reindex": true, "into": true, "lock": true, "load": true}
	wordRe = regexp.MustCompile(`[a-z_][a-z0-9_]*`)
)

// strip lowercases sql and blanks comments and quoted text.
// shortcut: backslash escapes and $$-quoting are not modelled; mismatches only err toward
// rejection or are caught by the read-only session, upgrade if that bites.
func strip(s string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(s); {
		switch c := s[i]; {
		case c == '-' && strings.HasPrefix(s[i:], "--"), c == '#':
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == '/' && strings.HasPrefix(s[i:], "/*"):
			j := strings.Index(s[i+2:], "*/")
			if j < 0 {
				return "", errors.New("unterminated comment")
			}
			i += j + 4
			b.WriteByte(' ')
		case c == '\'' || c == '"' || c == '`':
			j := i + 1
			for ; j < len(s); j++ {
				if s[j] == c {
					if j+1 < len(s) && s[j+1] == c { // doubled quote
						j++
						continue
					}
					break
				}
			}
			if j >= len(s) {
				return "", errors.New("unterminated quote")
			}
			i = j + 1
			b.WriteString(" q ")
		default:
			b.WriteString(strings.ToLower(string(c)))
			i++
		}
	}
	return b.String(), nil
}

// analyze checks q is one non-empty statement and returns its words.
func analyze(q string) ([]string, error) {
	clean, e := strip(q)
	if e != nil {
		return nil, Usage("cannot parse sql: %v", e)
	}
	clean = strings.TrimSpace(clean)
	if i := strings.Index(clean, ";"); i >= 0 {
		if strings.TrimSpace(clean[i+1:]) != "" {
			return nil, Refused("multiple statements are not allowed")
		}
		clean = strings.TrimSpace(clean[:i])
	}
	words := wordRe.FindAllString(clean, -1)
	if len(words) == 0 {
		return nil, Usage("empty sql")
	}
	return words, nil
}

// ReadOnlyCheck returns the first keyword, or an error if q is not a single read-only statement.
func ReadOnlyCheck(q string) (string, error) {
	words, err := analyze(q)
	if err != nil {
		return "", err
	}
	if !readFirst[words[0]] {
		return words[0], Refused("%s is not read-only; use --write to allow writes", strings.ToUpper(words[0]))
	}
	for _, w := range words {
		if writeWords[w] {
			return words[0], Refused("%s is not allowed in a read-only query; use --write", strings.ToUpper(w))
		}
	}
	return words[0], nil
}

// Result is the JSON shape of `dbear query`.
type Result struct {
	Columns      []string `json:"columns"`
	Rows         [][]any  `json:"rows"`
	RowCount     int      `json:"row_count"`
	Truncated    bool     `json:"truncated"`
	RowsAffected *int64   `json:"rows_affected,omitempty"`
}

type runner interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// session runs fn against conn inside a read-only session unless write; errors are scrubbed.
func session(ctx context.Context, conn config.Connection, write bool, fn func(runner) error) (err error) {
	scrub := func(e error) error {
		if e == nil {
			return nil
		}
		var ae *Error
		if errors.As(e, &ae) {
			return e
		}
		if errors.Is(e, context.DeadlineExceeded) {
			return Generic("timeout")
		}
		return Generic(Scrub(e.Error(), conn.Password))
	}
	var db *sql.DB
	switch conn.Type {
	case config.TypeSQLite:
		if _, e := os.Stat(conn.Database); e != nil {
			return ConnFail("sqlite file not accessible: " + Scrub(e.Error(), conn.Password))
		}
		db, err = sql.Open("sqlite", conn.Database)
		if err == nil {
			db.SetMaxOpenConns(1) // PRAGMA below is per-connection
		}
	default:
		var driver, dsn string
		if driver, dsn, err = transfer.DSN(conn); err != nil {
			return Usage("%v", err)
		}
		db, err = sql.Open(driver, dsn)
	}
	if err != nil {
		return ConnFail(Scrub(err.Error(), conn.Password))
	}
	defer db.Close()
	if e := db.PingContext(ctx); e != nil {
		if errors.Is(e, context.DeadlineExceeded) {
			return Generic("timeout")
		}
		return ConnFail(Scrub(e.Error(), conn.Password))
	}
	if conn.Type == config.TypeSQLite {
		if !write {
			if _, e := db.ExecContext(ctx, "PRAGMA query_only=1"); e != nil {
				return ConnFail(Scrub(e.Error(), conn.Password))
			}
		}
		return scrub(fn(db))
	}
	tx, e := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: !write})
	if e != nil {
		return ConnFail(Scrub(e.Error(), conn.Password))
	}
	if e := fn(tx); e != nil {
		tx.Rollback()
		return scrub(e)
	}
	if write {
		return scrub(tx.Commit())
	}
	return scrub(tx.Rollback())
}

func norm(v any) any {
	switch t := v.(type) {
	case []byte:
		return string(t)
	case time.Time:
		return t.Format(time.RFC3339Nano)
	}
	return v
}

func collect(rows *sql.Rows, limit int) (*Result, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	res := &Result{Columns: cols, Rows: [][]any{}}
	for rows.Next() {
		if len(res.Rows) >= limit {
			res.Truncated = true
			break
		}
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		for i := range vals {
			vals[i] = norm(vals[i])
		}
		res.Rows = append(res.Rows, vals)
	}
	res.RowCount = len(res.Rows)
	return res, rows.Err()
}

// Query runs one statement. Without write it must pass ReadOnlyCheck and runs in a read-only session.
func Query(ctx context.Context, conn config.Connection, q string, write bool, limit int, timeout time.Duration) (*Result, error) {
	var first string
	var err error
	if write {
		var words []string
		if words, err = analyze(q); err == nil {
			first = words[0]
		}
	} else {
		first, err = ReadOnlyCheck(q)
	}
	if err != nil {
		return nil, err
	}
	if limit < 1 {
		return nil, Usage("--limit must be >= 1")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var res *Result
	err = session(ctx, conn, write, func(r runner) error {
		if write && !readFirst[first] {
			out, e := r.ExecContext(ctx, q)
			if e != nil {
				return e
			}
			n, _ := out.RowsAffected()
			res = &Result{Columns: []string{}, Rows: [][]any{}, RowsAffected: &n}
			return nil
		}
		rows, e := r.QueryContext(ctx, q)
		if e != nil {
			return e
		}
		defer rows.Close()
		res, e = collect(rows, limit)
		return e
	})
	return res, err
}

// Column and Table are the JSON shape of `dbear schema`.
type Column struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}
type Table struct {
	Schema  string   `json:"schema,omitempty"`
	Name    string   `json:"name"`
	Columns []Column `json:"columns"`
}

// Schema lists tables and columns, optionally only table `only`.
func Schema(ctx context.Context, conn config.Connection, only string, timeout time.Duration) ([]Table, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	tables := []Table{}
	err := session(ctx, conn, false, func(r runner) error {
		if conn.Type == config.TypeSQLite {
			rows, err := r.QueryContext(ctx, `SELECT m.name, p.name, p.type, p."notnull" FROM sqlite_master m, pragma_table_info(m.name) p
				WHERE m.type IN ('table','view') AND m.name NOT LIKE 'sqlite_%' AND (?1 = '' OR m.name = ?1) ORDER BY m.name, p.cid`, only)
			if err != nil {
				return err
			}
			defer rows.Close()
			return scanSchema(rows, &tables, false, true)
		}
		where, q := "table_schema NOT IN ('pg_catalog','information_schema')", ""
		arg := "$1"
		if conn.Type == config.TypeMySQL {
			where, arg = "table_schema = DATABASE()", "?"
		}
		q = fmt.Sprintf(`SELECT table_schema, table_name, column_name, data_type, is_nullable FROM information_schema.columns
			WHERE %s AND (%s = '' OR table_name = %s) ORDER BY table_schema, table_name, ordinal_position`, where, arg, arg)
		args := []any{only}
		if conn.Type == config.TypeMySQL {
			args = []any{only, only} // positional ? twice
		}
		rows, err := r.QueryContext(ctx, q, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		return scanSchema(rows, &tables, true, false)
	})
	if err == nil && only != "" && len(tables) == 0 {
		return nil, &Error{Code: ExitNotFound, Kind: "not_found", Msg: fmt.Sprintf("table %q not found", only)}
	}
	return tables, err
}

func scanSchema(rows *sql.Rows, out *[]Table, hasSchema, sqlite bool) error {
	for rows.Next() {
		var sch, tbl, col, typ string
		var nullable string
		var notnull int
		var err error
		if sqlite {
			err = rows.Scan(&tbl, &col, &typ, &notnull)
			nullable = map[bool]string{true: "NO", false: "YES"}[notnull != 0]
		} else {
			err = rows.Scan(&sch, &tbl, &col, &typ, &nullable)
		}
		if err != nil {
			return err
		}
		if n := len(*out); n == 0 || (*out)[n-1].Name != tbl || (*out)[n-1].Schema != sch {
			*out = append(*out, Table{Schema: sch, Name: tbl, Columns: []Column{}})
		}
		t := &(*out)[len(*out)-1]
		t.Columns = append(t.Columns, Column{col, typ, nullable == "YES"})
	}
	return rows.Err()
}
