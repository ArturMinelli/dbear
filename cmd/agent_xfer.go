package cmd

import (
	"os"

	"dbear/internal/agent"
	"dbear/internal/config"
	"dbear/internal/transfer"

	"github.com/spf13/cobra"
)

var assumeYes bool

func init() {
	dumpCmd.Flags().BoolVar(&assumeYes, "yes", false, "non-interactive: allow overwriting the output file")
	transferCmd.Flags().BoolVar(&assumeYes, "yes", false, "non-interactive: confirm the transfer (required with args)")
}

// needTTY makes the interactive no-arg forms fail fast instead of hanging without a terminal.
func needTTY(c *cobra.Command) error {
	if !stdinIsTTY() || assumeYes {
		c.SilenceErrors, c.SilenceUsage = true, true
		return agent.Usage("interactive mode needs a tty and no --yes; pass connection names, see `dbear help agent`")
	}
	return nil
}

func scrubErr(err error, cs ...*config.Connection) error {
	if err == nil {
		return nil
	}
	var pw []string
	for _, c := range cs {
		pw = append(pw, c.Password)
	}
	return agent.Generic(agent.Scrub(err.Error(), pw...))
}

func agentDump(c *cobra.Command, args []string) error {
	return runAgent(c, func() (any, error) {
		if dumpOutputPath == "" {
			return nil, agent.Usage("-o FILE is required")
		}
		if err := agent.ValidatePath(dumpOutputPath); err != nil {
			return nil, err
		}
		schemas, err := agentSchemas(dumpSchemas)
		if err != nil {
			return nil, err
		}
		x, err := resolveConn(args[0])
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(dumpOutputPath); err == nil && !assumeYes {
			return nil, agent.Usage("%s exists; pass --yes to overwrite", dumpOutputPath)
		}
		data, err := transfer.DumpContext(c.Context(), *x, schemas)
		if err != nil {
			return nil, scrubErr(err, x)
		}
		if err := os.WriteFile(dumpOutputPath, data, 0600); err != nil {
			return nil, agent.Generic(err.Error())
		}
		return map[string]any{"ok": true, "connection": x.Name, "path": dumpOutputPath, "bytes": len(data)}, nil
	})
}

func agentTransfer(c *cobra.Command, args []string) error {
	return runAgent(c, func() (any, error) {
		if len(args) != 2 {
			return nil, agent.Usage("transfer needs <src> <dst>")
		}
		if !assumeYes {
			return nil, agent.Usage("transfer overwrites the destination; pass --yes to confirm")
		}
		schemas, err := agentSchemas(transferSchemas)
		if err != nil {
			return nil, err
		}
		cs, err := loadConns()
		if err != nil {
			return nil, err
		}
		src, err := findConn(cs, args[0])
		if err != nil {
			return nil, err
		}
		dst, err := findConn(cs, args[1])
		if err != nil {
			return nil, err
		}
		if src.Name == dst.Name {
			return nil, agent.Usage("source and destination are the same connection")
		}
		if err := transfer.ValidateDestination(*dst); err != nil {
			return nil, agent.Refused("%v", err)
		}
		if src.Type != dst.Type {
			return nil, agent.Usage("source and destination must be the same type (%s vs %s)", src.Type, dst.Type)
		}
		if err := transfer.TransferContext(c.Context(), *src, *dst, schemas); err != nil {
			return nil, scrubErr(err, src, dst)
		}
		return map[string]any{"ok": true, "source": src.Name, "destination": dst.Name}, nil
	})
}
