package builder

import (
	"hudson-newey/2web/src/content/assets"
	"hudson-newey/2web/src/content/page"
)

func BuildToPage(inputPath string, isFullPage bool) (page.Page, error) {
	data := getContent(inputPath)

	if assets.IsStaticAsset(inputPath) {
		return buildFromBinary(inputPath, data, isFullPage)
	} else {
		return buildFromString(inputPath, string(data), isFullPage)
	}
}
