package component

// Fragment is an inlineable unit of markup compiled from a .component.html
// file.
//
// From a user's perspective, fragments are "components". Within the compiler
// they are fragments: they never become output files themselves and only
// exist by being spliced into the page (or fragment) that imports them.
type Fragment struct {
	Component
}

func NewFragment() Fragment {
	return Fragment{Component: newComponent()}
}
