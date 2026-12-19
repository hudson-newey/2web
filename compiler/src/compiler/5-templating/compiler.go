package templating

import (
	"hudson-newey/2web/src/compiler/4-parser/nodes"
	"hudson-newey/2web/src/content/component"
	"hudson-newey/2web/src/content/txt"
	"os"
)

// Compile materializes a parsed AST into a component model.
//
// This stage is intentionally single-document: it has no knowledge of whether
// the document is a page or a fragment, and it never reads other files.
// Multi-file concerns (fragment imports, route assets, optimization) are
// handled by the pipeline.
func Compile(filePath string, parsedAst nodes.AbstractSyntaxTree) component.Page {
	// Raw text files should be returned without modification since they are
	// "raw" data formats.
	// Adding additional functionality on top of these formats is nonsensical
	// and would only increase the surface for bugs.
	if txt.IsTxtFile(filePath) {
		fileContent, _ := os.ReadFile(filePath)
		pageModel := component.NewPage()
		pageModel.SetContent(string(fileContent))
		return pageModel
	}

	pageModel := component.NewPage()
	pageModel.InputPath = filePath

	// Main part of the compiler where we recurse the constructed AST
	recurseAstMarkup(&pageModel, parsedAst)
	recurseAst(&pageModel, parsedAst, parsedAst)

	return pageModel
}

func recurseAstMarkup(page *component.Page, parsedAst nodes.AbstractSyntaxTree) {
	// First pass to establish page content
	// We need this so that when we get to ast nodes that replace page content,
	// it has the full page context.
	for _, node := range parsedAst {
		markupContent := node.MarkupContent()
		page.SetContent(page.Html.Content + markupContent)

		recurseAstMarkup(page, node.Children())
	}
}

func recurseAst(page *component.Page, rootAst nodes.AbstractSyntaxTree, parsedAst nodes.AbstractSyntaxTree) {
	// Second pass reactive content
	//
	// Note that the root AST is passed down explicitly instead of being read
	// from a package level variable. The pipeline compiles fragments
	// recursively, so a package level variable would be clobbered by nested
	// compilations.
	for _, node := range parsedAst {
		nodeContent := node.Content(page, rootAst)
		page.SetContent(nodeContent.HtmlContent.Content)
		page.AddStyle(nodeContent.CssContent)
		page.AddScript(nodeContent.JsContent)
		page.AddTwoScript(nodeContent.TwoScriptContent)

		recurseAst(page, rootAst, node.Children())
	}
}
