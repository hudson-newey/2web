package commands

import "github.com/hudson-newey/2web-cli/src/builders/test"

func testCommand(args []string) {
	test.TestSolution(args)
}
