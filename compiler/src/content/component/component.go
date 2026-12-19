package component

import (
	"hudson-newey/2web/src/content"
	"hudson-newey/2web/src/content/css"
	"hudson-newey/2web/src/content/html"
	"hudson-newey/2web/src/content/javascript"
	twoscript "hudson-newey/2web/src/content/twoScript"
	"strings"
)

// Component is the base build result of every compilation unit.
//
// There are two kinds of components:
//
//   - Pages are standalone entry points. They are indexed by the builder and
//     become output files that a browser can navigate to.
//   - Fragments are inlineable units of markup (compiled from .component.html
//     files). They never become output files themselves and only exist by
//     being spliced into the page that imports them.
//
// Everything on this base model is shared between both kinds. Behavior that
// only applies to one kind should live on the Page or Fragment types (or in
// the pipeline), not here.
type Component struct {
	InputPath  string
	Html       *html.HTMLFile
	TwoScript  []*twoscript.TwoScriptFile
	JavaScript []*javascript.JSFile
	Css        []*css.CSSFile
	Assets     []*content.BinaryFile
	Errors     *ComponentErrors
}

func newComponent() Component {
	return Component{
		Html:       html.FromContent(""),
		TwoScript:  []*twoscript.TwoScriptFile{},
		JavaScript: []*javascript.JSFile{},
		Css:        []*css.CSSFile{},
		Assets:     []*content.BinaryFile{},
		Errors:     &ComponentErrors{},
	}
}

func (model *Component) SetContent(content string) {
	model.Html.Content = content
}

func (model *Component) SetHtmlContent(htmlFile *html.HTMLFile) {
	model.Html = htmlFile
}

// Adds a two script (reactive script) file to the component model.
func (model *Component) AddTwoScript(tsFile *twoscript.TwoScriptFile) {
	model.TwoScript = append(model.TwoScript, tsFile)
}

// Adds a JavaScript file to the component model.
//
// Note that this does not inject a "<script>" tag into the markup. Emitting
// the script tags is the responsibility of the page materialization step
// (see Page.InjectAssetTags) so that fragments can collect scripts without
// emitting tags that would be duplicated by the importing page.
func (model *Component) AddScript(jsFile *javascript.JSFile) {
	if strings.TrimSpace(jsFile.Content) == "" {
		return
	}

	model.JavaScript = append(model.JavaScript, jsFile)
}

// Adds a stylesheet to the component model.
//
// Like AddScript, this does not inject a "<link>" tag into the markup. See
// AddScript for the reasoning.
func (model *Component) AddStyle(cssFile *css.CSSFile) {
	if strings.TrimSpace(cssFile.Content) == "" {
		return
	}

	model.Css = append(model.Css, cssFile)
}

// Adds an asset (binary file) to the component model.
// This is an escape hatch for adding binary or unrecognized formats to the
// output assets, and a smell that the compiler cannot correctly handle the
// file type and perform necessary optimizations/transpilation/etc.
func (model *Component) AddAsset(binaryFile *content.BinaryFile) {
	model.Assets = append(model.Assets, binaryFile)
}

func (model *Component) Format() {
	if model.Html != nil {
		model.Html.Format()
	}

	for _, jsFile := range model.JavaScript {
		jsFile.Format()
	}

	for _, cssFile := range model.Css {
		cssFile.Format()
	}
}
