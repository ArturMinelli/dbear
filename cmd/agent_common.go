package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"dbear/internal/agent"
	"dbear/internal/config"
	"dbear/internal/connection"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

// HandleError prints agent errors as one JSON line on stderr and returns the process exit code.
func HandleError(err error) int {
	var ae *agent.Error
	if errors.As(err, &ae) {
		fmt.Fprintln(os.Stderr, string(ae.JSON()))
		return ae.Code
	}
	return 1
}

func init() {
	rootCmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		c.SilenceErrors, c.SilenceUsage = true, true
		return agent.Usage("%v", err)
	})
}

// agentArgs validates the positional arg count, returning an agent usage error.
func agentArgs(min, max int) cobra.PositionalArgs {
	return func(c *cobra.Command, args []string) error {
		if len(args) < min || len(args) > max {
			c.SilenceErrors, c.SilenceUsage = true, true
			return agent.Usage("%s: expected %d-%d args, got %d", c.CommandPath(), min, max, len(args))
		}
		return nil
	}
}

// runAgent silences cobra output, runs fn, prints its value as JSON and normalizes errors.
func runAgent(c *cobra.Command, fn func() (any, error)) error {
	c.SilenceErrors, c.SilenceUsage = true, true
	v, err := fn()
	if err != nil {
		var ae *agent.Error
		if errors.As(err, &ae) {
			return err
		}
		return agent.Generic(err.Error())
	}
	b, err := json.Marshal(v)
	if err != nil {
		return agent.Generic(err.Error())
	}
	fmt.Println(string(b))
	return nil
}

func loadConns() ([]config.Connection, error) {
	cs, err := connection.NewManager(configManager).List()
	if err != nil {
		return nil, agent.Generic("failed to load config: " + err.Error())
	}
	return cs, nil
}

// findConn resolves q (exact, else unique substring) to a stored connection.
func findConn(cs []config.Connection, q string) (*config.Connection, error) {
	names := make([]string, len(cs))
	for i, c := range cs {
		names[i] = c.Name
	}
	n, err := agent.Resolve(names, q)
	if err != nil {
		return nil, err
	}
	for i := range cs {
		if cs[i].Name == n {
			return &cs[i], nil
		}
	}
	return nil, agent.Generic("connection vanished")
}

func resolveConn(q string) (*config.Connection, error) {
	cs, err := loadConns()
	if err != nil {
		return nil, err
	}
	return findConn(cs, q)
}

// publicConn is a connection without its password.
func publicConn(c config.Connection) map[string]any {
	return map[string]any{"name": c.Name, "type": c.Type, "host": c.Host, "port": c.Port, "database": c.Database, "username": c.Username}
}

// stdinIsTTY reports whether stdin is a terminal.
func stdinIsTTY() bool {
	return isatty.IsTerminal(os.Stdin.Fd())
}

// agentSchemas parses and validates a -s list.
func agentSchemas(v string) ([]string, error) {
	ss := parseCommaSeparatedSchemas(v)
	for _, s := range ss {
		if err := agent.ValidateIdent("schema", s); err != nil {
			return nil, err
		}
	}
	return ss, nil
}
