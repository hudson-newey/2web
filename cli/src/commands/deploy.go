package commands

import "github.com/hudson-newey/2web-cli/src/deploy"

func deployCommand(programName string, command string, args []string) {
	deploy.DeploySolution(programName, command, args)
}
