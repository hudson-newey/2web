package assetOptimization

import "hudson-newey/2web/src/content/component"

func OptimizeAssets(page *component.Page) {
	compressImages(page)
}
