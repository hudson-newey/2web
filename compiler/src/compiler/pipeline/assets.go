package pipeline

import (
	"fmt"
	"path/filepath"

	"hudson-newey/2web/src/content/component"
	"hudson-newey/2web/src/content/css"
	"hudson-newey/2web/src/content/javascript"
	"hudson-newey/2web/src/filesystem"
)

// Adds "route assets" to a page: a __style.css sidecar file and/or a
// __script.ts (or __script.js) sidecar file that sit next to the page.
//
// Note that this is a page-only concern: fragments are inlineable snippets
// and do not form routes, so they don't pick up route assets.
func addRouteAssets(inputPath string, pageModel *component.Page) {
	// To find the sidecar files, we remove the complete file name from the
	// file path so that only the directory remains, and then we append the
	// sidecar file name.
	directory := filepath.Dir(inputPath)

	routeCssFile := fmt.Sprintf("%s/__style.css", directory)
	if file, err := filesystem.ReadFile(routeCssFile); err == nil {
		cssFile := css.FromContent(string(file))
		pageModel.AddStyle(cssFile)
	}

	// You can only have a single script file per route, so we check for both
	// __script.js and __script.ts, and add them if they exist.
	// TODO: This should probably expand when we add support for other
	// scripting languages.
	routeTsFile := fmt.Sprintf("%s/__script.ts", directory)
	if file, err := filesystem.ReadFile(routeTsFile); err == nil {
		tsFile := javascript.FromContent(string(file))
		pageModel.AddScript(tsFile)
	} else {
		routeJsFile := fmt.Sprintf("%s/__script.js", directory)
		if file, err := filesystem.ReadFile(routeJsFile); err == nil {
			jsFile := javascript.FromContent(string(file))
			pageModel.AddScript(jsFile)
		}
	}
}
