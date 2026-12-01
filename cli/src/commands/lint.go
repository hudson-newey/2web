package commands

import "github.com/hudson-newey/2web-cli/src/builders/lint"

func lintCommand(args []string) {
	lint.LintSolution(args)
}
