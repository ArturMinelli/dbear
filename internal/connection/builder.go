package connection

import (
	"fmt"
	"net"
	"net/url"
	"strconv"

	"dbear/internal/config"
)

func BuildConnectionString(conn config.Connection) (string, error) {
	switch conn.Type {
	case TypePostgreSQL:
		return buildPostgreSQLString(conn), nil
	case TypeMySQL:
		return buildMySQLString(conn), nil
	case TypeSQLite:
		return buildSQLiteString(conn), nil
	default:
		return "", fmt.Errorf("unsupported database type: %s", conn.Type)
	}
}

func buildURL(scheme string, conn config.Connection) string {
	u := &url.URL{
		Scheme: scheme,
		User:   url.UserPassword(conn.Username, conn.Password),
		Host:   net.JoinHostPort(conn.Host, strconv.Itoa(conn.Port)),
		Path:   conn.Database,
	}
	return u.String()
}

func buildPostgreSQLString(conn config.Connection) string { return buildURL("postgres", conn) }

func buildMySQLString(conn config.Connection) string { return buildURL("mysql", conn) }

func buildSQLiteString(conn config.Connection) string {
	return fmt.Sprintf("sqlite://%s", conn.Database)
}

