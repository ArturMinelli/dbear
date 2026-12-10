package transfer

import (
	"context"
	"strings"
	"testing"

	"dbear/internal/config"
)

func TestValidateDestination(t *testing.T) {
	ok := []config.Connection{
		{Type: config.TypePostgreSQL, Host: " LocalHost "},
		{Type: config.TypeMySQL, Host: "host.docker.internal"},
		{Type: config.TypeSQLite, Host: "prod.example.com"},
	}
	for _, c := range ok {
		if err := ValidateDestination(c); err != nil {
			t.Errorf("%+v: unexpected error %v", c, err)
		}
	}
	for _, h := range []string{"prod.example.com", "", "127.0.0.1", "localhost.evil.com"} {
		if err := ValidateDestination(config.Connection{Type: config.TypePostgreSQL, Host: h}); err == nil {
			t.Errorf("host %q should be refused", h)
		}
	}
}

func TestTransferRefusesRemoteDestination(t *testing.T) {
	src := config.Connection{Type: config.TypePostgreSQL, Host: "localhost"}
	dst := config.Connection{Type: config.TypePostgreSQL, Host: "prod.example.com"}
	if err := TransferContext(context.Background(), src, dst, nil); err == nil {
		t.Fatal("expected refusal")
	}
}

func TestDockerCmdKeepsPasswordOutOfArgs(t *testing.T) {
	conn := config.Connection{Type: config.TypePostgreSQL, Host: "h", Port: 5432, Username: "u", Password: "s3cret", Database: "d"}
	for _, cmd := range []interface{ String() string }{
		buildPostgreSQLDumpCommand(context.Background(), conn, "postgres:16", []string{"-evil"}),
		dockerCmd(context.Background(), "mysql:8.0", nil, mysqlEnv(conn), mysqlArgs("mysqldump", conn)...),
	} {
		if strings.Contains(cmd.String(), "s3cret") {
			t.Errorf("password in args: %s", cmd.String())
		}
	}
	cmd := buildPostgreSQLDumpCommand(context.Background(), conn, "postgres:16", []string{"-evil"})
	if !strings.Contains(cmd.String(), "--schema=-evil") {
		t.Errorf("schema not bound to option: %s", cmd.String())
	}
	found := false
	for _, e := range cmd.Env {
		found = found || e == "PGPASSWORD=s3cret"
	}
	if !found {
		t.Error("PGPASSWORD missing from env")
	}
}

func TestExtractVersions(t *testing.T) {
	if got := extractPostgreSQLMajorVersion("PostgreSQL 16.2 on x86"); got != "16" {
		t.Errorf("pg: %q", got)
	}
	for in, want := range map[string]string{"8.0.36": "8.0", "5.7.44": "5.7", "5.6.1": "5.6", "10.11.2": "10.11", "x": ""} {
		if got := extractMySQLMajorVersion(in); got != want {
			t.Errorf("mysql %q: got %q want %q", in, got, want)
		}
	}
}
