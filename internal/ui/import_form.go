package ui

import (
	"dbear/internal/importer"
)

const (
	importMethodConnectionString = "connection_string"
	importMethodMultipleVars     = "multiple_vars"
)

// ImportEnvForm presents an interactive form to collect import configuration
func ImportEnvForm() (*importer.EnvImportOptions, error) {
	isCS := func(v map[string]string) bool { return v["method"] == importMethodConnectionString }
	isMV := func(v map[string]string) bool { return v["method"] == importMethodMultipleVars }
	keyField := func(key, label, hint, def string) *field {
		return &field{key: key, label: label, hint: hint + " (default: " + def + ")", placeholder: def, visible: isMV}
	}

	vals, err := runForm("Import from .env", "create a connection from env variables", []*field{
		{key: "name", label: "Name", hint: "A unique name for this connection", required: true},
		{key: "method", label: "Method", hint: "How is the connection configured in your .env file?", options: []opt{
			{"Connection string (one variable)", importMethodConnectionString},
			{"Multiple variables (host, port, ...)", importMethodMultipleVars},
		}},
		{key: "csKey", label: "String key", hint: "Variable holding the connection string, e.g. DATABASE_URL", placeholder: "DATABASE_URL", required: true, visible: isCS},
		{key: "csType", label: "Type", hint: "Optional: auto-detect from the connection string", visible: isCS,
			options: append([]opt{{"Auto-detect", ""}}, dbTypeOpts...)},
		{key: "type", label: "Type", hint: "Select the database type", visible: isMV, options: dbTypeOpts},
		keyField("host", "Host key", "Variable for the host", "DB_HOST"),
		keyField("port", "Port key", "Variable for the port", "DB_PORT"),
		keyField("database", "Database key", "Variable for the database name", "DB_DATABASE"),
		keyField("username", "User key", "Variable for the username", "DB_USERNAME"),
		keyField("password", "Password key", "Variable for the password", "DB_PASSWORD"),
	})
	if err != nil {
		return nil, err
	}

	def := func(k, d string) string {
		if vals[k] == "" {
			return d
		}
		return vals[k]
	}
	opts := importer.EnvImportOptions{ImportOptions: importer.ImportOptions{ConnectionName: vals["name"], DatabaseType: vals["csType"]}}
	if vals["method"] == importMethodConnectionString {
		opts.ConnectionStringKey = vals["csKey"]
	} else {
		opts.DatabaseType = vals["type"]
		opts.HostKey, opts.PortKey, opts.DatabaseKey = def("host", "DB_HOST"), def("port", "DB_PORT"), def("database", "DB_DATABASE")
		opts.UsernameKey, opts.PasswordKey = def("username", "DB_USERNAME"), def("password", "DB_PASSWORD")
	}
	return &opts, nil
}
