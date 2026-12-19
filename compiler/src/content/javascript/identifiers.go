package javascript

import (
	"fmt"
	"sync/atomic"

	"hudson-newey/2web/src/constants"
)

const JsFunctionNamespace string = constants.CompilerNamespace + "func_"
const JsVarNamespace string = constants.CompilerNamespace + "var_"
const JsElementNamespace string = "data-" + constants.CompilerNamespace + "element_"

const ValueVar string = constants.CompilerNamespace + "value"

// The build pool compiles pages in parallel, so the id counter has to be
// atomic. A plain increment would be a data race and could hand out the same
// id twice, which would create colliding variable names in the generated
// JavaScript.
var nextNodeId atomic.Uint64

func CreateJsFunctionName() string {
	functionName := fmt.Sprint(JsFunctionNamespace, nextNodeId.Add(1))
	return functionName
}

func CreateJsVariableName() string {
	variableName := fmt.Sprint(JsVarNamespace, nextNodeId.Add(1))
	return variableName
}

func CreateJsElementName() string {
	functionName := fmt.Sprint(JsElementNamespace, nextNodeId.Add(1))
	return functionName
}
