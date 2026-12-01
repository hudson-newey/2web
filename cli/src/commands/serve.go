package commands

import devserver "github.com/hudson-newey/2web-cli/src/builders/devServer"

func serveCommand(args []string) {
	devserver.ServeSolution(args)
}
