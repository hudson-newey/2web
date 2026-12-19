package nodes

import (
	"hudson-newey/2web/src/content/component"
	"hudson-newey/2web/src/content/css"
	"hudson-newey/2web/src/content/html"
	"hudson-newey/2web/src/content/javascript"
	twoscript "hudson-newey/2web/src/content/twoScript"
)

type nodeType = string

type Node interface {
	Type() nodeType
	// Basic content that is expanded on the first-pass compilation
	MarkupContent() string
	// Second-pass content passing that requires the entire document present
	Content(page *component.Page, ast AbstractSyntaxTree) NodeContent
	Children() AbstractSyntaxTree

	AddChild(child Node)
	RemoveChild(child Node)
}

type NodeContent struct {
	// Overwrites all html of the existing page
	HtmlContent      *html.HTMLFile
	JsContent        *javascript.JSFile
	CssContent       *css.CSSFile
	TwoScriptContent *twoscript.TwoScriptFile
}
