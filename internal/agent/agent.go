// Package agent holds the non-interactive, JSON-only logic behind dbear's agent commands:
// errors with stable exit codes, input validation, connection resolving and password scrubbing.
package agent

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// HELP documents the agent commands (shown by `dbear help agent`).
const HELP = `agent commands (no TUI, never prompts; JSON on stdout):
  dbear ls                          JSON array of {name,type,host,port,database,username} (never the password)
  dbear resolve <name>              JSON object of the one matching connection (no password)
  dbear schema <conn> [--table T]   JSON {tables:[{schema,name,columns:[{name,type,nullable}]}]}
  dbear query <conn> "<sql>" [--write] [--limit N] [--timeout SECS]
                                    JSON {columns,rows,row_count,truncated}. Read-only by default: only
                                    SELECT/SHOW/EXPLAIN/WITH/DESCRIBE, a single statement, and the session is
                                    read-only where the DB supports it. --write allows one write statement
                                    (JSON then has rows_affected). --limit default 1000, --timeout default 30.
  dbear dump <conn> -o FILE [-s schemas] [--yes]
                                    dump to FILE (mode 0600); overwriting an existing FILE needs --yes
  dbear transfer <src> <dst> [-s schemas] --yes
                                    copy src into dst; refuses without --yes; destination host must pass the
                                    guard (localhost / host.docker.internal / sqlite); same type only
<conn>/<name>/<src>/<dst>: an exact name wins, else a unique case-insensitive substring.
Use --config FILE to pick another config. With no args, dump/transfer stay interactive (needs a tty).
Errors: one line of JSON on stderr: {"error":CODE,"message":...,"candidates":[...]?}
exit codes: 0 ok | 1 generic (incl. timeout) | 2 usage | 3 not found | 4 ambiguous (see candidates)
            5 connection/auth failure | 6 refused (read-only violation or destination guard)`

// Exit codes.
const (
	ExitError     = 1
	ExitUsage     = 2
	ExitNotFound  = 3
	ExitAmbiguous = 4
	ExitConn      = 5
	ExitRefused   = 6
)

// Error is an agent-CLI failure: one JSON line on stderr and process exit Code.
type Error struct {
	Code       int
	Kind       string
	Msg        string
	Candidates []string
}

func (e *Error) Error() string { return e.Msg }

// JSON is {"error":KIND,"message":...}, plus "candidates" when set.
func (e *Error) JSON() []byte {
	m := map[string]any{"error": e.Kind, "message": e.Msg}
	if len(e.Candidates) > 0 {
		m["candidates"] = e.Candidates
	}
	b, _ := json.Marshal(m)
	return b
}

func Usage(format string, a ...any) *Error {
	return &Error{Code: ExitUsage, Kind: "usage", Msg: fmt.Sprintf(format, a...)}
}
func Refused(format string, a ...any) *Error {
	return &Error{Code: ExitRefused, Kind: "refused", Msg: fmt.Sprintf(format, a...)}
}
func Generic(msg string) *Error { return &Error{Code: ExitError, Kind: "error", Msg: msg} }
func ConnFail(msg string) *Error {
	return &Error{Code: ExitConn, Kind: "connection", Msg: msg}
}

// Scrub removes each secret (raw and URL-escaped forms) from s.
func Scrub(s string, secrets ...string) string {
	for _, p := range secrets {
		if p == "" {
			continue
		}
		for _, f := range []string{p, url.QueryEscape(p), url.PathEscape(p), url.UserPassword("", p).String()[1:]} {
			if f != "" {
				s = strings.ReplaceAll(s, f, "***")
			}
		}
	}
	return s
}

var identRe = regexp.MustCompile(`^[A-Za-z0-9_$][A-Za-z0-9_$.-]*$`)

// ValidateName rejects empty, over-long, control-char or '-'-leading connection names.
func ValidateName(n string) error {
	if n == "" || len(n) > 128 || strings.HasPrefix(n, "-") || strings.ContainsFunc(n, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return Usage("invalid connection name %q", n)
	}
	return nil
}

// ValidatePath rejects empty, NUL-containing or '-'-leading file paths.
func ValidatePath(p string) error {
	if p == "" || strings.HasPrefix(p, "-") || strings.ContainsRune(p, 0) {
		return Usage("invalid file path %q", p)
	}
	return nil
}

// ValidateIdent checks a schema/table name.
func ValidateIdent(kind, s string) error {
	if len(s) > 128 || !identRe.MatchString(s) {
		return Usage("invalid %s name %q", kind, s)
	}
	return nil
}

// Resolve picks a name: exact match wins, else a unique case-insensitive substring.
func Resolve(names []string, q string) (string, error) {
	if err := ValidateName(q); err != nil {
		return "", err
	}
	var subs []string
	lq := strings.ToLower(q)
	for _, n := range names {
		if n == q {
			return n, nil
		}
		if strings.Contains(strings.ToLower(n), lq) {
			subs = append(subs, n)
		}
	}
	switch len(subs) {
	case 0:
		return "", &Error{Code: ExitNotFound, Kind: "not_found", Msg: fmt.Sprintf("no connection matches %q", q)}
	case 1:
		return subs[0], nil
	}
	return "", &Error{Code: ExitAmbiguous, Kind: "ambiguous", Msg: fmt.Sprintf("%q matches %d connections", q, len(subs)), Candidates: subs}
}
