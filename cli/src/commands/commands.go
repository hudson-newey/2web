package commands

import (
	"fmt"
	"os"

	"github.com/hudson-newey/2web-cli/src/packages"
	"github.com/hudson-newey/2web/_shared/logger"
)

func ProcessInvocation(args []string) {
	programName := args[0]
	argsLen := len(args)

	if argsLen < 2 {
		errorMsg := fmt.Sprintf("invalid arguments:\n\texpected: %s <command> [arguments]", programName)
		logger.PrintError(errorMsg)
	}

	command := os.Args[1]

	if command == "new" || command == "n" {
		newCommand(programName, command, args)
		return
	}

	if command == "help" || command == "--help" {
		printHelpDocs()
		return
	}

	if command == "version" || command == "--version" {
		printVersion()
		return
	}

	// all commands below this point must be run in an npm project
	if !packages.HasPackageJson() {
		logger.PrintWarning("you are running the 2web cli in a directory that does not have a package.json. This may result in unpredictable state.")
	}

	switch command {
	case "generate", "g":
		generateCommand(programName, command, args)
	case "template", "t":
		templateCommand(programName, command, args)
	case "install", "i":
		installCommand(programName, command, args)
	case "doctor":
		doctorCommand(programName, command, args)
	case "database", "db":
		dbCommand(programName, command, args)
	case "serve", "s":
		serveCommand(args)
	case "build", "b":
		buildCommand(args)
	case "lint", "l":
		lintCommand(args)
	case "format", "f":
		formatCommand(args)
	case "test":
		testCommand(args)
	case "deploy":
		deployCommand(programName, command, args)
	default:
		printUnknownCommand(command)
	}
}

func printUnknownCommand(command string) {
	errorMsg := fmt.Sprintf("unrecognized command: '%s'", command)
	logger.PrintError(errorMsg)
}
