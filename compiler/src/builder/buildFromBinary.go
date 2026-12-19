package builder

import (
	"hudson-newey/2web/src/content"
	"hudson-newey/2web/src/content/assets"
	"hudson-newey/2web/src/content/component"
)

// Wraps a static asset (wasm, pdf, txt, xml, json) into a page model so that
// the asset is copied to the output path when the page is written.
func buildFromBinary(inputPath string, data []byte) component.Page {
	if assets.IsStaticAsset(inputPath) {
		return buildStaticAsset(inputPath, data)
	}

	compiledPage := component.NewPage()
	compiledPage.Html.AddContent("[Unsupported Binary Format]")

	return compiledPage
}

func buildStaticAsset(inputPath string, data []byte) component.Page {
	pageModel := component.NewPage()
	var file content.BinaryFile = assets.FromContent(inputPath, data)

	pageModel.AddAsset(&file)

	return pageModel
}
