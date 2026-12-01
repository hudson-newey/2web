package commands

import "github.com/hudson-newey/2web-cli/src/builders/format"

func formatCommand(args []string) {
	format.FormatSolution(args)
}
