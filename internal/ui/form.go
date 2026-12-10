package ui

import (
	"dbear/internal/config"
	"fmt"
	"strconv"
)

var dbTypeOpts = []opt{{"PostgreSQL", config.TypePostgreSQL}, {"MySQL", config.TypeMySQL}, {"SQLite", config.TypeSQLite}}

func CreateConnectionForm() (*config.Connection, error) {
	notSQLite := func(v map[string]string) bool { return v["type"] != config.TypeSQLite }
	vals, err := runForm("New connection", "register a database", []*field{
		{key: "name", label: "Name", hint: "A unique name for this connection", required: true},
		{key: "type", label: "Type", hint: "←/→ to change the database type", options: dbTypeOpts},
		{key: "host", label: "Host", hint: "Database host address (default: localhost)", placeholder: "localhost", visible: notSQLite},
		{key: "port", label: "Port", hint: "Defaults to 5432 (PostgreSQL) or 3306 (MySQL)", placeholder: "5432", visible: notSQLite,
			validate: func(s string) error {
				if p, err := strconv.Atoi(s); err != nil || p < 1 || p > 65535 {
					return fmt.Errorf("must be a number between 1 and 65535")
				}
				return nil
			}},
		{key: "database", label: "Database", hint: "Database name, or file path for SQLite", required: true},
		{key: "username", label: "Username", hint: "Database username", visible: notSQLite},
		{key: "password", label: "Password", hint: "Stored in your dbear config", password: true, visible: notSQLite},
	})
	if err != nil {
		return nil, err
	}

	conn := &config.Connection{Name: vals["name"], Type: vals["type"], Host: vals["host"], Database: vals["database"], Username: vals["username"], Password: vals["password"]}
	switch conn.Type {
	case config.TypeSQLite:
		conn.Host = "localhost"
	case config.TypeMySQL:
		conn.Port = 3306
	default:
		conn.Port = 5432
	}
	if p, err := strconv.Atoi(vals["port"]); err == nil && conn.Type != config.TypeSQLite {
		conn.Port = p
	}
	return conn, nil
}
