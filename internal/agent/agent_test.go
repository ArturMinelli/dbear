package agent

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestReadOnlyCheck(t *testing.T) {
	ok := []string{"select 1", "SELECT * FROM t;", "  with a as (select 1) select * from a", "show tables", "explain select 1",
		"describe t", "select 'x; drop table t' -- ; delete", "select /* update */ 1", `select "delete" from t`, "select updated_at from t"}
	bad := []string{"insert into t values (1)", "delete from t", "drop table t", "select 1; select 2", "select 1; drop table t",
		"with d as (delete from t returning *) select * from d", "explain analyze delete from t", "select * into x from t",
		"select * from t for update", "", "  ", "select 'unterminated", "pragma writable_schema=1", "update t set a=1"}
	for _, q := range ok {
		if _, err := ReadOnlyCheck(q); err != nil {
			t.Errorf("%q rejected: %v", q, err)
		}
	}
	for _, q := range bad {
		if _, err := ReadOnlyCheck(q); err == nil {
			t.Errorf("%q accepted", q)
		}
	}
}

func TestResolve(t *testing.T) {
	names := []string{"prod-db", "prod-db-replica", "staging", "local"}
	if n, err := Resolve(names, "prod-db"); err != nil || n != "prod-db" {
		t.Fatalf("exact: %v %v", n, err)
	}
	if n, err := Resolve(names, "STAG"); err != nil || n != "staging" {
		t.Fatalf("substring: %v %v", n, err)
	}
	var ae *Error
	_, err := Resolve(names, "prod")
	if !errors.As(err, &ae) || ae.Code != ExitAmbiguous || len(ae.Candidates) != 2 {
		t.Fatalf("ambiguous: %v", err)
	}
	_, err = Resolve(names, "nope")
	if !errors.As(err, &ae) || ae.Code != ExitNotFound {
		t.Fatalf("not found: %v", err)
	}
	_, err = Resolve(names, "-x")
	if !errors.As(err, &ae) || ae.Code != ExitUsage {
		t.Fatalf("usage: %v", err)
	}
}

func TestErrorJSON(t *testing.T) {
	var m map[string]any
	e := &Error{Code: 4, Kind: "ambiguous", Msg: "m", Candidates: []string{"a", "b"}}
	if err := json.Unmarshal(e.JSON(), &m); err != nil || m["error"] != "ambiguous" || m["message"] != "m" || len(m["candidates"].([]any)) != 2 {
		t.Fatalf("%v %v", m, err)
	}
	if strings.Contains(string(Usage("x").JSON()), "candidates") {
		t.Fatal("candidates should be omitted")
	}
}

func TestScrub(t *testing.T) {
	got := Scrub("dial postgres://u:p%40ss%2Fw@h/d failed: p@ss/w bad", "p@ss/w")
	if strings.Contains(got, "p@ss") || strings.Contains(got, "p%40ss") {
		t.Fatalf("leaked: %s", got)
	}
	if Scrub("abc", "") != "abc" {
		t.Fatal("empty secret must be a no-op")
	}
}
