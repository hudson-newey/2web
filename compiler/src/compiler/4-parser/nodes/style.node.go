package nodes

import (
	lexer "hudson-newey/2web/src/compiler/2-lexer"
	"hudson-newey/2web/src/compiler/2-lexer/lexeme"
	"hudson-newey/2web/src/compiler/4-parser/scanners"
	"hudson-newey/2web/src/content/component"
	"hudson-newey/2web/src/content/css"
	"hudson-newey/2web/src/content/javascript"
	twoscript "hudson-newey/2web/src/content/twoScript"
)

func NewStyleNode(lexNodes []*lexer.LexNode) *styleNode {
	sourceNode, err := scanners.FirstToken(lexNodes, lexeme.StyleSource)
	if err != nil {
		panic(err)
	}

	return &styleNode{
		lexerNodes: lexNodes,
		content:    sourceNode.Content,
	}
}

type styleNode struct {
	lexerNodes []*lexer.LexNode
	content    string
	children   AbstractSyntaxTree
}

func (m *styleNode) Type() string {
	return "StyleNode"
}

func (m *styleNode) Children() AbstractSyntaxTree {
	return m.children
}

func (m *styleNode) MarkupContent() string {
	return ""
}

func (m *styleNode) Content(page *component.Page, _ast AbstractSyntaxTree) NodeContent {
	return NodeContent{
		HtmlContent:      page.Html,
		JsContent:        javascript.NewJsFile(),
		CssContent:       css.FromContent(m.content),
		TwoScriptContent: twoscript.NewTwoScriptFile(),
	}
}

func (m *styleNode) AddChild(child Node) {
	m.children = append(m.children, child)
}

func (m *styleNode) RemoveChild(child Node) {
	for i, c := range m.children {
		if c == child {
			m.children = append(m.children[:i], m.children[i+1:]...)
			return
		}
	}
}
