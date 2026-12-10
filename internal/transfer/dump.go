package transfer

import (
	"context"
	"fmt"

	"dbear/internal/config"
)

func Dump(conn config.Connection, schemas []string) ([]byte, error) {
	return DumpContext(context.Background(), conn, schemas)
}

func DumpContext(ctx context.Context, conn config.Connection, schemas []string) ([]byte, error) {
	switch conn.Type {
	case config.TypePostgreSQL, config.TypeMySQL:
		image, err := imageFor(ctx, conn)
		if err != nil {
			return nil, err
		}
		return DumpDatabaseContext(ctx, conn, image, schemas)
	case config.TypeSQLite:
		return DumpSQLiteContext(ctx, conn)
	default:
		return nil, fmt.Errorf("unsupported database type for dump: %s", conn.Type)
	}
}

func imageFor(ctx context.Context, conn config.Connection) (string, error) {
	version, err := DetectVersionContext(ctx, conn)
	if err != nil {
		return "", fmt.Errorf("failed to detect %s database version: %w", conn.Host, err)
	}
	image := GetDockerImage(conn.Type, version)
	if image == "" {
		return "", fmt.Errorf("failed to determine docker image for database")
	}
	return image, nil
}

func DumpFileExtension(connType string) string {
	if connType == config.TypePostgreSQL {
		return ".dump"
	}
	return ".sql"
}
