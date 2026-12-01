package commands

import "github.com/hudson-newey/2web-cli/src/builders/build"

func buildCommand(args []string) {
	build.BuildSolution(args)
}
