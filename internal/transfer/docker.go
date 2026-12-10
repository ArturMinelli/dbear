package transfer

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"dbear/internal/config"
)

// newCmd builds a command that is interrupted (SIGINT) when ctx is cancelled,
// so docker can stop and remove (--rm) its container.
func newCmd(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGINT) }
	cmd.WaitDelay = 10 * time.Second
	return cmd
}

// run executes cmd capturing stdout; stderr is included in the error.
func run(cmd *exec.Cmd, what string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s failed: %w, stderr: %s", what, err, stderr.String())
	}
	return stdout.Bytes(), nil
}

// dockerCmd runs `docker run` for image with the given tool args. Secrets travel
// only through env vars: `-e NAME` (no value) makes docker read it from our
// environment, so they never appear in the process argument list.
func dockerCmd(ctx context.Context, image string, stdin []byte, env map[string]string, tool ...string) *exec.Cmd {
	args := []string{"run", "--rm", "--network", "host"}
	if stdin != nil {
		args = append(args, "-i")
	}
	cmdEnv := os.Environ()
	for k, v := range env {
		args = append(args, "-e", k)
		cmdEnv = append(cmdEnv, k+"="+v)
	}
	args = append(args, image)
	args = append(args, tool...)

	cmd := newCmd(ctx, "docker", args...)
	cmd.Env = cmdEnv
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	return cmd
}

func pgEnv(conn config.Connection) map[string]string {
	return map[string]string{
		"PGHOST":     conn.Host,
		"PGPORT":     strconv.Itoa(conn.Port),
		"PGUSER":     conn.Username,
		"PGPASSWORD": conn.Password,
		"PGDATABASE": conn.Database,
	}
}

func mysqlEnv(conn config.Connection) map[string]string {
	return map[string]string{"MYSQL_PWD": conn.Password}
}

func mysqlArgs(tool string, conn config.Connection) []string {
	return []string{tool, "-h", conn.Host, "-P", strconv.Itoa(conn.Port), "-u", conn.Username, "--", conn.Database}
}

func DumpDatabase(conn config.Connection, dockerImage string, schemas []string) ([]byte, error) {
	return DumpDatabaseContext(context.Background(), conn, dockerImage, schemas)
}

func DumpDatabaseContext(ctx context.Context, conn config.Connection, dockerImage string, schemas []string) ([]byte, error) {
	var cmd *exec.Cmd
	switch conn.Type {
	case config.TypePostgreSQL:
		cmd = buildPostgreSQLDumpCommand(ctx, conn, dockerImage, schemas)
	case config.TypeMySQL:
		cmd = dockerCmd(ctx, dockerImage, nil, mysqlEnv(conn), mysqlArgs("mysqldump", conn)...)
	default:
		return nil, fmt.Errorf("unsupported database type for docker dump: %s", conn.Type)
	}
	return run(cmd, "docker dump")
}

func RestoreDatabase(conn config.Connection, dockerImage string, dumpData []byte) error {
	return RestoreDatabaseContext(context.Background(), conn, dockerImage, dumpData)
}

func RestoreDatabaseContext(ctx context.Context, conn config.Connection, dockerImage string, dumpData []byte) error {
	if dumpData == nil {
		dumpData = []byte{} // non-nil so dockerCmd adds -i
	}
	var cmd *exec.Cmd
	switch conn.Type {
	case config.TypePostgreSQL:
		cmd = dockerCmd(ctx, dockerImage, dumpData, pgEnv(conn),
			"pg_restore", "--no-owner", "--no-acl", "--disable-triggers", "--dbname="+conn.Database)
	case config.TypeMySQL:
		cmd = dockerCmd(ctx, dockerImage, dumpData, mysqlEnv(conn), mysqlArgs("mysql", conn)...)
	default:
		return fmt.Errorf("unsupported database type for docker restore: %s", conn.Type)
	}
	_, err := run(cmd, "docker restore")
	return err
}

func buildPostgreSQLDumpCommand(ctx context.Context, conn config.Connection, dockerImage string, schemas []string) *exec.Cmd {
	tool := []string{"pg_dump", "--no-owner", "--no-acl", "-Fc"}
	for _, s := range schemas {
		tool = append(tool, "--schema="+s) // "=" form: a schema can't be parsed as an option
	}
	return dockerCmd(ctx, dockerImage, nil, pgEnv(conn), tool...)
}
