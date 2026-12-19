package nodes

import (
	"fmt"
	"strings"

	lexer "hudson-newey/2web/src/compiler/2-lexer"
	"hudson-newey/2web/src/compiler/2-lexer/lexeme"
	"hudson-newey/2web/src/compiler/4-parser/scanners"
	"hudson-newey/2web/src/content/component"
	"hudson-newey/2web/src/content/css"
	"hudson-newey/2web/src/content/html"
	"hudson-newey/2web/src/content/javascript"
	twoscript "hudson-newey/2web/src/content/twoScript"
	"regexp"
)

// import importName from "importPath";
func NewscriptImportNode(lexNodes []*lexer.LexNode) *ScriptImportNode {
	importNameNode, err := scanners.NthToken(lexNodes, lexeme.CompiledScriptSource, 1)
	importNameNode.Content = strings.TrimSpace(importNameNode.Content)
	if err != nil {
		panic(err)
	}

	importPathNode, err := scanners.NthToken(lexNodes, lexeme.CompiledScriptSource, 2)
	quoteRe := regexp.MustCompile(`"(.*?)"`)
	importPathNode.Content = quoteRe.FindAllStringSubmatch(importPathNode.Content, -1)[0][1]
	if err != nil {
		panic(err)
	}

	return &ScriptImportNode{
		ImportName: strings.TrimSpace(importNameNode.Content),
		ImportPath: strings.TrimSpace(importPathNode.Content),
	}
}

// ScriptImportNode represents a fragment import statement inside of a
// "<script compiled>" block.
//
// The node itself is pure data: resolving and compiling the imported fragment
// is performed by the pipeline (which attaches the compiled fragment to the
// Resolved field), and this node only splices the resolved markup into the
// importing document during templating.
type ScriptImportNode struct {
	// The alias that the import was given.
	// The fragment is spliced into the document everywhere the selector
	// "<ImportName />" appears.
	ImportName string

	// The path of the imported fragment, relative to the importing document.
	ImportPath string

	// The compiled fragment, attached by the pipeline's import resolution
	// step before templating runs.
	Resolved *component.Fragment

	children AbstractSyntaxTree
}

func (m *ScriptImportNode) Type() string {
	return "importNode"
}

func (m *ScriptImportNode) Children() AbstractSyntaxTree {
	return m.children
}

func (m *ScriptImportNode) MarkupContent() string {
	return ""
}

func (m *ScriptImportNode) Content(page *component.Page, _ast AbstractSyntaxTree) NodeContent {
	if m.Resolved == nil {
		// The pipeline did not resolve this import. This should never happen
		// (the pipeline resolves every import before templating), but we
		// fail soft by leaving the document untouched.
		return emptyNodeContent()
	}

	// Replace all of the selectors with the compiled fragment's content.
	selector := fmt.Sprintf("<%s />", m.ImportName)
	HtmlContent := strings.ReplaceAll(page.Html.Content, selector, m.Resolved.Html.Content)

	// Propagate the fragment's compiler errors to the importing document.
	// Note that this does not register the errors globally (see
	// ComponentErrors); the pipeline registers errors globally once, when
	// compiling a page.
	page.Errors.MergeErrors(m.Resolved.Errors)

	return NodeContent{
		HtmlContent:      html.FromContent(HtmlContent),
		JsContent:        javascript.FromContent(joinJsContents(m.Resolved.JavaScript)),
		CssContent:       css.FromContent(joinCssContents(m.Resolved.Css)),
		TwoScriptContent: twoscript.FromContent(joinTwoScriptContents(m.Resolved.TwoScript)),
	}
}

func (m *ScriptImportNode) AddChild(child Node) {
	m.children = append(m.children, child)
}

func (m *ScriptImportNode) RemoveChild(child Node) {
	for i, c := range m.children {
		if c == child {
			m.children = append(m.children[:i], m.children[i+1:]...)
			return
		}
	}
}

func emptyNodeContent() NodeContent {
	return NodeContent{
		HtmlContent:      html.FromContent(""),
		JsContent:        javascript.NewJsFile(),
		CssContent:       css.NewCssFile(),
		TwoScriptContent: twoscript.NewTwoScriptFile(),
	}
}

func joinJsContents(files []*javascript.JSFile) string {
	var contentSb strings.Builder
	for _, file := range files {
		contentSb.WriteString(file.Content)
	}

	return contentSb.String()
}

func joinCssContents(files []*css.CSSFile) string {
	var contentSb strings.Builder
	for _, file := range files {
		contentSb.WriteString(file.Content)
	}

	return contentSb.String()
}

func joinTwoScriptContents(files []*twoscript.TwoScriptFile) string {
	var contentSb strings.Builder
	for _, file := range files {
		contentSb.WriteString(file.Content)
	}

	return contentSb.String()
}
