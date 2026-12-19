package css

import (
	"fmt"
	"sync/atomic"

	"hudson-newey/2web/src/constants"
)

// The build pool compiles pages in parallel, so the id counter has to be
// atomic. A plain increment would be a data race and could hand out the same
// id twice, which would create colliding css ids.
var nextNodeId atomic.Uint64

func CreateCssId() string {
	idName := fmt.Sprint(constants.CompilerNamespace+"id_", nextNodeId.Add(1))
	return idName
}
