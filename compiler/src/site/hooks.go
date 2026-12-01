package site

import (
	"hudson-newey/2web/src/cli"
	debugjson "hudson-newey/2web/src/site/debug.json"
	robotstxt "hudson-newey/2web/src/site/robots.txt"
	sitemapxml "hudson-newey/2web/src/site/sitemap.xml"
	"slices"
)

func AfterAll() {
	paths := GetSitePaths()

	containsSitemap := slices.Contains(paths, "sitemap.xml")
	if !containsSitemap {
		sitemapxml.GenerateSitemap(paths)
	}

	containsRobotsTxt := slices.Contains(paths, "robots.txt")
	if !containsRobotsTxt {
		robotstxt.GenerateRobotsTxt()
	}

	// We don't want to publish debug info to production as it might contain
	// sensitive information about the source code.
	if !cli.GetArgs().IsProd {
		debugjson.GenerateDebugJson()
	}
}

func BeforeEach(outputPath string) {
	registerSitePage(outputPath)
}
