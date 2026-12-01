package builder

import (
	"hudson-newey/2web/src/content"
	"hudson-newey/2web/src/content/assets"
	"hudson-newey/2web/src/content/page"
)

func buildFromBinary(
	inputPath string,
	data []byte,
	isFullPage bool,
) (page.Page, error) {
	if assets.IsStaticAsset(inputPath) {
		return buildStaticAsset(inputPath, data)
	}

	compiledPage := page.NewPage()
	compiledPage.Html.AddContent("[Unsupported Binary Format]")

	return compiledPage, nil
}

func buildStaticAsset(inputPath string, data []byte) (page.Page, error) {
	pageModel := page.NewPage()
	var file content.BinaryFile = assets.FromContent(inputPath, data)

	pageModel.AddAsset(&file)

	return pageModel, nil
}
