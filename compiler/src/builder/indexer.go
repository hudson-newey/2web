package builder

import (
	"hudson-newey/2web/src/content/assets"
	"os"
	"strings"
)

func indexPages(inputPath string) []string {
	dirInputPath := inputPath
	if !strings.HasSuffix(inputPath, string(os.PathSeparator)) {
		dirInputPath += string(os.PathSeparator)
	}

	totalFiles := []string{}
	currentDirFiles, err := os.ReadDir(inputPath)
	if err != nil {
		panic(err)
	}

	for _, file := range currentDirFiles {
		if file.IsDir() {
			totalFiles = append(totalFiles, indexPages(dirInputPath+file.Name())...)
		} else {
			fileName := file.Name()

			// TODO: Instead of copying all files, we should only copy files that
			// are referenced/linked directly/indirectly from markdown files.
			shouldPreserve := assets.IsPageFile(fileName) || assets.IsStaticAsset(fileName)

			if shouldPreserve {
				totalFiles = append(totalFiles, dirInputPath+fileName)
			}
		}
	}

	return totalFiles
}
