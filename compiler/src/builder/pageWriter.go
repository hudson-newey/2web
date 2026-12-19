package builder

import (
	"hudson-newey/2web/src/builder/cache"
	"hudson-newey/2web/src/cli"
	"hudson-newey/2web/src/compiler/pipeline"
	"hudson-newey/2web/src/content/assets"
	"hudson-newey/2web/src/content/component"
	"hudson-newey/2web/src/site"
)

// Writes an entry point to the output path.
func compileAndWritePage(inputPath string, outputPath string) {
	args := cli.GetArgs()
	cacheDisabled := args.DisableCache
	production := args.IsProd

	site.BeforeEach(outputPath)

	// We keep a record of the last modified time of all recent input files, so
	// that we can skip re-compiling source files that have not changed.
	//
	// We have to pass in the output path so that we can validate that the output
	// file wasn't deleted by the user or an external process.
	//
	// Additionally, production build speeds should be concerned with
	// correctness instead of build speed.
	// We therefore, skip the build cache if we are building for production, so
	// that cache errors are (almost) impossible in production builds.
	//
	// Additionally, production builds have some additional processing that dev
	// builds do not.
	// Therefore, our method of checking modified times does not work if the
	// build output is different.
	if !cacheDisabled && !production {
		hasCached := cache.IsCached(inputPath, outputPath)
		if hasCached {
			cli.PrintBuildLog("\t- " + inputPath + " \033[36m(cached)\033[0m")
			return
		}
	}

	data := getContent(inputPath)

	var compiledPage component.Page
	var err error
	if assets.IsStaticAsset(inputPath) {
		compiledPage = buildFromBinary(inputPath, data)
	} else {
		compiledPage, err = pipeline.BuildPage(inputPath, string(data))
	}

	if err != nil && production {
		// Compiler errors should not be ignored in production builds, otherwise, we
		// start shipping compiler errors to end users, which does not look good.
		cli.HardError("Build failed for " + inputPath)
	}

	compiledPage.WriteHtml(outputPath)

	if err == nil {
		if cacheDisabled {
			cli.PrintBuildLog("\t- " + inputPath)
		} else {
			cli.PrintBuildLog("\t- " + inputPath + " \033[33m(MODIFIED)\033[0m")
			cache.CacheAsset(inputPath, outputPath)
		}
	} else {
		cli.PrintBuildLog("\t- " + inputPath + " \033[31m(ERROR)\033[0m")
	}
}
