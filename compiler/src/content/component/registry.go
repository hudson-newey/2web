package component

import "sync"

// A memoization registry for compiled fragments.
//
// A fragment can be imported by many pages (and many times within a single
// page). Since fragments always compile to the same result for a given input
// path, each compilation unit is only compiled once per build.
//
// The registry is safe for concurrent use because the build pool compiles
// pages in parallel.
//
// Note that the compiled fragments are treated as immutable by consumers:
// markup is spliced by value and styles/scripts are copied into fresh file
// models per importing page (the optimizer mutates file models in place, so
// sharing those models across pages would be unsafe).
var fragmentRegistry = struct {
	sync.Mutex
	fragments map[string]*Fragment
}{
	fragments: map[string]*Fragment{},
}

func GetFragment(path string) (*Fragment, bool) {
	fragmentRegistry.Lock()
	defer fragmentRegistry.Unlock()

	fragment, ok := fragmentRegistry.fragments[path]
	return fragment, ok
}

func SetFragment(path string, fragment *Fragment) {
	fragmentRegistry.Lock()
	defer fragmentRegistry.Unlock()

	fragmentRegistry.fragments[path] = fragment
}
