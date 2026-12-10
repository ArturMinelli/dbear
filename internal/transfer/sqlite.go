package transfer

import (
	"bytes"
	"context"

	"dbear/internal/config"
)

func DumpSQLite(conn config.Connection) ([]byte, error) {
	return DumpSQLiteContext(context.Background(), conn)
}

func DumpSQLiteContext(ctx context.Context, conn config.Connection) ([]byte, error) {
	return run(newCmd(ctx, "sqlite3", conn.Database, ".dump"), "sqlite dump")
}

func RestoreSQLite(conn config.Connection, dumpData []byte) error {
	return RestoreSQLiteContext(context.Background(), conn, dumpData)
}

func RestoreSQLiteContext(ctx context.Context, conn config.Connection, dumpData []byte) error {
	cmd := newCmd(ctx, "sqlite3", conn.Database)
	cmd.Stdin = bytes.NewReader(dumpData)
	_, err := run(cmd, "sqlite restore")
	return err
}
