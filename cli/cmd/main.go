package main

import (
	"os"

	cli "github.com/jorgecabrera/cobre-cli/cli"
)

func main() {
	root := cli.NewRootCommand()
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
