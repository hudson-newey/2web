package runtimeOptimization

import (
	"hudson-newey/2web/src/content/component"
)

func InjectRuntimeOptimizations(page *component.Page) {
	injectContainerOptimizations(page)
}
