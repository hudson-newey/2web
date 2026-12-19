package component

import (
	"fmt"
	"hudson-newey/2web/src/cli"
	"hudson-newey/2web/src/content/document"
	"hudson-newey/2web/src/filesystem"
)

// Page is a standalone entry point (a web page).
// These are indexed by the builder and become output files that a browser can
// navigate to.
type Page struct {
	Component
}

func NewPage() Page {
	return Page{Component: newComponent()}
}

// Injects the "<script>" and "<link>" tags for all scripts and stylesheets
// collected on the page model.
//
// This is a page materialization step (and intentionally not part of
// AddScript/AddStyle) so that:
//
//   - fragments can collect scripts and styles without emitting tags into
//     their markup (the importing page emits them once, in its head), and
//   - assets added late in the pipeline (e.g. by the optimizer) still get
//     their tags emitted.
//
// The tags are injected at the top of the head element so that they can be
// discovered as soon as possible and begin fetching/parsing.
func (model *Page) InjectAssetTags() {
	for _, cssFile := range model.Css {
		injectedContent := fmt.Sprintf("<link rel=\"stylesheet\" href=\"%s\" />\n", cssFile.FileName())
		model.Html.Content = document.InjectContent(model.Html.Content, injectedContent, document.HeadTop)
	}

	for _, jsFile := range model.JavaScript {
		// Adds a "<script src=></script>" tag to the html document to load the
		// js file.
		// If the JavaScript is not lazy loaded, we want to eagerly evaluate it
		// by not using the "async" keyword.
		// Note that this will delay the initial page load times because all of
		// the JavaScript will be blocking.
		//
		// Note that we include a new line character after every import to make
		// them easier to read in a development environment.
		// These new line characters will be removed when building for
		// production.
		//
		// Note that the script is still deferred because it is using
		// type="module". I have purposely done this so that the programmer
		// doesn't have to deal with differing import formats when using
		// eager/lazy scripting. Eager/lazy loading should be an implementation
		// detail transparent to the programmer.
		// This also allows the user to reference DOM elements in their scripts
		// without any iife or any other related hackery.
		injectedContent := fmt.Sprintf(`<script type="module" src="%s"></script>%s`, jsFile.FileName(), "\n")

		// While normal (non-module type) scripts block DOM AST construction,
		// because 2Web uses async + module type scripts, execution is deferred
		// until the DOM has been constructed.
		model.Html.Content = document.InjectContent(model.Html.Content, injectedContent, document.HeadTop)
	}
}

// Writes the page (and all of its lazy loaded assets like CSS and JavaScript)
// to the output path.
func (model *Page) WriteHtml(filePath string) {
	write(model.Html.Content, filePath)
	model.WriteAssets()
}

// Writes assets like CSS and JavaScript to their lazy loaded modules
func (model *Page) WriteAssets() {
	for _, file := range model.Css {
		write(file.RawContent(), file.OutputPath())
	}

	for _, file := range model.JavaScript {
		write(file.RawContent(), file.OutputPath())
	}

	for _, file := range model.Assets {
		derefFile := *file
		writeBinary(derefFile.Data(), derefFile.OutputPath())
	}
}

func write(content string, outputPath string) {
	// Make sure that the file's content ends in a newline so that it is POSIX
	// compliant.
	content += "\n"

	if cli.GetArgs().ToStdout {
		fmt.Println(content)
	} else {
		filesystem.WriteFile([]byte(content), outputPath)
	}
}

func writeBinary(content []byte, outputPath string) {
	if cli.GetArgs().ToStdout {
		fmt.Println(string(content))
	} else {
		filesystem.WriteFile(content, outputPath)
	}
}
