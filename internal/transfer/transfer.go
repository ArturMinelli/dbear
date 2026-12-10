package transfer

import (
	"context"
	"fmt"

	"dbear/internal/config"
)

func Transfer(source, dest config.Connection, schemas []string) error {
	return TransferContext(context.Background(), source, dest, schemas)
}

func TransferContext(ctx context.Context, source, dest config.Connection, schemas []string) error {
	if err := ValidateDestination(dest); err != nil {
		return err
	}

	if source.Type != dest.Type {
		return fmt.Errorf("source and destination databases must be of the same type")
	}

	switch source.Type {
	case config.TypePostgreSQL, config.TypeMySQL:
		sourceImage, err := imageFor(ctx, source)
		if err != nil {
			return fmt.Errorf("source: %w", err)
		}
		destImage, err := imageFor(ctx, dest)
		if err != nil {
			return fmt.Errorf("destination: %w", err)
		}
		data, err := DumpDatabaseContext(ctx, source, sourceImage, schemas)
		if err != nil {
			return fmt.Errorf("failed to dump source database: %w", err)
		}
		if err := RestoreDatabaseContext(ctx, dest, destImage, data); err != nil {
			return fmt.Errorf("failed to restore destination database: %w", err)
		}
		return nil
	case config.TypeSQLite:
		data, err := DumpSQLiteContext(ctx, source)
		if err != nil {
			return fmt.Errorf("failed to dump source database: %w", err)
		}
		if err := RestoreSQLiteContext(ctx, dest, data); err != nil {
			return fmt.Errorf("failed to restore destination database: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("unsupported database type: %s", source.Type)
	}
}
