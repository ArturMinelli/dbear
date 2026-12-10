package cmd

import (
	"fmt"
	"time"

	"dbear/internal/agent"

	"github.com/spf13/cobra"
)

var (
	schemaTable  string
	queryWrite   bool
	queryLimit   int
	queryTimeout int
)

var agentHelpCmd = &cobra.Command{
	Use:   "agent",
	Short: "Show the non-interactive (agent) command reference",
	Args:  cobra.NoArgs,
	Run:   func(cmd *cobra.Command, args []string) { fmt.Println(agent.HELP) },
}

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List connections as JSON (no passwords)",
	Args:  agentArgs(0, 0),
	RunE: func(c *cobra.Command, args []string) error {
		return runAgent(c, func() (any, error) {
			cs, err := loadConns()
			out := []map[string]any{}
			for _, x := range cs {
				out = append(out, publicConn(x))
			}
			return out, err
		})
	},
}

var resolveCmd = &cobra.Command{
	Use:   "resolve <name>",
	Short: "Resolve a connection name (exact, else unique substring) as JSON",
	Args:  agentArgs(1, 1),
	RunE: func(c *cobra.Command, args []string) error {
		return runAgent(c, func() (any, error) {
			x, err := resolveConn(args[0])
			if err != nil {
				return nil, err
			}
			return publicConn(*x), nil
		})
	},
}

var schemaCmd = &cobra.Command{
	Use:   "schema <conn> [--table T]",
	Short: "Print tables and columns as JSON",
	Args:  agentArgs(1, 1),
	RunE: func(c *cobra.Command, args []string) error {
		return runAgent(c, func() (any, error) {
			if schemaTable != "" {
				if err := agent.ValidateIdent("table", schemaTable); err != nil {
					return nil, err
				}
			}
			x, err := resolveConn(args[0])
			if err != nil {
				return nil, err
			}
			t, err := agent.Schema(c.Context(), *x, schemaTable, 30*time.Second)
			if err != nil {
				return nil, err
			}
			return map[string]any{"tables": t}, nil
		})
	},
}

var queryCmd = &cobra.Command{
	Use:   `query <conn> "<sql>" [--write] [--limit N] [--timeout SECS]`,
	Short: "Run one SQL statement, JSON result (read-only unless --write)",
	Args:  agentArgs(2, 2),
	RunE: func(c *cobra.Command, args []string) error {
		return runAgent(c, func() (any, error) {
			if queryLimit < 1 || queryTimeout < 1 {
				return nil, agent.Usage("--limit and --timeout must be >= 1")
			}
			x, err := resolveConn(args[0])
			if err != nil {
				return nil, err
			}
			return agent.Query(c.Context(), *x, args[1], queryWrite, queryLimit, time.Duration(queryTimeout)*time.Second)
		})
	},
}

func init() {
	schemaCmd.Flags().StringVar(&schemaTable, "table", "", "only this table")
	queryCmd.Flags().BoolVar(&queryWrite, "write", false, "allow one write statement (default read-only)")
	queryCmd.Flags().IntVar(&queryLimit, "limit", 1000, "max rows returned")
	queryCmd.Flags().IntVar(&queryTimeout, "timeout", 30, "timeout in seconds")
	rootCmd.AddCommand(agentHelpCmd, lsCmd, resolveCmd, schemaCmd, queryCmd)
	def := rootCmd.HelpFunc()
	rootCmd.SetHelpFunc(func(c *cobra.Command, a []string) {
		if c == agentHelpCmd {
			fmt.Println(agent.HELP)
			return
		}
		def(c, a)
	})
}
