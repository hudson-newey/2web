package assets

import (
	jsonFile "hudson-newey/2web/src/content/json"
	"hudson-newey/2web/src/content/pdf"
	"hudson-newey/2web/src/content/txt"
	"hudson-newey/2web/src/content/wasm"
	"hudson-newey/2web/src/content/xml"
)

// Some assets should be passed through without modification.
// Some assets like images DO NOT go through this pipeline and instead have
// their own content model so we can do neat things like compression and file
// type conversion.
//
// TODO: run XML/JSON through optimizers.
func IsStaticAsset(filePath string) bool {
	return false ||
		wasm.IsWasmFile(filePath) ||
		pdf.IsPdfFile(filePath) ||

		// Most browsers treat .txt files as plain text, meaning that they can be
		// rendered natively.
		// Therefore, I treat them as markup files.
		txt.IsTxtFile(filePath) ||

		// Most browsers can render xml natively, therefore, we treat them as markup
		// files.
		// Additionally, because XML is commonly used as data transfer, we
		// should start minifying / optimizing xml content.
		xml.IsXmlFile(filePath) ||

		// A json file does not go through the asset passthrough since we might
		// want to start minifying in the future.
		jsonFile.IsJsonFile(filePath)
}
