package robotstxt

import (
	"hudson-newey/2web/src/cli"
	"hudson-newey/2web/src/content/txt"
)

// The final newline is intentional so that the file is POSIX compliant.
const defaultRobotsTxtContent = `User-agent: *
Disallow:
`

func GenerateRobotsTxt() {
	file := txt.TxtFile{}
	file.AddContent(defaultRobotsTxtContent)

	outputDirectory := cli.GetArgs().OutputPath
	if outputDirectory[len(outputDirectory)-1] != '/' {
		outputDirectory += "/"
	}
	outputFilePath := outputDirectory + "robots.txt"

	file.WriteAssets(outputFilePath)
}
