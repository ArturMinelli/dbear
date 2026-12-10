package transfer

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"dbear/internal/config"

	"github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

const versionTimeout = 15 * time.Second

var pgVersionRe = regexp.MustCompile(`PostgreSQL (\d+)\.(\d+)`)

func DetectVersion(conn config.Connection) (string, error) {
	return DetectVersionContext(context.Background(), conn)
}

func DetectVersionContext(ctx context.Context, conn config.Connection) (string, error) {
	switch conn.Type {
	case config.TypePostgreSQL:
		return queryVersion(ctx, "postgres", pgDSN(conn), "SELECT version()", extractPostgreSQLMajorVersion)
	case config.TypeMySQL:
		return queryVersion(ctx, "mysql", mysqlDSN(conn), "SELECT VERSION()", extractMySQLMajorVersion)
	case config.TypeSQLite:
		return "native", nil
	default:
		return "unknown", fmt.Errorf("unsupported database type: %s", conn.Type)
	}
}

// pgDSN builds a URL DSN so values with spaces/quotes are escaped correctly.
func pgDSN(conn config.Connection) string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(conn.Username, conn.Password),
		Host:     fmt.Sprintf("%s:%d", conn.Host, conn.Port),
		Path:     "/" + conn.Database,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

func mysqlDSN(conn config.Connection) string {
	c := mysql.NewConfig()
	c.User, c.Passwd, c.DBName = conn.Username, conn.Password, conn.Database
	c.Net, c.Addr = "tcp", fmt.Sprintf("%s:%d", conn.Host, conn.Port)
	return c.FormatDSN()
}

func queryVersion(ctx context.Context, driver, dsn, query string, extract func(string) string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return "", fmt.Errorf("failed to connect: %w", err)
	}
	defer db.Close()

	var version string
	if err := db.QueryRowContext(ctx, query).Scan(&version); err != nil {
		return "", fmt.Errorf("failed to query version: %w", err)
	}

	if major := extract(version); major != "" {
		return major, nil
	}
	return "latest", nil
}

func extractPostgreSQLMajorVersion(version string) string {
	m := pgVersionRe.FindStringSubmatch(version)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func extractMySQLMajorVersion(version string) string {
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return ""
	}
	major, minor := parts[0], parts[1]

	switch major {
	case "8":
		return "8.0"
	case "5":
		if strings.HasPrefix(minor, "7") {
			return "5.7"
		}
		return "5.6"
	}
	return major + "." + minor
}

func GetDockerImage(dbType, version string) string {
	if version == "" {
		version = "latest"
	}
	switch dbType {
	case config.TypePostgreSQL:
		return "postgres:" + version
	case config.TypeMySQL:
		return "mysql:" + version
	}
	return ""
}

// DSN returns the database/sql driver name and DSN for pg/mysql connections.
func DSN(conn config.Connection) (driver, dsn string, err error) {
	switch conn.Type {
	case config.TypePostgreSQL:
		return "postgres", pgDSN(conn), nil
	case config.TypeMySQL:
		return "mysql", mysqlDSN(conn), nil
	}
	return "", "", fmt.Errorf("no network DSN for type %q", conn.Type)
}
