package pipeline

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"hudson-newey/2web/src/cli"
	preprocessor "hudson-newey/2web/src/compiler/1-preprocessor"
	lexer "hudson-newey/2web/src/compiler/2-lexer"
	validator "hudson-newey/2web/src/compiler/3-validator"
	parser "hudson-newey/2web/src/compiler/4-parser"
	"hudson-newey/2web/src/compiler/4-parser/grammar"
	"hudson-newey/2web/src/compiler/4-parser/nodes"
	templating "hudson-newey/2web/src/compiler/5-templating"
	optimizer "hudson-newey/2web/src/compiler/6-optimizer"
	"hudson-newey/2web/src/compiler/io/reader"
	"hudson-newey/2web/src/content/component"
	"hudson-newey/2web/src/content/document/devtools"
	"hudson-newey/2web/src/content/document/documentErrors"
	"hudson-newey/2web/src/filesystem"
	"hudson-newey/2web/src/models"
)

// BuildPage compiles a standalone entry point (a web page).
//
// The page content is expected to be passed in (already read from its source)
// so that the builder can support reading entry points from stdin.
func BuildPage(inputPath string, content string) (component.Page, error) {
	args := cli.GetArgs()

	// 1. Preprocess: convert markdown to HTML, expand layouts, and expand
	// partials. Fragments skip all of this because they are bare markup
	// snippets without a document structure.
	preprocessedContent := preprocessor.ProcessStaticSite(inputPath, content, true)

	pageModel := component.Page{Component: runStages(inputPath, preprocessedContent)}

	if !args.IsolatedPages {
		addRouteAssets(inputPath, &pageModel)
	}

	if args.WithFormatting {
		pageModel.Format()
	}

	// We always optimize last so that even the injected content is optimized.
	optimizer.OptimizePage(&pageModel)

	if args.HasDevTools {
		pageModel.Html.Content = devtools.InjectDevTools(pageModel.Html.Content)
	}

	// Emit the script/stylesheet tags after optimization so that assets added
	// by the optimizer (e.g. runtime styles) also get their tags emitted.
	pageModel.InjectAssetTags()

	// Compiler errors are only registered with the global error registry when
	// compiling a page. Fragment errors are propagated to the importing page
	// by the import node instead, which prevents them from being reported
	// twice.
	for _, compilerError := range pageModel.Errors.Errors {
		documentErrors.AddErrors(compilerError)
	}

	isErrorFree := pageModel.Errors.IsErrorFree()
	if !isErrorFree {
		pageModel.Html.Content = documentErrors.InjectErrors(
			pageModel.Html.Content,
			pageModel.Errors.Errors,
		)

		return pageModel, errors.New("Compiler error")
	}

	return pageModel, nil
}

// BuildFragment compiles an inlineable fragment (a .component.html file).
//
// Fragments are compiled through the exact same pipeline stages as pages,
// with all page-only behavior (layouts, partials, dev tools, optimization,
// asset tag emission) intentionally absent. The importing page is responsible
// for splicing the fragment's markup and merging its styles and scripts.
func BuildFragment(componentPath string) (component.Fragment, error) {
	absolutePath, err := filepath.Abs(componentPath)
	if err != nil {
		absolutePath = componentPath
	}

	if cachedFragment, ok := component.GetFragment(absolutePath); ok {
		return *cachedFragment, nil
	}

	fragmentContent, err := filesystem.ReadFile(componentPath)
	if err != nil {
		compilerError := models.NewError(
			"error importing file. Could not find file: '"+componentPath+"'",
			componentPath,
			lexer.StartingPosition,
		)

		// Attach the error to an empty fragment so that the importing page
		// can propagate it (the import node merges fragment errors into the
		// host's errors).
		erroredFragment := component.NewFragment()
		erroredFragment.Errors.AddError(&compilerError)

		return erroredFragment, err
	}

	fragmentModel := component.Fragment{
		Component: runStages(componentPath, string(fragmentContent)),
	}

	if !fragmentModel.Errors.IsErrorFree() {
		return fragmentModel, errors.New("Compiler error")
	}

	component.SetFragment(absolutePath, &fragmentModel)

	return fragmentModel, nil
}

// runStages is the shared compilation core. It runs the full compiler
// pipeline over a single document and has no knowledge of whether the
// document is a page or a fragment. All behavior that differs between the
// two lives in BuildPage and BuildFragment.
func runStages(inputPath string, content string) component.Component {
	args := cli.GetArgs()

	// 2. Lex
	contentReader := reader.NewReader(inputPath, content)
	lexInstance := lexer.NewLexer(contentReader)
	lexStructure := lexInstance.Execute()
	if args.VerboseLexer {
		lexer.PrintVerboseLexer(lexStructure)
	}

	// 3. Validate
	_, compilerErrors := validator.IsValid(lexStructure)

	// 4. Create AST (parser)
	ast := parser.CreateAst(lexStructure, grammar.TextRules, true)
	if args.VerboseAst {
		parser.PrintVerboseParser(ast)
	}

	// 4.5 Resolve fragment imports. This has to happen after parsing (we need
	// the AST to find the imports) and before templating (the templating
	// stage splices the resolved fragments into the document).
	resolveImports(inputPath, ast)

	// 5. Template (materialize the AST into content)
	pageModel := templating.Compile(inputPath, ast)

	for _, compilerError := range compilerErrors {
		pageModel.Errors.AddError(compilerError)
	}

	return pageModel.Component
}

// resolveImports walks the AST and compiles/attaches every imported fragment.
func resolveImports(inputPath string, ast nodes.AbstractSyntaxTree) {
	for _, node := range ast {
		if importNode, ok := node.(*nodes.ScriptImportNode); ok {
			resolveImport(inputPath, importNode)
		}

		resolveImports(inputPath, node.Children())
	}
}

func resolveImport(hostPath string, importNode *nodes.ScriptImportNode) {
	hostDirectory := filepath.Dir(hostPath)
	componentPath := filepath.Join(hostDirectory, importNode.ImportPath)

	// Check that the imported path really exists before compiling it. The
	// error is attributed to the importing document and reports the import
	// path as the user wrote it.
	if _, err := os.Stat(componentPath); err != nil {
		compilerError := models.NewError(
			fmt.Sprintf("error importing file. Could not find file: '%s'", importNode.ImportPath),
			hostPath,
			lexer.Position{},
		)

		erroredFragment := component.NewFragment()
		erroredFragment.Errors.AddError(&compilerError)

		resolvedFragment := erroredFragment
		importNode.Resolved = &resolvedFragment
		return
	}

	// If compiling the fragment fails (e.g. it contains compiler errors),
	// BuildFragment attaches the errors to the returned fragment model. The
	// import node propagates fragment errors to the importing page during
	// templating.
	fragmentModel, _ := BuildFragment(componentPath)

	resolvedFragment := fragmentModel
	importNode.Resolved = &resolvedFragment
}
