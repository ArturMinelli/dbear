package importer

import (
	"os"
	"path/filepath"
	"testing"

	"dbear/internal/config"
)

func TestParseEnvFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(p, []byte("# c\nA=1\nexport B=\"two=2\"\nC='x'\nbad\n"), 0600)
	m, err := ParseEnvFile(p)
	if err != nil || m["A"] != "1" || m["B"] != "two=2" || m["C"] != "x" || len(m) != 3 {
		t.Fatalf("%v %v", m, err)
	}
}

func TestParseConnectionString(t *testing.T) {
	c, err := parseConnectionString("postgres://u:p%40@[::1]:6543/db", "")
	want := config.Connection{Type: config.TypePostgreSQL, Host: "::1", Port: 6543, Database: "db", Username: "u", Password: "p@"}
	if err != nil || c != want {
		t.Fatalf("%+v %v", c, err)
	}
	c, _ = parseConnectionString("mysql://u@h/db", "")
	if c.Port != 3306 {
		t.Errorf("default port %d", c.Port)
	}
}
