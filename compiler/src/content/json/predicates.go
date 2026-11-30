package jsonFile

import "strings"

func IsJsonFile(filePath string) bool {
	return strings.HasSuffix(filePath, ".json") || strings.HasSuffix(filePath, ".jsonc")
}
