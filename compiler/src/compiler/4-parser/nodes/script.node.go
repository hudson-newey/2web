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

func NewScriptNode(lexNodes []*lexer.LexNode) *scriptNode {
	sourceNode, err := scanners.FirstToken(lexNodes, lexeme.ScriptSource)
	if err != nil {
		panic(err)
	}

	return &scriptNode{
		lexerNodes: lexNodes,
		content:    sourceNode.Content,
	}
}

type scriptNode struct {
	lexerNodes []*lexer.LexNode
	content    string
	children   AbstractSyntaxTree
}

func (m *scriptNode) Type() string {
	return "scriptNode"
}

func (m *scriptNode) Children() AbstractSyntaxTree {
	return m.children
}

func (m *scriptNode) MarkupContent() string {
	return ""
}

func (m *scriptNode) Content(page *component.Page, _ast AbstractSyntaxTree) NodeContent {
	return NodeContent{
		HtmlContent:      page.Html,
		JsContent:        javascript.FromContent(m.content),
		CssContent:       css.NewCssFile(),
		TwoScriptContent: twoscript.NewTwoScriptFile(),
	}
}

func (m *scriptNode) AddChild(child Node) {
	m.children = append(m.children, child)
}

func (m *scriptNode) RemoveChild(child Node) {
	for i, c := range m.children {
		if c == child {
			m.children = append(m.children[:i], m.children[i+1:]...)
			return
		}
	}
}
