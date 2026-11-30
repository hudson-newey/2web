package assets

import (
	"hudson-newey/2web/src/content/html"
	"hudson-newey/2web/src/content/markdown"
)

// An entry point (webpage) for a user navigation.
// These pages are indexable and will be visitable in the final build.
func IsPageFile(filePath string) bool {
	if IsComponent(filePath) {
		return false
	}

	return html.IsHtmlFile(filePath) || markdown.IsMarkdownFile(filePath)
}
