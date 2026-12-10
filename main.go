package main

import (
	"os"

	"dbear/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(cmd.HandleError(err))
	}
}

